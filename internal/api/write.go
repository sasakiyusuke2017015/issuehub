package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"issuehub/internal/store"
)

// 書き込みの口 (POST)。token (Authorization: Bearer) が要る。token ごとに 1 分 600 回まで。

const (
	rateLimit  = 600
	rateWindow = time.Minute
	// maxBodyBytes は要求の JSON の読み取りの上限。本文の合計 (store.MaxChangeBytes) と本文でない欄の合計 (maxFieldBytes) は読んだ値で照らすので、
	// ここは両方が上限いっぱいで JSON のエスケープで最も膨らんだ形 (1 バイトが < の 6 バイト) と、構文 (括弧・区切り・空白) の分の 1MiB を収める
	maxBodyBytes = 6*(store.MaxChangeBytes+maxFieldBytes) + 1<<20
	// maxFieldBytes は本文 (body) でない欄 (message・images・題名・欄の名前など) の、読んだ値の合計の上限
	maxFieldBytes = 1 << 20
)

// fieldBytes は要求の JSON のうち、本文 (body の文字列。欄の名前は、復号と同じに大文字と小文字を区別しない) でない
// 欄の名前と値の、読んだ後の大きさの合計。読めない JSON は 0 (形の誤りは decodeStrict が返す)。
func fieldBytes(raw []byte) int {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil {
		return 0
	}
	var size func(v any) int
	size = func(v any) int {
		switch x := v.(type) {
		case string:
			return len(x)
		case json.Number:
			return len(x)
		case []any:
			n := 0
			for _, e := range x {
				n += size(e)
			}
			return n
		case map[string]any:
			n := 0
			for k, e := range x {
				n += len(k)
				if _, isText := e.(string); strings.EqualFold(k, "body") && isText {
					continue
				}
				n += size(e)
			}
			return n
		}
		return 0
	}
	return size(v)
}

// limiter は token ごとの回数の上限 (1 分の窓)。
type limiter struct {
	mu      sync.Mutex
	windows map[int64]*window
	now     func() time.Time
}

type window struct {
	start time.Time
	count int
}

func (l *limiter) allow(id int64) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	t := l.now()
	w := l.windows[id]
	if w == nil || t.Sub(w.start) >= rateWindow {
		w = &window{start: t}
		l.windows[id] = w
	}
	w.count++
	return w.count <= rateLimit
}

func (s *server) authenticate(req *http.Request) (store.Principal, error) {
	h := req.Header.Get("Authorization")
	// 認証の方式の名前は大文字と小文字を区別しない (RFC 9110 11.1)
	scheme, value, ok := strings.Cut(h, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(value) == "" {
		return store.Principal{}, &store.Error{Status: 401, Code: "unauthorized", Message: "token が要る (Authorization: Bearer <token>)"}
	}
	who, err := s.store.Authenticate(req.Context(), strings.TrimSpace(value))
	if err != nil {
		return who, err
	}
	if !s.limits.allow(who.TokenID) {
		return who, &store.Error{Status: 429, Code: "rate_limited", Message: "token ごとの回数の上限 (1 分 600 回) を超えた"}
	}
	return who, nil
}

// readWrite は書き込みの要求を読む: 認証・本文・要求の指紋・dryRun。
func (s *server) readWrite(req *http.Request) (store.WriteMeta, []byte, error) {
	who, err := s.authenticate(req)
	if err != nil {
		return store.WriteMeta{}, nil, err
	}
	// 書けない token には入力の中身の当否を返さない (認証 → 権限 → 入力の検査の順)。store も書く前に同じ権限を確かめる
	if err := who.Allows(req.PathValue("project")); err != nil {
		return store.WriteMeta{}, nil, err
	}
	if err := checkQuery(req, writeKeys); err != nil {
		return store.WriteMeta{}, nil, err
	}
	q, err := query(req)
	if err != nil {
		return store.WriteMeta{}, nil, err
	}
	dry := false
	switch v := q.Get("dryRun"); v {
	case "", "0", "false":
	case "1", "true":
		dry = true
	default:
		return store.WriteMeta{}, nil, badRequest("dryRun は 1 か true: %q", v)
	}
	body, err := io.ReadAll(io.LimitReader(req.Body, maxBodyBytes+1))
	if err != nil {
		return store.WriteMeta{}, nil, badRequest("本文が読めない: %v", err)
	}
	if len(body) > maxBodyBytes {
		return store.WriteMeta{}, nil, &store.Error{Status: 413, Code: "too_large", Message: "要求が大きすぎる"}
	}
	// 先頭の BOM は 1 つ取り除いて読む (Windows の道具が JSON の先頭に付ける)。以下の検査・指紋・保存はすべて取り除いた後のバイト列を読む
	body = bytes.TrimPrefix(body, []byte("\xef\xbb\xbf"))
	// encoding/json は不正な UTF-8 と対にならないサロゲートを U+FFFD に置き換えて読むので、黙って別の文字を保存しないよう読む前に 400 にする
	if !utf8.Valid(body) {
		return store.WriteMeta{}, nil, badRequest("要求の本文が UTF-8 でない")
	}
	if at := unpairedSurrogate(body); at >= 0 {
		return store.WriteMeta{}, nil, badRequest("要求の JSON の文字列に対にならないサロゲートのエスケープがある (%d バイト目)", at)
	}
	if fieldBytes(body) > maxFieldBytes {
		return store.WriteMeta{}, nil, &store.Error{Status: 413, Code: "too_large", Message: "本文でない欄 (message・images・題名など) の合計が 1MiB を超える"}
	}
	dryKey := "0"
	if dry {
		dryKey = "1"
	}
	h := sha256.New()
	for _, part := range []string{req.Method, req.URL.Path, dryKey} {
		h.Write([]byte(part))
		h.Write([]byte{0})
	}
	// 本文は写さずに指紋に通す (上限いっぱいの要求で 37MiB の写しを持たない)
	h.Write(body)
	h.Write([]byte{0})
	return store.WriteMeta{Who: who, Channel: "api", Fingerprint: hex.EncodeToString(h.Sum(nil)), DryRun: dry}, body, nil
}

// checkOpFields は、操作が使わない欄 (store.OpFields の外) を 400 にする。読んで捨てると、送った値が効いたと誤って読める。
// images はどの操作にも置いてよく、受けない操作では store が 422 invalid_image_ref を返す。body は decodeStrict が読めた後に呼ぶ。
// 道具と構成の操作は null も 400 にする: 復号は null を省略と同じに読むので、省けない改訂と世代の照らしや、opId の送り直しの保護が黙って外れる。
func checkOpFields(op string, body []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return badRequest("要求の JSON が読めない: %v", err)
	}
	allowed := append([]string{"opId", "baseGeneration", "images"}, store.OpFields[op]...)
	if !slices.Contains(store.CatalogOps, op) {
		allowed = append(allowed, "base")
	} else if err := refuseNull(body); err != nil {
		return err
	}
	for k := range fields {
		// 構造体への復号は欄の名前の大文字と小文字を区別しないので、ここも同じに照らす
		if !slices.ContainsFunc(allowed, func(a string) bool { return strings.EqualFold(a, k) }) {
			return badRequest("%s は欄 %s を使わない (使う欄: %s)", op, k, strings.Join(store.OpFields[op], "・"))
		}
	}
	return nil
}

// refuseNull は、要求のどこかに null があれば 400 にする (復号は null を欄の省略と同じに読む)。
func refuseNull(body []byte) error {
	path, ok := nullPath(body)
	if !ok {
		return nil
	}
	if path == "" {
		path = "要求の本文"
	}
	return badRequest("%s に null は使えない (既定にするなら欄を省く)", path)
}

// unpairedSurrogate は JSON の文字列の中で、下位が続かない上位のサロゲートのエスケープ (\uD800〜\uDBFF) か、
// 上位に続かない下位のサロゲートのエスケープ (\uDC00〜\uDFFF) の位置を返す。無ければ -1。文字列の外と、読めない JSON の形は見ない (decodeStrict が返す)。
func unpairedSurrogate(b []byte) int {
	hex4 := func(i int) (rune, bool) {
		if i+6 > len(b) || b[i] != '\\' || b[i+1] != 'u' {
			return 0, false
		}
		var r rune
		for _, c := range b[i+2 : i+6] {
			switch {
			case '0' <= c && c <= '9':
				r = r<<4 | rune(c-'0')
			case 'a' <= c && c <= 'f':
				r = r<<4 | rune(c-'a'+10)
			case 'A' <= c && c <= 'F':
				r = r<<4 | rune(c-'A'+10)
			default:
				return 0, false
			}
		}
		return r, true
	}
	inString := false
	for i := 0; i < len(b); i++ {
		c := b[i]
		if !inString {
			if c == '"' {
				inString = true
			}
			continue
		}
		switch c {
		case '"':
			inString = false
		case '\\':
			r, ok := hex4(i)
			if !ok {
				i++ // \" \\ などの 2 文字のエスケープ
				continue
			}
			switch {
			case 0xD800 <= r && r <= 0xDBFF:
				low, ok := hex4(i + 6)
				if !ok || low < 0xDC00 || low > 0xDFFF {
					return i
				}
				i += 11
			case 0xDC00 <= r && r <= 0xDFFF:
				return i
			default:
				i += 5
			}
		}
	}
	return -1
}

// decodeStrict は知らない欄を 400 にして JSON を読む。要求は JSON の値 1 つと後ろの空白だけで、後ろに何か (閉じ括弧・
// 2 つ目の値・不正な文字) があれば 400 (dec.More は配列とオブジェクトの中の次の要素を見るので、閉じ括弧で偽になる)。
func decodeStrict(body []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return badRequest("要求の JSON が読めない: %v", err)
	}
	var rest json.RawMessage
	if err := dec.Decode(&rest); !errors.Is(err, io.EOF) {
		return badRequest("要求の JSON の後ろに余りがある")
	}
	return nil
}

func writeResult(w http.ResponseWriter, res store.WriteResult) {
	status := 201
	if res.DryRun {
		status = 200
	}
	writeJSON(w, status, res)
}

func (s *server) submitChangeset(w http.ResponseWriter, req *http.Request) error {
	meta, body, err := s.readWrite(req)
	if err != nil {
		return err
	}
	var in store.ChangesetInput
	if err := decodeStrict(body, &in); err != nil {
		return err
	}
	res, err := s.store.Submit(req.Context(), req.PathValue("project"), meta, in)
	if err != nil {
		return err
	}
	writeResult(w, res)
	return nil
}

func (s *server) createIssue(w http.ResponseWriter, req *http.Request) error {
	meta, body, err := s.readWrite(req)
	if err != nil {
		return err
	}
	var in store.IssueInput
	if err := decodeStrict(body, &in); err != nil {
		return err
	}
	res, err := s.store.CreateIssue(req.Context(), req.PathValue("project"), meta, in)
	if err != nil {
		return err
	}
	writeResult(w, res)
	return nil
}

func (s *server) createNote(w http.ResponseWriter, req *http.Request) error {
	meta, body, err := s.readWrite(req)
	if err != nil {
		return err
	}
	var in store.NoteInput
	if err := decodeStrict(body, &in); err != nil {
		// images と添付の欄は受けない (メモの添付は、画像と添付の置き場ができるまで受けない)
		return err
	}
	res, err := s.store.CreateNote(req.Context(), req.PathValue("project"), meta, in)
	if err != nil {
		return err
	}
	writeResult(w, res)
	return nil
}

func (s *server) recordOp(w http.ResponseWriter, req *http.Request) error {
	meta, body, err := s.readWrite(req)
	if err != nil {
		return err
	}
	op := req.PathValue("op")
	if !slices.Contains(store.Ops, op) {
		return &store.Error{Status: 404, Code: "not_found", Message: "操作が無い: " + op}
	}
	var in store.OpInput
	if err := decodeStrict(body, &in); err != nil {
		return err
	}
	if err := checkOpFields(op, body); err != nil {
		return err
	}
	res, err := s.store.Op(req.Context(), req.PathValue("project"), req.PathValue("id"), op, meta, in)
	if err != nil {
		return err
	}
	writeResult(w, res)
	return nil
}

// checkCatalogTitle は、道具と構成の作成で null の title を断る。復号は null を欄の省略と同じ nil にするので、title を受けない
// 種類に付いた欄を store が見つけられない。
func checkCatalogTitle(kind string, body []byte) error {
	if kind != "tool" && kind != "kit" {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return badRequest("要求の JSON が読めない: %v", err)
	}
	for k, v := range fields {
		// 復号は欄の名前の大文字と小文字を区別しない
		if strings.EqualFold(k, "title") && string(v) == "null" {
			return badRequest("%s に null は使えない (%s は title を受けない)", k, kind)
		}
	}
	return nil
}

func (s *server) createRecord(w http.ResponseWriter, req *http.Request) error {
	meta, body, err := s.readWrite(req)
	if err != nil {
		return err
	}
	var in store.RecordInput
	if err := decodeStrict(body, &in); err != nil {
		return err
	}
	if err := checkCatalogTitle(in.Kind, body); err != nil {
		return err
	}
	res, err := s.store.CreateRecord(req.Context(), req.PathValue("project"), meta, in)
	if err != nil {
		return err
	}
	writeResult(w, res)
	return nil
}
