package core

import (
	"hash/maphash"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"
)

// 書き込みのたびに、変えていない記録も含めて全部の記録を読む (導出は全体で決まる)。同じ本文の読みを何度も作り直さないように、
// 本文 (行の並び) の中身ごとに結果を覚える。鍵は中身そのもので、当たったときは中身を比べて確かめるので、古い結果を使う経路は無い。
// 覚えるのはプロセスの中だけ。
//
// 覚えは全部の種類で 1 つの置き場を使い、上限も 1 つ (memoMaxBytes)。大きさは鍵と、値の大きさの目安と、持つ文字列 (本文と
// 書き出した本文) を数える。同じ本文を種類ごとに覚えても文字列は 1 つの配列を指すので、文字列は配列ごとに 1 回だけ数える。
// 上限を超えたら、使ってから時間の経ったものから捨てる。ただし、走っている導出 (Build か Render) のうち一番古いものの世代と、
// その 1 つ前の世代より後に使ったものは捨てない (書き込みは毎回プロジェクトの全部の記録を読むので、使った順に捨てると、
// 上限を超えたプロジェクトでは全部が外れる)。上限を超えても、走っている導出が読む記録の分は持つ。導出が 1 つも走っていない間に
// だけ使ったもの (公開の読みを直接呼ぶ・AssignFlows の読み) は守らず、上限を超えれば古いものから捨てる。
//
// 外へ返す値は deepCopy で写す (呼び手が書き換えても覚えた値は変わらない)。core の中で読むだけの所は写さずに使う:
// フェンスの印 (fenceMarks・fencedLineIndexes)・節の画像と URL の読み (assetScanMemo)・導出 (build) が読む台帳と手順の節
// (sharedLedger・sharedStepSections)・Review と Audit (sharedReview。線の文脈 NewLineContext は写して出す)。
// build の結果 (Result) は文字列だけなので、覚えた値は外へ出ない。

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
	size       int      // 本文と held を除いた大きさの目安
	held       []string // 持つ文字列 (本文と、文字列の値)。同じ配列を指す文字列は、覚え全体で 1 回だけ数える
	used       uint64   // 最後に使った導出の番号 (導出の中で使ったときだけ進む)
	list       *memoList
	prev, next *memoEntry
}

// memoList は使った順の並び (head が最近使ったもの)。
type memoList struct{ head, tail *memoEntry }

// strRef は文字列の配列の先頭と長さ (同じ配列を指す文字列を 1 つに数える鍵)。
type strRef struct {
	p *byte
	n int
}

func refOf(s string) strRef { return strRef{unsafe.StringData(s), len(s)} }

// hold は e の持つ文字列を数える。同じ配列の文字列は、最初の 1 つだけが大きさに入る (memo の鍵を持って呼ぶ)。
func hold(e *memoEntry) {
	for _, s := range e.held {
		if s == "" {
			continue
		}
		r := refOf(s)
		if memo.strs[r] == 0 {
			memo.bytes += len(s)
		}
		memo.strs[r]++
	}
}

// release は hold の逆 (memo の鍵を持って呼ぶ)。
func release(e *memoEntry) {
	for _, s := range e.held {
		if s == "" {
			continue
		}
		r := refOf(s)
		if memo.strs[r]--; memo.strs[r] == 0 {
			delete(memo.strs, r)
			memo.bytes -= len(s)
		}
	}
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
	kindReview
)

var memo = struct {
	sync.Mutex
	seed maphash.Seed
	m    map[memoSlot][]*memoEntry
	// inside は導出が走っている間に使ったもの (used の順に並ぶ)。outside は導出が 1 つも走っていない間にだけ使ったもの
	// (守らない。導出の中で使えば inside へ移る)
	inside, outside memoList
	bytes           int
	evicted         int64
	strs            map[strRef]int // 持つ文字列の配列 → それを持つ覚えの数
	active          map[uint64]int // 走っている導出が始めた世代 → 数
}{seed: maphash.MakeSeed(), m: map[memoSlot][]*memoEntry{}, strs: map[strRef]int{}, active: map[uint64]int{}}

// memoEpoch は導出の世代。Build と Render (中で何回 Build しても 1 世代) のたびに 1 つ進む。
var memoEpoch atomic.Uint64

// beginMemoEpoch は導出を 1 つ始め、その世代を返す (終わったら endMemoEpoch に渡す)。新しく読む記録が無くても
// (別の集まりに移って全部が当たるときも)、ここで古い分を捨てて上限の中に戻す。
func beginMemoEpoch() uint64 {
	e := memoEpoch.Add(1)
	memo.Lock()
	memo.active[e]++
	trim()
	memo.Unlock()
	return e
}

// InDerivation は、Render の前に記録を読む一続きの処理 fn (書き込みの生成物の取り除き・回収の写し・Render) を 1 つの導出として
// 走らせる。囲んだ間に読んだものは中の Render の世代と一緒に守られるので、上限を超えた集まりでも、Render の前に読んだ本文が
// Render より先に捨てられて読み直しにならない。中の Render の前の世代 (1 つ前の書き込み) も、囲んだ世代から数えて守る。
// 導出の終わりは defer で必ず呼ぶ (fn が panic しても、世代が残って覚えが上限を超えて増え続けない)。
func InDerivation(fn func() error) error {
	defer endMemoEpoch(beginMemoEpoch())
	return fn()
}

// endMemoEpoch は beginMemoEpoch で始めた導出を終える。
func endMemoEpoch(e uint64) {
	memo.Lock()
	if memo.active[e]--; memo.active[e] <= 0 {
		delete(memo.active, e)
	}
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
	l := e.list
	if l == nil {
		return
	}
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		l.head = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		l.tail = e.prev
	}
	e.prev, e.next, e.list = nil, nil, nil
}

// pushHead は e を l の頭に置く (memo の鍵を持って呼ぶ)。
func pushHead(l *memoList, e *memoEntry) {
	if e.list == l && l.head == e {
		return
	}
	unlink(e)
	e.list = l
	e.next = l.head
	if l.head != nil {
		l.head.prev = e
	}
	l.head = e
	if l.tail == nil {
		l.tail = e
	}
}

// touch は e を使ったものにする (memo の鍵を持って呼ぶ)。導出が走っている間なら、今の世代で使ったものとして inside の頭へ。
// 走っていなければ、inside のものはそのまま (世代を進めない。守る範囲を導出の外で延ばさない)、ほかは outside の頭へ。
// 導出が走っているかはプロセス全体で見る (同じ時に導出の外で読んだものも、その導出が終わって世代が 2 つ進むまでは守る)。
func touch(e *memoEntry) {
	if len(memo.active) > 0 {
		e.used = memoEpoch.Load()
		pushHead(&memo.inside, e)
		return
	}
	if e.list != &memo.inside {
		pushHead(&memo.outside, e)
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
	hold(e)
	touch(e)
	trim()
	return e
}

// trim は上限を超えた分を、古いものから捨てる。inside のうち、走っている導出のうち一番古いもの (無ければ今) の世代と、
// その 1 つ前の世代より後に使ったものは捨てない (導出が重なって世代が進んでも、走っている導出が読んだ分は持つ)。
// 捨ててよい inside の古いものを先に、次に outside の古いものを捨てる。memo の鍵を持って呼ぶ。
func trim() {
	low := memoEpoch.Load()
	for e := range memo.active {
		low = min(low, e)
	}
	for memo.bytes > memoMaxBytes {
		if t := memo.inside.tail; t != nil && t.used+1 < low {
			forget(t)
		} else if t := memo.outside.tail; t != nil {
			forget(t)
		} else {
			return
		}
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
	release(e)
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
	// valueSize は値の大きさの目安 (nil なら本文の長さ。文字列の値は数えず、held で本文と一緒に数える)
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
	held := []string{text}
	size := len(text) // 読んだ値の目安 (本文の長さ)
	if s, ok := any(v).(string); ok {
		// 書き出した本文は、変わらなければ本文と同じ配列なので、本文と一緒に 1 回だけ数える
		held, size = append(held, s), 0
	} else if c.valueSize != nil {
		size = c.valueSize(v)
	}
	e := remember(&memoEntry{kind: c.kind, sum: slot.sum, key: key, text: text, held: held, v: v, size: len(key) + size + entryOverhead}, same)
	return e.v.(T)
}

// memoKeyOf は覚えの鍵を、欄ごとに長さを前に置いてつなぐ。欄の中にどの文字があっても、欄の境が 1 つに決まるので、
// 別の欄の並びと同じ鍵にならない (区切りの文字でつなぐだけだと、欄の中の区切りの文字で別の並びと重なる)。
func memoKeyOf(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(strconv.Itoa(len(p)))
		b.WriteByte(':')
		b.WriteString(p)
	}
	return b.String()
}

func stringsSize(s []string) int {
	n := 0
	for _, x := range s {
		n += len(x) + 16
	}
	return n
}

// 覚える読みの結果。
var (
	planMemo         = textMemo[*Plan]{kind: kindPlan, clone: deepCopy[*Plan]}
	issueMemo        = textMemo[*Issue]{kind: kindIssue, clone: deepCopy[*Issue]}
	flowMemo         = textMemo[*Flow]{kind: kindFlow, clone: deepCopy[*Flow]}
	ledgerMemo       = textMemo[*Ledger]{kind: kindLedger, clone: deepCopy[*Ledger]}
	stepSectionsMemo = textMemo[[]*StepSection]{kind: kindStepSections, clone: deepCopy[[]*StepSection]}
	stepFenceMemo    = textMemo[[]string]{kind: kindStepFence, clone: slices.Clone[[]string], valueSize: stringsSize}
	assetScanMemo    = textMemo[[]assetItem]{kind: kindAssetScan, valueSize: assetItemsSize} // core の中だけで読む (写さない)
	reviewMemo       = textMemo[*Review]{kind: kindReview, clone: deepCopy[*Review]}         // 導出は sharedReview で読み、外へ出す所で写す
	decisionLogMemo  = textMemo[[]string]{kind: kindDecisionLog, clone: slices.Clone[[]string], valueSize: stringsSize}
	headerStatusMemo = textMemo[string]{kind: kindHeaderStatus}
	lineageWriteMemo = textMemo[string]{kind: kindLineageWrite}
	promoteMemo      = textMemo[string]{kind: kindPromote}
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

func linesKey(lines []string) uint64 {
	var h maphash.Hash
	h.SetSeed(memo.seed)
	for _, l := range lines {
		h.WriteString(l)
		h.WriteByte('\n')
	}
	return h.Sum64()
}

func cachedFence(lines []string) *fenceEntry {
	if len(lines) < fenceMemoMinLines || memoOff.Load() {
		fenceComputes.Add(1)
		return &fenceEntry{marks: computeFenceMarks(lines)}
	}
	sum := linesKey(lines)
	slot := memoSlot{kindFence, sum}
	same := func(x *memoEntry) bool { return slices.Equal(x.lines, lines) }
	if e := lookup(slot, same); e != nil {
		return e.v.(*fenceEntry)
	}
	fenceComputes.Add(1)
	// 鍵の行は 1 つの文字列に写して持ち、その文字列を held で数える。渡された行は本文の一部で本文の配列を指すが、本文の読みの
	// 覚えが無い入口 (ParseLineage・GeneratedOf を直接読む) もあるので、本文の配列を持ったまま数えないことにはしない。
	// 値の目安は、印 (1 行 8 バイト) と、行の番号の集まり (1 行 16 バイトまで) と、写した並び (1 行 16 バイト)
	v := &fenceEntry{marks: computeFenceMarks(lines)}
	own, buf := ownLines(lines)
	e := remember(&memoEntry{kind: kindFence, sum: sum, lines: own, held: []string{buf}, v: v, size: 40*len(lines) + entryOverhead}, same)
	return e.v.(*fenceEntry)
}

// ownLines は行の並びを、1 つの新しい文字列 buf を指す並びに写す (渡した行の配列を持たない)。
func ownLines(lines []string) ([]string, string) {
	n := 0
	for _, l := range lines {
		n += len(l)
	}
	var b strings.Builder
	b.Grow(n)
	for _, l := range lines {
		b.WriteString(l)
	}
	buf := b.String()
	own := make([]string, len(lines))
	at := 0
	for i, l := range lines {
		own[i] = buf[at : at+len(l)]
		at += len(l)
	}
	return own, buf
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
