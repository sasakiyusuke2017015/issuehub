package core_test

import (
	"fmt"
	"math/rand"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"issuehub/core"
	"issuehub/internal/parity"
)

// 行の対応の取り方は parity.LineDiff と同じ: 差分がいつも 1 字も違わない。語の少ない短い並びは対応が何通りもあり、
// 取り方が違えばここで落ちる。64 行を超える並びは、区切って計算する所を通る。
func TestLineDiffSameAsParity(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	gen := func(n, words int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = string(rune('A' + r.Intn(words)))
		}
		return out
	}
	check := func(a, b []string) {
		t.Helper()
		want := parity.LineDiff(strings.Join(a, "\n"), strings.Join(b, "\n"))
		got := core.LineDiffForTest(a, b)
		if len(got) != len(want) || len(want) > 0 && !reflect.DeepEqual(got, want) {
			t.Fatalf("%v → %v\n差分 %v\nwant %v", a, b, got, want)
		}
	}
	for n := 0; n < 20000; n++ {
		check(gen(1+r.Intn(9), 1+r.Intn(4)), gen(1+r.Intn(9), 1+r.Intn(4)))
	}
	for n := 0; n < 400; n++ {
		check(gen(1+r.Intn(300), 2+r.Intn(30)), gen(1+r.Intn(300), 2+r.Intn(30)))
	}
	// 片方をところどころ書き換えた組 (前後の同じ行を飛ばす所を通る)
	for n := 0; n < 400; n++ {
		a := gen(1+r.Intn(200), 2+r.Intn(8))
		b := append([]string{}, a...)
		for k := r.Intn(6); k > 0; k-- {
			at := r.Intn(len(b))
			switch r.Intn(3) {
			case 0:
				b[at] = "z"
			case 1:
				b = append(b[:at:at], append([]string{b[at]}, b[at:]...)...)
			default:
				if len(b) > 1 {
					b = append(b[:at:at], b[at+1:]...)
				}
			}
		}
		check(a, b)
		check(b, a)
	}
}

// 空の並び (元に無いファイル) は 1 行の空行ではない。
func TestLineDiffEmpty(t *testing.T) {
	if got := core.LineDiffForTest(nil, []string{"", "a"}); !reflect.DeepEqual(got, []string{"+1: ", "+2: a"}) {
		t.Errorf("空からの差分 = %v", got)
	}
	if got := core.LineDiffForTest([]string{"a"}, nil); !reflect.DeepEqual(got, []string{"-1: a"}) {
		t.Errorf("空への差分 = %v", got)
	}
	if got := core.LineMatchesForTest([]string{"a", "x", "b"}, []string{"b", "a", "b"}); !reflect.DeepEqual(got, []int{1, -1, 2}) {
		t.Errorf("対応 = %v", got)
	}
}

// メモリは行の数に比例する: 2 万行どうしの全部違う並びと、同じ行の多い並びの対応を、行の数の積の表 (4 億の欄) を持たずに取る。
func TestLineMatchesLarge(t *testing.T) {
	const n = 20000
	a, b := make([]string, n), make([]string, n)
	for i := range a {
		a[i], b[i] = fmt.Sprintf("a%d", i), fmt.Sprintf("b%d", i)
		if i%3 == 0 {
			a[i] = ""
		}
		if i%5 == 0 {
			b[i] = ""
		}
	}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := time.Now()
	at := core.LineMatchesForTest(a, b)
	took := time.Since(start)
	runtime.ReadMemStats(&after)
	same := 0
	for _, j := range at {
		if j >= 0 {
			same++
		}
	}
	if same != n/5 {
		t.Errorf("対応した行 = %d, want %d", same, n/5)
	}
	if used := after.TotalAlloc - before.TotalAlloc; used > 64<<20 {
		t.Errorf("使ったメモリ = %d MB", used>>20)
	}
	t.Logf("%d 行どうし: %v", n, took)
}
