package forge_test

import (
	"errors"
	"strings"
	"testing"

	"issuehub/internal/forge"
)

// 名前を今のユーザー ID に引く。名前は大文字と小文字を区別せず、返る表示の名前は forge の綴り。
func TestUser(t *testing.T) {
	for kind, c := range clients(t) {
		users := c.client.(forge.UserReader)
		c.srv.PutUser("SomeOne", 42)
		u, err := users.User(ctx, "someone")
		if err != nil || u != (forge.User{ID: 42, Login: "SomeOne"}) {
			t.Errorf("%s = %+v %v", kind, u, err)
		}
		if _, err := users.User(ctx, "nobody"); !errors.Is(err, forge.ErrNoUser) {
			t.Errorf("%s 無い利用者 = %v", kind, err)
		}
		c.srv.Reset()
		for _, name := range []string{"", ".", ".."} {
			if _, err := users.User(ctx, name); err == nil {
				t.Errorf("%s 名前 %q が通った", kind, name)
			}
		}
		if n := len(c.srv.Calls()); n != 0 {
			t.Errorf("%s 名前にならない値で %d 回引いた", kind, n)
		}
		// 名前に / や ? が入っても、別の口を引かない
		if _, err := users.User(ctx, "a/../someone?x="); !errors.Is(err, forge.ErrNoUser) {
			t.Errorf("%s 区切りの入った名前 = %v", kind, err)
		}
		// 欄の欠けた応答・別の利用者の応答は、権限を付ける相手を取り違えるので誤り
		for name, body := range map[string]string{"ID が無い": `{"login":"SomeOne"}`, "別の名前": `{"id":7,"login":"other"}`, "null": `null`, "空": ``} {
			c.srv.Rewrite(func(uri string) bool { return strings.Contains(uri, "/users/") }, raw(body))
			if u, err := users.User(ctx, "someone"); err == nil {
				t.Errorf("%s %s = %+v", kind, name, u)
			}
		}
		c.srv.FailNext("/users/", 1)
		if _, err := users.User(ctx, "someone"); err == nil || errors.Is(err, forge.ErrNoUser) || strings.Contains(err.Error(), "secret") {
			t.Errorf("%s 500 = %v", kind, err)
		}
	}
}

// GitHub の組織と bot は人の主体にならない。
func TestGitHubUserIsAPerson(t *testing.T) {
	c := clients(t)["github"]
	c.srv.Rewrite(func(uri string) bool { return strings.Contains(uri, "/users/") }, raw(`{"id":7,"login":"acme","type":"Organization"}`))
	c.srv.PutUser("acme", 7)
	if u, err := c.client.(forge.UserReader).User(ctx, "acme"); err == nil {
		t.Errorf("組織 = %+v", u)
	}
}
