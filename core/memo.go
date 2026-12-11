package core

import (
	"hash/maphash"
	"slices"
	"sync"
	"sync/atomic"
)

// 書き込みのたびに、変えていない記録も含めて全部の記録を読み直す (導出は全体で決まる)。同じ本文の読みを何度も作り直さないように、
// 本文 (行の並び) の中身ごとに結果を覚える。鍵は中身そのもので、当たったときは中身を比べて確かめるので、古い結果を使う経路は無い。
// 覚えるのはプロセスの中だけ。

// fenceMemoMinLines より短い行の並びは覚えない (作り直すほうが安い)。
const (
	fenceMemoMinLines = 64
	fenceMemoMaxBytes = 64 << 20
)

type fenceEntry struct {
	lines  []string
	marks  []FenceMark
	once   sync.Once
	fenced map[int]bool
}

func (e *fenceEntry) fencedSet() map[int]bool {
	e.once.Do(func() { e.fenced = fencedSetOf(e.marks) })
	return e.fenced
}

var fenceMemo = struct {
	sync.Mutex
	seed  maphash.Seed
	m     map[uint64][]*fenceEntry
	bytes int
}{seed: maphash.MakeSeed(), m: map[uint64][]*fenceEntry{}}

// fenceComputes は fenceMarks を作り直した回数 (試験が、同じ本文を読み直していないことを見る)。
var fenceComputes atomic.Int64

// memoOff が立っている間は覚えを使わず、毎回読み直す。
var memoOff atomic.Bool

// SetMemo は読みの覚えを使うかを切り替える。止めている間は覚えを読みも足しもしない。試験が、覚えを使う書き込みと
// 毎回読み直す書き込みの結果を比べるためのもの。
func SetMemo(on bool) { memoOff.Store(!on) }

func linesKey(lines []string) (uint64, int) {
	var h maphash.Hash
	h.SetSeed(fenceMemo.seed)
	size := 0
	for _, l := range lines {
		h.WriteString(l)
		h.WriteByte('\n')
		size += len(l) + 1
	}
	return h.Sum64(), size
}

// textMemo は本文 (と名前などの鍵) ごとに読んだ結果を覚える。T は覚えたまま書き換えない値か、呼び出し側が写して渡す値。
type textMemo[T any] struct {
	mu       sync.Mutex
	m        map[uint64][]*textEntry[T]
	bytes    int
	computes atomic.Int64
}

type textEntry[T any] struct {
	key, text string
	v         T
}

const textMemoMaxBytes = 128 << 20

func (c *textMemo[T]) get(key, text string, compute func() T) T {
	if memoOff.Load() {
		c.computes.Add(1)
		return compute()
	}
	var h maphash.Hash
	h.SetSeed(fenceMemo.seed)
	h.WriteString(key)
	h.WriteByte(0)
	h.WriteString(text)
	sum := h.Sum64()
	c.mu.Lock()
	for _, e := range c.m[sum] {
		if e.key == key && e.text == text {
			c.mu.Unlock()
			return e.v
		}
	}
	c.mu.Unlock()
	c.computes.Add(1)
	v := compute()
	size := len(key) + len(text)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil || c.bytes+size > textMemoMaxBytes {
		c.m, c.bytes = map[uint64][]*textEntry[T]{}, 0
	}
	if size <= textMemoMaxBytes {
		c.m[sum] = append(c.m[sum], &textEntry[T]{key: key, text: text, v: v})
		c.bytes += size
	}
	return v
}

// 覚える読みの結果。slice は長さと容量をそろえて覚える (呼び出し側が append しても、覚えた配列に書き込まない)。
var (
	planMemo         textMemo[*Plan] // 返すときは clonePlan で写す
	issueMemo        textMemo[*Issue]
	flowMemo         textMemo[*Flow]
	stepSectionsMemo textMemo[[]*StepSection]
	stepFenceMemo    textMemo[[]string]
	assetLinesMemo   textMemo[[]assetLine]
	decisionLogMemo  textMemo[[]string]
	headerStatusMemo textMemo[string]
	lineageWriteMemo textMemo[string]
	promoteMemo      textMemo[string]
)

func cloneLineage(l Lineage) Lineage {
	l.Rows = slices.Clone(l.Rows)
	for i := range l.Rows {
		if r := l.Rows[i].ID; r != nil {
			v := *r
			l.Rows[i].ID = &v
		}
		if r := l.Rows[i].Row; r != nil {
			v := *r
			l.Rows[i].Row = &v
		}
	}
	return l
}

func cachedFence(lines []string) *fenceEntry {
	if len(lines) < fenceMemoMinLines || memoOff.Load() {
		fenceComputes.Add(1)
		return &fenceEntry{lines: lines, marks: computeFenceMarks(lines)}
	}
	key, size := linesKey(lines)
	fenceMemo.Lock()
	for _, e := range fenceMemo.m[key] {
		if slices.Equal(e.lines, lines) {
			fenceMemo.Unlock()
			return e
		}
	}
	fenceMemo.Unlock()
	fenceComputes.Add(1)
	// 呼び出し側が行の並びを後で書き換えても覚えた鍵が変わらないように、並びを写して持つ (行の文字列は変わらない)
	e := &fenceEntry{lines: slices.Clone(lines), marks: computeFenceMarks(lines)}
	fenceMemo.Lock()
	defer fenceMemo.Unlock()
	if fenceMemo.bytes+size > fenceMemoMaxBytes {
		fenceMemo.m, fenceMemo.bytes = map[uint64][]*fenceEntry{}, 0
	}
	if size <= fenceMemoMaxBytes {
		fenceMemo.m[key] = append(fenceMemo.m[key], e)
		fenceMemo.bytes += size
	}
	return e
}
