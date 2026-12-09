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
