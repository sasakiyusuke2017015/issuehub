//go:build unix

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// checkout が 2 つ目の本文の書き込みで止まったら、書いた件数・控えの今の様子 (初めての置き場ではまだ無い・前の控えが
// あれば前のまま)・同じ checkout を流し直す、を言う。流し直すと本文と控えが揃う。
func TestCheckoutWriteFailureTellsRerun(t *testing.T) {
	client, _, _ := clientFixture(t)
	for _, c := range []struct {
		name  string
		first bool // 先に P-0001 だけを取り出して控えを作っておく
		state string
	}{
		{"初めての置き場", false, "1 件の本文は書いたが、控えはまだ無い (この置き場は records status と push で扱えない)"},
		{"控えのある置き場", true, "1 件の本文は書いたが、控えは前のまま (書いた記録は records status に変更と出る)"},
	} {
		dir := t.TempDir()
		if c.first {
			mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
		}
		issues := filepath.Join(dir, "issues")
		if err := os.Mkdir(issues, 0o555); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(issues, 0o755)
		if f, err := os.Create(filepath.Join(issues, "probe")); err == nil {
			f.Close()
			t.Skip("書けないディレクトリに書ける (root で流している)")
		}
		r := runWith(client, "records", "checkout", "sample", "P-0001", "I-0001", "--dir", dir)
		if r.code == 0 || r.stdout != "plans/P-0001-sample.md\n" ||
			!strings.Contains(r.stderr, "I-0001 (issues/I-0001-sample.md) を書けなかった") || !strings.Contains(r.stderr, c.state) ||
			!strings.Contains(r.stderr, "同じ records checkout を流し直す") {
			t.Fatalf("%s: checkout = %+v", c.name, r)
		}
		if _, err := os.Stat(filepath.Join(dir, stateFile)); errors.Is(err, os.ErrNotExist) == c.first {
			t.Fatalf("%s: 控えの有無が言ったことと違う: %v", c.name, err)
		}
		if err := os.Chmod(issues, 0o755); err != nil {
			t.Fatal(err)
		}
		mustRun(t, client, "records", "checkout", "sample", "P-0001", "I-0001", "--dir", dir)
		if s := mustRun(t, client, "records", "status", dir); strings.Contains(s.stdout, "P-0001") || strings.Contains(s.stdout, "I-0001") {
			t.Fatalf("%s: 流し直した後の status: %+v", c.name, s)
		}
	}
}

// 記録のパスが FIFO (書き手のいない名前付きパイプ) でも、status・push・checkout は読み取りで待たずにすぐ止まり、
// 置き場のロックを外す。
func TestRecordPathFIFODoesNotBlock(t *testing.T) {
	client, _, _ := clientFixture(t)
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "I-0001", "--dir", dir)
	issue := filepath.Join(dir, "issues", "I-0001-sample.md")
	if err := os.Remove(issue); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(issue, 0o644); err != nil {
		t.Skipf("FIFO を作れない: %v", err)
	}
	version := projectVersion(t, client)
	for _, args := range [][]string{
		{"records", "status", dir},
		{"records", "push", dir, "-m", "送る"},
		{"records", "checkout", "sample", "I-0001", "--dir", dir},
	} {
		done := make(chan result, 1)
		go func() { done <- runWith(client, args...) }()
		select {
		case r := <-done:
			if r.code == 0 || !strings.Contains(r.stderr, "通常のファイルでない") {
				t.Fatalf("%v = %+v", args, r)
			}
		case <-time.After(20 * time.Second):
			// 待っている読み取りを終わらせてから落とす
			if w, err := os.OpenFile(issue, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
				w.Close()
			}
			t.Fatalf("%v が FIFO の読み取りで待った", args)
		}
		if _, err := os.Lstat(filepath.Join(dir, lockFile)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%v の後に置き場のロックが残った: %v", args, err)
		}
	}
	if projectVersion(t, client) != version {
		t.Fatal("FIFO の置き場から送った")
	}
}
