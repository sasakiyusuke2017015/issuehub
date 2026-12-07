// Package dbtest はテストごとに使い捨ての DB を作る。
//
// ISSUEHUB_TEST_DATABASE_URL に、DB を作れる利用者の接続先を入れる (例 postgres://postgres:test@127.0.0.1:55432/postgres)。
// 無ければ DB を使うテストを飛ばす。CI (環境変数 CI がある) では飛ばさずに落とす。
package dbtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
)

// URL は使い捨ての空の DB を作り、その接続先を返す。テストの終わりに消す。
func URL(t testing.TB) string {
	t.Helper()
	admin := os.Getenv("ISSUEHUB_TEST_DATABASE_URL")
	if admin == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("CI では ISSUEHUB_TEST_DATABASE_URL が要る")
		}
		t.Skip("ISSUEHUB_TEST_DATABASE_URL が無いので DB を使うテストを飛ばす")
	}
	b := make([]byte, 6)
	rand.Read(b)
	name := "issuehub_test_" + hex.EncodeToString(b)
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		t.Fatalf("テストの DB に繋がらない: %v", err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c, err := pgx.Connect(context.Background(), admin)
		if err != nil {
			return
		}
		defer c.Close(context.Background())
		c.Exec(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
	})
	u, err := url.Parse(admin)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	return u.String()
}
