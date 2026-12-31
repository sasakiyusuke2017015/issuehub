package core

import (
	"fmt"
	"math/bits"
	"slices"
)

// 行の対応 (最長の共通の並び)。改訂の候補の付け替えと、両方の側の変更の差分が使う。
//
// 前から見て、同じ行なら対応させ、違えば、どちらの行を飛ばしても同じ長さの共通の並びが残るときは b の行を飛ばす
// (internal/parity の LineDiff と同じ取り方)。残る長さの表は a と b の行の数の積の大きさになるので持たない: 隣の列との差は
// 0 か 1 なので 1 ビットで持ち、a の行を区切って、区切りの行の列だけを残して計算し直す。メモリは行の数に比例する。

// lineDiff は a から b への行の差分 (`-<a の行の番号>: <行>`・`+<b の行の番号>: <行>`)。同じなら空。秘密らしい文字列のある行は中身を隠す。
func lineDiff(a, b []string) []string {
	out := []string{}
	walkLines(a, b, lineSteps{
		onlyA: func(i int) { out = append(out, fmt.Sprintf("-%d: %s", i+1, HideSecret(a[i]))) },
		onlyB: func(j int) { out = append(out, fmt.Sprintf("+%d: %s", j+1, HideSecret(b[j]))) },
	})
	return out
}

// lineMatches は a の行ごとに、対応する b の行の添字 (対応する行が無ければ -1)。
func lineMatches(a, b []string) []int {
	at := make([]int, len(a))
	walkLines(a, b, lineSteps{both: func(i, j int) { at[i] = j }, onlyA: func(i int) { at[i] = -1 }})
	return at
}

// lineSteps は対応を前からたどる 1 歩ごとの受け手 (nil なら受けない)。
type lineSteps struct {
	both         func(i, j int)
	onlyA, onlyB func(int)
}

func walkLines(a, b []string, steps lineSteps) {
	noop := func(int) {}
	if steps.both == nil {
		steps.both = func(int, int) {}
	}
	if steps.onlyA == nil {
		steps.onlyA = noop
	}
	if steps.onlyB == nil {
		steps.onlyB = noop
	}
	n, m := len(a), len(b)
	head := 0
	for head < n && head < m && a[head] == b[head] {
		steps.both(head, head)
		head++
	}
	tail := 0
	for tail < n-head && tail < m-head && a[n-1-tail] == b[m-1-tail] {
		tail++
	}
	// 後ろの同じ行を除いても、間の選び方は変わらない (どの欄の長さも同じだけ増える)
	w := newLineWalk(a[head:n-tail], b[head:m-tail])
	w.i0, w.steps = head, steps
	w.walk(0, len(w.a), w.lastRow())
	// どちらかの間の行が尽きた後は、残りの短い方が長い方の後ろにそのまま入っているので、前から順に対応させる
	i, j := head+w.i, head+w.j
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			steps.both(i, j)
			i++
			j++
		case n-i < m-j:
			steps.onlyB(j)
			j++
		default:
			steps.onlyA(i)
			i++
		}
	}
}

// lineWalk は前後の同じ行を除いた間の対応。列のビット k は b の後ろから k 番目の行で、a の i 行目から後ろと、b の j 行目から後ろの
// 共通の並びの長さが、j を 1 つ進めても減らないときに立つ (a の行を 1 つずつ手前へ足して計算する)。
type lineWalk struct {
	a     []int   // a の行 → at の添字 (b に無い行は -1)
	at    [][]int // 同じ行ごとの、b の中の位置 (ビットの番号)
	often map[int][]uint64
	mask  []uint64
	bits  int
	i, j  int // 次に見る行 (間の中の添字)
	i0    int
	steps lineSteps
}

func newLineWalk(a, b []string) *lineWalk {
	w := &lineWalk{bits: len(b), mask: make([]uint64, (len(b)+63)/64), often: map[int][]uint64{}}
	ids := map[string]int{}
	for j, l := range b {
		id, ok := ids[l]
		if !ok {
			id = len(w.at)
			ids[l] = id
			w.at = append(w.at, nil)
		}
		w.at[id] = append(w.at[id], len(b)-1-j)
	}
	// 何度も出る行は、位置を 1 つずつ見ずに列の形で持つ (64 個より多く出る行だけなので、b の行の数に比例する)
	for id, at := range w.at {
		if len(at) > len(w.mask) {
			w.often[id] = w.maskOf(at, make([]uint64, len(w.mask)))
		}
	}
	w.a = make([]int, len(a))
	for i, l := range a {
		id, ok := ids[l]
		if !ok {
			id = -1
		}
		w.a[i] = id
	}
	return w
}

func (w *lineWalk) maskOf(at []int, mask []uint64) []uint64 {
	for _, k := range at {
		mask[k/64] |= 1 << (k % 64)
	}
	return mask
}

// lastRow は a の行を 1 つも足していない列。
func (w *lineWalk) lastRow() []uint64 {
	row := make([]uint64, len(w.mask))
	for k := range row {
		row[k] = ^uint64(0)
	}
	return row
}

// add は、a の i+1 行目から後ろの列 row を、i 行目を足した列に書き換える。
func (w *lineWalk) add(row []uint64, i int) {
	id := w.a[i]
	if id < 0 {
		return
	}
	mask, dense := w.often[id]
	if !dense {
		mask = w.maskOf(w.at[id], w.mask)
	}
	carry := uint64(0)
	for k, v := range row {
		var sum uint64
		sum, carry = bits.Add64(v, v&mask[k], carry)
		row[k] = sum | v&^mask[k]
	}
	if !dense {
		for _, k := range w.at[id] {
			w.mask[k/64] = 0
		}
	}
}

const (
	walkRows  = 64 // 列を全部残してたどる a の行の数
	walkParts = 8  // それより多い行を分ける数
)

// walk は a の [lo, hi) 行目をたどる。row は hi 行目から後ろの列 (書き換える)。
func (w *lineWalk) walk(lo, hi int, row []uint64) {
	if hi-lo <= walkRows {
		rows := make([][]uint64, hi-lo)
		for i := hi - 1; i >= lo; i-- {
			w.add(row, i)
			rows[i-lo] = slices.Clone(row)
		}
		for w.i < hi && w.j < w.bits {
			w.step(rows[w.i-lo])
		}
		return
	}
	size := (hi - lo + walkParts - 1) / walkParts
	ends := map[int][]uint64{hi: slices.Clone(row)}
	for i := hi - 1; i >= lo+size; i-- {
		w.add(row, i)
		if (i-lo)%size == 0 {
			ends[i] = slices.Clone(row)
		}
	}
	for from := lo; from < hi && w.j < w.bits; from += size {
		to := min(from+size, hi)
		w.walk(from, to, ends[to])
	}
}

// step は 1 歩進む。row は今の a の行から後ろの列。
func (w *lineWalk) step(row []uint64) {
	k := w.bits - 1 - w.j
	id := w.a[w.i]
	switch {
	case id >= 0 && w.sameAt(id, k):
		w.steps.both(w.i0+w.i, w.i0+w.j)
		w.i++
		w.j++
	case row[k/64]>>(k%64)&1 == 1:
		w.steps.onlyB(w.i0 + w.j)
		w.j++
	default:
		w.steps.onlyA(w.i0 + w.i)
		w.i++
	}
}

// sameAt は b の位置 k の行が id か。at は大きい順。
func (w *lineWalk) sameAt(id, k int) bool {
	_, ok := slices.BinarySearchFunc(w.at[id], k, func(have, want int) int { return want - have })
	return ok
}
