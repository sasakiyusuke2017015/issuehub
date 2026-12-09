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

// fieldBytes は要求の JSON のうち、本文 (body の文字列) でない欄の名前と値の、読んだ後の大きさの合計。読めない JSON は 0 (形の誤りは decodeStrict が返す)。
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
				if _, isText := e.(string); k == "body" && isText {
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
	value, ok := strings.CutPrefix(h, "Bearer ")
	if !ok || strings.TrimSpace(value) == "" {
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
	if fieldBytes(body) > maxFieldBytes {
		return store.WriteMeta{}, nil, &store.Error{Status: 413, Code: "too_large", Message: "本文でない欄 (message・images・題名など) の合計が 1MiB を超える"}
	}
	dryKey := "0"
	if dry {
		dryKey = "1"
	}
	h := sha256.New()
	for _, part := range []string{req.Method, req.URL.Path, dryKey, string(body)} {
		h.Write([]byte(part))
		h.Write([]byte{0})
	}
	return store.WriteMeta{Who: who, Channel: "api", Fingerprint: hex.EncodeToString(h.Sum(nil)), DryRun: dry}, body, nil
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
		// images と添付の欄は受けない (添付は PR 4 から)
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
	res, err := s.store.Op(req.Context(), req.PathValue("project"), req.PathValue("id"), op, meta, in)
	if err != nil {
		return err
	}
	writeResult(w, res)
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
	res, err := s.store.CreateRecord(req.Context(), req.PathValue("project"), meta, in)
	if err != nil {
		return err
	}
	writeResult(w, res)
	return nil
}
