package forge

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// User は forge の利用者。権限は ID に結ぶ (名前は変えられ、別の人が取り直せる)。
type User struct {
	ID    int64
	Login string
}

// UserReader は利用者の名前を今の ID に引く口。
type UserReader interface {
	// User は name の利用者を読む。無ければ ErrNoUser
	User(ctx context.Context, name string) (User, error)
}

// ErrNoUser は利用者が forge に無い。
var ErrNoUser = errors.New("利用者が無い")

func (g *Gitea) User(ctx context.Context, name string) (User, error) { return readUser(ctx, g.h, name) }
func (g *GitHub) User(ctx context.Context, name string) (User, error) {
	return readUser(ctx, g.h, name)
}

func readUser(ctx context.Context, h httpDo, name string) (User, error) {
	if name == "" || dotSegment(name) {
		return User{}, fmt.Errorf("利用者の名前にならない: %q", name)
	}
	var v struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
		Type  string `json:"type"` // GitHub だけ (User・Organization・Bot)
	}
	path := "/users/" + url.PathEscape(name)
	if _, err := h.get(ctx, path, nil, '{', &v); errors.Is(err, ErrNotFound) {
		return User{}, fmt.Errorf("%w: %s", ErrNoUser, name)
	} else if err != nil {
		return User{}, err
	}
	switch {
	case v.ID < 1 || !strings.EqualFold(v.Login, name):
		return User{}, fmt.Errorf("forge の API の応答の形が違う (%s): %q (ID %d) が返った", path, v.Login, v.ID)
	case v.Type != "" && v.Type != "User":
		return User{}, fmt.Errorf("%s は人の利用者でない (%s)", v.Login, v.Type)
	}
	return User{ID: v.ID, Login: v.Login}, nil
}
