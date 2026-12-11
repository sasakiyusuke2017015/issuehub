package core

import (
	"hash/maphash"
	"slices"
	"sync"
	"sync/atomic"
)

// 書き込みのたびに、変えていない記録も含めて全部の記録を読む (導出は全体で決まる)。同じ本文の読みを何度も作り直さないように、
// 本文 (行の並び) の中身ごとに結果を覚える。鍵は中身そのもので、当たったときは中身を比べて確かめるので、古い結果を使う経路は無い。
// 覚えるのはプロセスの中だけ。
//
// 覚えは全部の種類で 1 つの置き場を使い、上限も 1 つ (memoMaxBytes)。大きさは鍵と本文と、値の大きさの目安を数える。
// 上限を超えたら、使ってから時間の経ったものから捨てる。ただし、今の導出 (Build か Render) と 1 つ前の導出で使ったものは捨てない
// (書き込みは毎回プロジェクトの全部の記録を読むので、使った順に捨てると、上限を超えたプロジェクトでは全部が外れる)。
// 上限を超えても、1 回の導出で読む記録の分は持つ。
//
// 外へ返す値は deepCopy で写す (呼び手が書き換えても覚えた値は変わらない)。core の中で読むだけの所は写さずに使う:
// フェンスの印 (fenceMarks・fencedLineIndexes)・節の画像と URL の読み (assetScanMemo)・導出 (build) が読む台帳と手順の節
// (sharedLedger・sharedStepSections)。build の結果 (Result) は文字列だけなので、覚えた値は外へ出ない。

// fenceMemoMinLines より短い行の並びのフェンスの印は覚えない (作り直すほうが安い)。
const fenceMemoMinLines = 64

// memoMaxBytes は覚え全体の上限 (試験が小さくする)。
var memoMaxBytes = 512 << 20

// entryOverhead は覚え 1 つあたりの持ち物の目安。
const entryOverhead = 128

type memoEntry struct {
	kind       memoKind
	sum        uint64
	key, text  string
	lines      []string // フェンスの印の覚えだけ (鍵は行の並び)
	v          any
	size       int
	used       uint64 // 最後に使った導出の番号
	prev, next *memoEntry
}

type memoSlot struct {
	kind memoKind
	sum  uint64
}

type memoKind uint8

const (
	kindFence memoKind = iota
	kindPlan
	kindIssue
	kindFlow
	kindLedger
	kindStepSections
	kindStepFence
	kindDecisionLog
	kindHeaderStatus
	kindLineageWrite
	kindPromote
	kindAssetScan
)

var memo = struct {
	sync.Mutex
	seed       maphash.Seed
	m          map[memoSlot][]*memoEntry
	head, tail *memoEntry // head が最近使ったもの
	bytes      int
	evicted    int64
}{seed: maphash.MakeSeed(), m: map[memoSlot][]*memoEntry{}}

// memoEpoch は導出の世代。Build と Render (中で何回 Build しても 1 世代) のたびに 1 つ進む。
var memoEpoch atomic.Uint64

// nextMemoEpoch は導出を 1 つ始める。新しく読む記録が無くても (別の集まりに移って全部が当たるときも)、
// 2 世代前より古い分をここで捨てて上限の中に戻す。
func nextMemoEpoch() {
	memoEpoch.Add(1)
	memo.Lock()
	trim()
	memo.Unlock()
}

// fenceComputes は fenceMarks を作り直した回数 (試験が、同じ本文を読み直していないことを見る)。
var fenceComputes atomic.Int64

// memoOff が立っている間は覚えを使わず、毎回読み直す。
var memoOff atomic.Bool

// SetMemo は読みの覚えを使うかを切り替える。止めている間は覚えを読みも足しもしない。試験が、覚えを使う書き込みと
// 毎回読み直す書き込みの結果を比べるためのもの。
func SetMemo(on bool) { memoOff.Store(!on) }

// unlink は e を使った順の並びから外す (memo の鍵を持って呼ぶ)。
func unlink(e *memoEntry) {
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		memo.head = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		memo.tail = e.prev
	}
	e.prev, e.next = nil, nil
}

// touch は e を最近使ったものにする (memo の鍵を持って呼ぶ)。
func touch(e *memoEntry) {
	e.used = memoEpoch.Load()
	if memo.head == e {
		return
	}
	if e.prev != nil || e.next != nil || memo.tail == e {
		unlink(e)
	}
	e.next = memo.head
	if memo.head != nil {
		memo.head.prev = e
	}
	memo.head = e
	if memo.tail == nil {
		memo.tail = e
	}
}

// remember は e を覚える。同じ中身がもう覚えてあれば、そちらを返す (memo の鍵を持たずに呼ぶ)。
func remember(e *memoEntry, same func(*memoEntry) bool) *memoEntry {
	memo.Lock()
	defer memo.Unlock()
	slot := memoSlot{e.kind, e.sum}
	for _, x := range memo.m[slot] {
		if same(x) {
			touch(x)
			return x
		}
	}
	memo.m[slot] = append(memo.m[slot], e)
	memo.bytes += e.size
	touch(e)
	trim()
	return e
}

// trim は上限を超えた分を、古いものから捨てる。今の世代と 1 つ前の世代で使ったものは捨てない (memo の鍵を持って呼ぶ)。
func trim() {
	epoch := memoEpoch.Load()
	for memo.bytes > memoMaxBytes && memo.tail != nil && memo.tail.used+1 < epoch {
		forget(memo.tail)
	}
}

// forget は e を捨てる (memo の鍵を持って呼ぶ)。
func forget(e *memoEntry) {
	unlink(e)
	slot := memoSlot{e.kind, e.sum}
	list := memo.m[slot]
	if i := slices.Index(list, e); i >= 0 {
		list = slices.Delete(list, i, i+1)
	}
	if len(list) == 0 {
		delete(memo.m, slot)
	} else {
		memo.m[slot] = list
	}
	memo.bytes -= e.size
	memo.evicted++
}

// lookup は覚えた e を探す (見つかれば最近使ったものにする)。
func lookup(slot memoSlot, same func(*memoEntry) bool) *memoEntry {
	memo.Lock()
	defer memo.Unlock()
	for _, x := range memo.m[slot] {
		if same(x) {
			touch(x)
			return x
		}
	}
	return nil
}

// textMemo は本文 (と名前などの鍵) ごとに読んだ結果を覚える 1 つの種類。
type textMemo[T any] struct {
	kind memoKind
	// clone は覚えた値を外へ出すときの写し (nil なら写さない。文字列など書き換えられない値)
	clone func(T) T
	// valueSize は値の大きさの目安 (nil なら本文の長さ)
	valueSize func(T) int
	computes  atomic.Int64
}

func (c *textMemo[T]) out(v T) T {
	if c.clone == nil {
		return v
	}
	return c.clone(v)
}

// get は覚えた値の写しを返す (呼び手は書き換えてよい)。
func (c *textMemo[T]) get(key, text string, compute func() T) T {
	return c.out(c.shared(key, text, compute))
}

// shared は覚えた値そのものを返す。呼び手は中を書き換えず、core の外へ出さない (導出の中で読むだけの所が使う)。
func (c *textMemo[T]) shared(key, text string, compute func() T) T {
	if memoOff.Load() {
		c.computes.Add(1)
		return compute()
	}
	var h maphash.Hash
	h.SetSeed(memo.seed)
	h.WriteString(key)
	h.WriteByte(0)
	h.WriteString(text)
	slot := memoSlot{c.kind, h.Sum64()}
	same := func(x *memoEntry) bool { return x.key == key && x.text == text }
	if e := lookup(slot, same); e != nil {
		return e.v.(T)
	}
	c.computes.Add(1)
	v := compute()
	size := len(text)
	if c.valueSize != nil {
		size = c.valueSize(v)
	}
	e := remember(&memoEntry{kind: c.kind, sum: slot.sum, key: key, text: text, v: v, size: len(key) + len(text) + size + entryOverhead}, same)
	return e.v.(T)
}

func stringSize(s string) int { return len(s) }

// 覚える読みの結果。
var (
	planMemo         = textMemo[*Plan]{kind: kindPlan, clone: deepCopy[*Plan]}
	issueMemo        = textMemo[*Issue]{kind: kindIssue, clone: deepCopy[*Issue]}
	flowMemo         = textMemo[*Flow]{kind: kindFlow, clone: deepCopy[*Flow]}
	ledgerMemo       = textMemo[*Ledger]{kind: kindLedger, clone: deepCopy[*Ledger]}
	stepSectionsMemo = textMemo[[]*StepSection]{kind: kindStepSections, clone: deepCopy[[]*StepSection]}
	stepFenceMemo    = textMemo[[]string]{kind: kindStepFence, clone: slices.Clone[[]string]}
	assetScanMemo    = textMemo[[]assetItem]{kind: kindAssetScan, valueSize: assetItemsSize} // core の中だけで読む (写さない)
	decisionLogMemo  = textMemo[[]string]{kind: kindDecisionLog, clone: slices.Clone[[]string]}
	headerStatusMemo = textMemo[string]{kind: kindHeaderStatus, valueSize: stringSize}
	lineageWriteMemo = textMemo[string]{kind: kindLineageWrite, valueSize: stringSize}
	promoteMemo      = textMemo[string]{kind: kindPromote, valueSize: stringSize}
)

type fenceEntry struct {
	marks  []FenceMark
	once   sync.Once
	fenced map[int]bool
}

func (e *fenceEntry) fencedSet() map[int]bool {
	e.once.Do(func() { e.fenced = fencedSetOf(e.marks) })
	return e.fenced
}

func linesKey(lines []string) (uint64, int) {
	var h maphash.Hash
	h.SetSeed(memo.seed)
	size := 0
	for _, l := range lines {
		h.WriteString(l)
		h.WriteByte('\n')
		size += len(l) + 1
	}
	return h.Sum64(), size
}

func cachedFence(lines []string) *fenceEntry {
	if len(lines) < fenceMemoMinLines || memoOff.Load() {
		fenceComputes.Add(1)
		return &fenceEntry{marks: computeFenceMarks(lines)}
	}
	sum, size := linesKey(lines)
	slot := memoSlot{kindFence, sum}
	same := func(x *memoEntry) bool { return slices.Equal(x.lines, lines) }
	if e := lookup(slot, same); e != nil {
		return e.v.(*fenceEntry)
	}
	fenceComputes.Add(1)
	// 呼び出し側が行の並びを後で書き換えても覚えた鍵が変わらないように、並びを写して持つ (行の文字列は変わらない)。
	// 値の目安は、印 (1 行 8 バイト) と、行の番号の集まり (1 行 16 バイトまで) と、写した並び (1 行 16 バイト)
	v := &fenceEntry{marks: computeFenceMarks(lines)}
	e := remember(&memoEntry{kind: kindFence, sum: sum, lines: slices.Clone(lines), v: v, size: size + 40*len(lines) + entryOverhead}, same)
	return e.v.(*fenceEntry)
}

// memoStats は覚えの今の量 (試験が見る)。
func memoStats() (entries, bytes int, evicted int64) {
	memo.Lock()
	defer memo.Unlock()
	for _, l := range memo.m {
		entries += len(l)
	}
	return entries, memo.bytes, memo.evicted
}
