package main

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"issuehub/core"
	"issuehub/internal/api"
	"issuehub/internal/store"
)

// 書き込みのコマンド: 操作の口・起票・記録の作成・メモ。ISSUEHUB_URL のサーバへ ISSUEHUB_TOKEN で送る。

// postJSON は書き込みの口へ JSON を送り、応答の WriteResult を返す。要求に opId が無ければ 1 つ作って付け、
// 応答の前に接続が切れたとき・成功の応答の本文が途中で切れたとき・成功の応答がこの要求の結果の形でないとき・
// 5xx のときは同じ opId で送り直す (同じ書き込みを二重に入れない)。
func postJSON(e env, endpoint string, in any) (store.WriteResult, error) {
	var res store.WriteResult
	token, err := required(e, "ISSUEHUB_TOKEN")
	if err != nil {
		return res, err
	}
	body, err := withOpID(in)
	if err != nil {
		return res, err
	}
	want, err := expectedResult(endpoint, in)
	if err != nil {
		return res, err
	}
	var last error
	unknown := false
	for attempt := range postAttempts {
		if attempt > 0 {
			time.Sleep(postRetryWait * time.Duration(attempt))
		}
		res, outcome, err := postOnce(endpoint, token, body, want)
		if err == nil {
			return res, nil
		}
		if outcome == postFinal {
			return res, unknownNote(err, unknown)
		}
		unknown = unknown || outcome == postUnknown
		last = err
	}
	return res, unknownNote(last, unknown)
}

// unknownNote は、先の試行に入ったか分からない失敗があったとき、最後の誤り (送り直しを使い切った・断られて止めた) に
// 確かめる案内を足す。先の試行が入っていれば、同じコマンドを流し直すと別の opId で二重に入る。
func unknownNote(err error, unknown bool) error {
	if !unknown {
		return err
	}
	return fmt.Errorf("%w (先の送信は入ったか分からないまま終わった (応答の前に切れた・issuehub が断ったと言えない 5xx) ので、入っているかもしれない。流し直す前に changesets list か記録の一覧 (改訂の候補は tools proposals list --state all) で確かめる)", err)
}

const postAttempts = 3

// maxResponseBytes は成功の応答の本文を読む上限。サーバの WriteResult はこれより十分小さいので、超える本文は issuehub の
// 応答と言えない (入ったか分からない側)。503 は拒否の本文の長さまでしか読まない (readRefusal)。誤りの文 (409 の
// base_conflict は記録の今の本文を details に返す) は大きくなりうるので、この上限を掛けない。
const maxResponseBytes = 8 << 20

// postOutcome は 1 回の送信の失敗の種類。
type postOutcome int

const (
	postFinal   postOutcome = iota // 送り直さない (成功・断られた)
	postRefused                    // 入れる前に断られた (接続を張る前の失敗・api.IsRefusal の 503)。同じ opId で送り直す
	postUnknown                    // 入ったか分からない (応答の前に切れた・成功の本文が途中で切れた・ほかの 5xx)。同じ opId で送り直す
)

var postRetryWait = time.Second

// checkUTF8 は送る文字列が UTF-8 かを確かめる。encoding/json は不正な UTF-8 を U+FFFD に置き換えて送るので、
// 置き換わった文字を黙って保存させないよう、送る前に止める。ファイルから読んだ本文・引数・要求の全部の欄がここを通る。
func checkUTF8(what, s string) error {
	if !utf8.ValidString(s) {
		return fmt.Errorf("%s が UTF-8 でない (何も送っていない。UTF-8 で保存し直す)", what)
	}
	return nil
}

// bom は UTF-8 の BOM (U+FEFF)。
const bom = "\xef\xbb\xbf"

// readText はファイルから読んだ本文の先頭の BOM を 1 つ取り除き、UTF-8 かを確かめる (サーバの書く口は BOM で始まる本文を
// 断るので、送る前に取り除く)。
func readText(what string, raw []byte) (string, error) {
	s := string(contentOf(raw))
	return s, checkUTF8(what, s)
}

// checkStrings は要求の値の中の文字列 (構造体の欄・ポインタ・map のキーと値・slice) をすべて checkUTF8 に通す。
func checkStrings(v reflect.Value) error {
	switch v.Kind() {
	case reflect.String:
		s := v.String()
		head := s
		if len(head) > 40 {
			head = head[:40] + "…"
		}
		return checkUTF8("送る値 "+strconv.Quote(head), s)
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			return checkStrings(v.Elem())
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				if err := checkStrings(v.Field(i)); err != nil {
					return err
				}
			}
		}
	case reflect.Map:
		for it := v.MapRange(); it.Next(); {
			if err := checkStrings(it.Key()); err != nil {
				return err
			}
			if err := checkStrings(it.Value()); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			if err := checkStrings(v.Index(i)); err != nil {
				return err
			}
		}
	}
	return nil
}

// withOpID は要求の JSON に opId が無ければ新しい UUID を足す。要求の文字列が UTF-8 でなければ送らずに止める。
func withOpID(in any) ([]byte, error) {
	if err := checkStrings(reflect.ValueOf(in)); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	if _, ok := m["opId"]; ok {
		return raw, nil
	}
	id, err := newUUID()
	if err != nil {
		return nil, err
	}
	m["opId"], _ = json.Marshal(id)
	return json.Marshal(m)
}

func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:], nil
}

// hasDetails は誤りの details に中身があるか (null・空のオブジェクト・空の配列は無い)。
func hasDetails(d any) bool {
	switch v := d.(type) {
	case nil:
		return false
	case map[string]any:
		return len(v) > 0
	case []any:
		return len(v) > 0
	}
	return true
}

// resultWant は、成功の応答がこの要求の結果と言えるための条件。サーバは作った記録・本文を変えた記録・消した記録の
// ID をすべて records に返し、同じ変更で書き直した生成物 (フローなど) も足す。応答の records は要求に無い ID を含みうる。
type resultWant struct {
	dryRun     bool
	created    map[string]string // 作る記録の key → 種類 (key の集まりは過不足なく一致させる)
	records    []string          // 応答の records に要る ID (更新・削除・操作の対象)
	generation string            // 要求の baseGeneration (空なら照らさない)
	reusable   bool              // ng-issue: 既にある起票を返すときは何も書かず、records は空
	unchanged  bool              // 道具と構成の、値の変わらないことがある操作: 変わらなければ records は空で、revisions に対象の改訂がある
	revision   int               // tool-state・tool-scope: 要求の、読んだ道具の改訂。変わらなければ応答の改訂と同じ (0 なら照らさない)
	proposals  []proposalWant    // 改訂の候補の操作: 応答の proposals の 1 件ずつ (空ならほかの書き込みで、照らさない)
}

// proposalWant は改訂の候補の操作の応答 1 件の条件。作る操作は number が 0 で、道具と元の改訂を送った順に照らす。
// 候補 1 つへの操作は、要求が道具と元の改訂を言わない (tool は空・base は 0) ので、形だけを見る。
type proposalWant struct {
	number, base int
	tool, state  string
	version      int  // 応答の候補の版 (作る操作が既にある候補を返したときは、1 以上ならよい)
	advances     bool // 版が 1 つ進むことがある操作 (直す・付け替える。何も変えなければ進まない)
}

// check は応答の 1 件を読み、条件に合うかを見る。欄は決まった綴りで全部あること (サーバはどの欄も省かない)。
func (w proposalWant) check(raw json.RawMessage) (store.ProposalResult, error) {
	var got store.ProposalResult
	fields, err := jsonObject(raw)
	if err != nil {
		return got, err
	}
	for name, dst := range map[string]any{"number": &got.Number, "tool": &got.Tool, "version": &got.Version, "baseRevision": &got.BaseRevision, "state": &got.State, "existing": &got.Existing} {
		v, ok := fields[name]
		if !ok || string(v) == "null" {
			return got, fmt.Errorf("%s が無い", name)
		}
		if err := json.Unmarshal(v, dst); err != nil {
			return got, fmt.Errorf("%s が読めない: %v", name, err)
		}
	}
	switch {
	case got.Number < 1 || w.number > 0 && got.Number != w.number:
		return got, fmt.Errorf("番号 (%d) が要求と合わない", got.Number)
	case !core.IsToolID(got.Tool) || w.tool != "" && got.Tool != w.tool:
		return got, fmt.Errorf("道具 (%s) が要求と合わない", got.Tool)
	case got.BaseRevision < 1 || w.base > 0 && got.BaseRevision != w.base:
		return got, fmt.Errorf("元の改訂 (%d) が要求と合わない", got.BaseRevision)
	case got.State != w.state:
		return got, fmt.Errorf("状態 (%s) が %s でない", got.State, w.state)
	case w.number > 0 && got.Existing:
		return got, fmt.Errorf("候補 1 つへの操作なのに、既にある候補を返した印 (existing) がある")
	case got.Version != w.version && !(w.advances && got.Version == w.version+1) && !(w.number == 0 && got.Existing && got.Version > 1):
		return got, fmt.Errorf("候補の版 (%d) が要求と合わない", got.Version)
	}
	return got, nil
}

// expectedResult は送る要求から resultWant を組む。サーバは作る記録の key だけを created に返す
// (起票・メモ・記録の作成は種類の名前、ng-issue は issue、変更のまとまりは key を付けた作成)。
// 世代は、要求に baseGeneration があれば応答と同じになる (サーバは世代の違う要求を、保存済みの結果を返すより先に 409 で断る)。
func expectedResult(endpoint string, in any) (resultWant, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return resultWant{}, err
	}
	v := u.Query().Get("dryRun")
	w := resultWant{dryRun: v == "1" || v == "true", created: map[string]string{}}
	switch x := in.(type) {
	case store.IssueInput:
		w.created["issue"] = "issue"
	case store.NoteInput:
		w.created["note"] = "note"
	case store.RecordInput:
		w.created[x.Kind] = x.Kind
	case store.ChangesetInput:
		w.generation = x.BaseGeneration
		for _, c := range x.Changes {
			switch {
			case c.Op == "create" && c.Key != "":
				w.created[c.Key] = c.Kind
			case c.Op == "update" || c.Op == "delete":
				w.records = append(w.records, c.ID)
			}
		}
	case store.ProposalsInput:
		w.generation = x.BaseGeneration
		for _, p := range x.Proposals {
			w.proposals = append(w.proposals, proposalWant{tool: p.Tool, base: *p.Revision, version: 1, state: "open"})
		}
	case store.ProposalOpInput:
		w.generation = x.BaseGeneration
		segs := strings.Split(u.EscapedPath(), "/")
		n := len(segs)
		if n < 4 || segs[n-4] != "proposals" || segs[n-2] != "ops" {
			return resultWant{}, fmt.Errorf("候補の操作の口でない: %s", endpoint)
		}
		p := proposalWant{version: *x.Version, state: "open"}
		if p.number, err = strconv.Atoi(segs[n-3]); err != nil {
			return resultWant{}, err
		}
		switch segs[n-1] {
		case "proposal-accept":
			p.state = "accepted"
		case "proposal-reject":
			p.state = "rejected"
		default:
			p.advances = true
		}
		w.proposals = []proposalWant{p}
	case store.OpInput:
		w.generation = x.BaseGeneration
		segs := strings.Split(u.EscapedPath(), "/")
		n := len(segs)
		if n < 4 || segs[n-4] != "records" || segs[n-2] != "ops" {
			return resultWant{}, fmt.Errorf("操作の口でない: %s", endpoint)
		}
		id, err := url.PathUnescape(segs[n-3])
		if err != nil {
			return resultWant{}, err
		}
		w.records = append(w.records, id)
		switch segs[n-1] {
		case "ng-issue":
			w.created["issue"], w.reusable = "issue", true
		case "tool-state", "tool-scope":
			w.unchanged = true
			if x.Revision != nil {
				w.revision = *x.Revision
			}
		case "kit-pin", "kit-value":
			// kit-pin の revision は固定する道具の改訂で、応答の構成の改訂とは比べられない
			w.unchanged = true
		}
	}
	return w, nil
}

// checkResult は成功の応答の本文を WriteResult として読み、公開している形 (必須の欄・版は 1 以上・世代がある) と
// 状態 (入れたら 201・dryRun なら 200)・要求の dryRun・作った記録の key と ID の形・records に対象と作った記録があること・
// 要求の baseGeneration・proposals の件数と 1 件ずつの中身・採った候補の道具の records と改訂が、この要求の結果に合うかを確かめる。
// 合わなければ、代理や別の口の応答か、送り直しの間に入った別の要求の応答を受けたかもしれず、入ったかが分からない。
func checkResult(status int, raw []byte, want resultWant) (store.WriteResult, error) {
	var res store.WriteResult
	var wire struct {
		Version    *int64             `json:"version"`
		Generation *string            `json:"generation"`
		Created    *map[string]string `json:"created"`
		Records    *[]string          `json:"records"`
		DryRun     *bool              `json:"dryRun"`
		Notices    []string           `json:"notices"`
		Revisions  map[string]int     `json:"revisions"`
		Pinned     int                `json:"pinned"`

		Proposals []json.RawMessage `json:"proposals"`
	}
	// 欄は決まった綴りでだけ読む (同じ欄が 2 つ・名前の大文字小文字の違う欄を、どれかに決めて読まない)
	fields, err := jsonObject(raw)
	if err != nil {
		return res, fmt.Errorf("書き込みの応答が読めない: %v", err)
	}
	for name, dst := range map[string]any{"version": &wire.Version, "generation": &wire.Generation, "created": &wire.Created, "records": &wire.Records, "dryRun": &wire.DryRun, "notices": &wire.Notices, "revisions": &wire.Revisions, "pinned": &wire.Pinned, "proposals": &wire.Proposals} {
		if v, ok := fields[name]; ok {
			if err := json.Unmarshal(v, dst); err != nil {
				return res, fmt.Errorf("書き込みの応答の %s が読めない: %v", name, err)
			}
		}
	}
	if wire.Version == nil || wire.Generation == nil || wire.Created == nil || *wire.Created == nil || wire.Records == nil || *wire.Records == nil || wire.DryRun == nil {
		return res, fmt.Errorf("書き込みの応答に version・generation・created・records・dryRun のどれかが無い")
	}
	res = store.WriteResult{Version: *wire.Version, Generation: *wire.Generation, Created: *wire.Created, Records: *wire.Records, DryRun: *wire.DryRun, Notices: wire.Notices, Revisions: wire.Revisions, Pinned: wire.Pinned}
	switch {
	case res.Version < 1 || res.Generation == "":
		return res, fmt.Errorf("書き込みの応答の版 (%d) か世代 (%q) が無い", res.Version, res.Generation)
	case want.generation != "" && res.Generation != want.generation:
		return res, fmt.Errorf("書き込みの応答の世代 (%s) が要求 (%s) と違う", res.Generation, want.generation)
	case res.DryRun != want.dryRun:
		return res, fmt.Errorf("書き込みの応答の dryRun (%v) が要求 (%v) と違う", res.DryRun, want.dryRun)
	case want.dryRun && status != 200 || !want.dryRun && status != 201:
		return res, fmt.Errorf("書き込みの応答の状態 (%d) が要求 (dryRun %v) と合わない", status, want.dryRun)
	case len(res.Created) != len(want.created):
		return res, fmt.Errorf("書き込みの応答の created が要求と合わない: %v", res.Created)
	case len(want.proposals) > 0 && len(wire.Proposals) != len(want.proposals):
		return res, fmt.Errorf("書き込みの応答の proposals の件数 (%d) が要求 (%d) と違う", len(wire.Proposals), len(want.proposals))
	}
	need := slices.Clone(want.records)
	for i, w := range want.proposals {
		p, err := w.check(wire.Proposals[i])
		if err != nil {
			return res, fmt.Errorf("書き込みの応答の proposals の %d 件目: %v", i+1, err)
		}
		if w.state == "accepted" {
			// 道具を変えた採り方は records に道具が入り、改訂は元の改訂より進む。改訂を足さない採り方は records が空で、道具の今の改訂
			// (元の改訂以上) が入る
			least := p.BaseRevision
			if len(res.Records) > 0 {
				need, least = append(need, p.Tool), least+1
			}
			if got := res.Revisions[p.Tool]; got < least {
				return res, fmt.Errorf("書き込みの応答の revisions の、採った候補の道具 %s の改訂 (%d) が %d より前", p.Tool, got, least)
			}
		}
		res.Proposals = append(res.Proposals, p)
	}
	for k, kind := range want.created {
		id, ok := res.Created[k]
		if !ok || !store.IsCreatedID(kind, id) {
			return res, fmt.Errorf("書き込みの応答の created が要求と合わない: %v", res.Created)
		}
		need = append(need, id)
	}
	if want.reusable && len(res.Records) == 0 {
		return res, nil
	}
	if want.unchanged && len(res.Records) == 0 {
		for _, id := range need {
			switch got := res.Revisions[id]; {
			case got < 1:
				return res, fmt.Errorf("書き込みの応答の records が空で、revisions に %s の改訂が無い", id)
			case want.revision > 0 && got != want.revision:
				return res, fmt.Errorf("書き込みの応答の records が空で、%s の改訂 (%d) が要求の改訂 (%d) と違う", id, got, want.revision)
			}
		}
		return res, nil
	}
	for _, id := range need {
		if !slices.Contains(res.Records, id) {
			return res, fmt.Errorf("書き込みの応答の records (%s) に %s が無い", strings.Join(res.Records, " "), id)
		}
	}
	return res, nil
}

// postOnce は 1 回送る。失敗の種類で、同じ opId で送り直すかと、入ったか分からないかを返す。
func postOnce(url, token string, body []byte, want resultWant) (store.WriteResult, postOutcome, error) {
	var res store.WriteResult
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return res, postFinal, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	// gzip を自分で頼む。Transport は自分で頼んだときだけ gzip を解き、そのとき Content-Encoding のヘッダを全部消すので、
	// 先頭が gzip で後ろにも符号化を重ねた応答を 1 段だけ解いた本文と区別できなくなる。自分で頼むと Transport は解かずに
	// ヘッダごと渡す (HTTP/1.1 と HTTP/2 とも)。解くのは decodeBody
	req.Header.Set("Accept-Encoding", "gzip")
	r, err := httpClient.Do(req)
	if err != nil {
		// 接続を張る前の失敗 (dial: 接続を断られた・名前が引けない) は要求を送っていないと言えるので、入ったか分からない
		// 失敗に数えない (同じ opId で送り直す)。ほかの誤りは送った後か区別できないので、入ったか分からない側に倒す
		var op *net.OpError
		if errors.As(err, &op) && op.Op == "dial" {
			return res, postRefused, err
		}
		return res, postUnknown, err
	}
	defer r.Body.Close()
	dec, h, exact := decodeBody(r)
	switch {
	case r.StatusCode == 200 || r.StatusCode == 201:
		// 成功の状態の後に本文が途中で切れた・大きすぎた・符号化を解けなかったら、入ったかが分からないので同じ opId で
		// 送り直す (保存済みの結果が返る)。符号化なしを言う identity と空の値は、本文を変えないので成功の読みでは数えない
		// (中身は checkResult が照らす。拒否の判定は exact のまま厳しく見る)
		if !exact && !plainAfterDecode(r.Header) {
			return res, postUnknown, fmt.Errorf("書き込みの応答の Content-Encoding (%s) を解けない", strings.Join(r.Header.Values("Content-Encoding"), ", "))
		}
		raw, err := readResponse(dec)
		if err != nil {
			return res, postUnknown, fmt.Errorf("書き込みの応答が読めない: %v", err)
		}
		if res, err = checkResult(r.StatusCode, raw, want); err != nil {
			return res, postUnknown, err
		}
		return res, postFinal, nil
	case r.StatusCode == 503:
		// 入れる前に断られたと言えるのは、issuehub の返す 503 と一字一句同じ応答だけ。途中の代理や、壊れた・切れた・
		// 大きすぎる本文の 503 は、サーバが書き込みを入れた後に返しうる (代理は成功の応答を 503 に置き換えうる)。
		// ヘッダで候補から外れる応答は本文を先に読まず、誤りの文だけを読む (読み終わりを待たない)
		if !exact || !api.RefusalCandidate(r.StatusCode, h) {
			return res, postUnknown, errorText(url, r, dec)
		}
		raw, refused, rest := readRefusal(r.StatusCode, dec)
		outcome := postUnknown
		if refused {
			outcome = postRefused
		}
		// 誤りの文は、読み止めた本文の続きも読んで出す (大きな本文でも文と code を消さない)
		return res, outcome, errorText(url, r, io.MultiReader(bytes.NewReader(raw), rest))
	}
	// 成否は状態で決める (本文は誤りの文にだけ使う)。サーバや途中の代理は、書き込みを入れた後に 5xx を返しうる。
	// サーバの返さない 2xx (202・204 など) も、入れた後の応答でないと言えない
	outcome := postFinal
	if r.StatusCode >= 500 || r.StatusCode/100 == 2 {
		outcome = postUnknown
	}
	return res, outcome, errorText(url, r, dec)
}

// decodeBody は応答の本文を、Transport が自分で gzip を頼んだときと同じに解く: Content-Encoding の先頭のヘッダの値が gzip
// (大文字小文字を問わない) なら gzip を 1 段解き、ほかは本文のまま。h は解いた後のヘッダ (解いたら Content-Encoding を外す)。
// exact は、解いた本文がサーバの書いた本文そのものと言えるか (Content-Encoding のヘッダが無い、または gzip のヘッダが 1 つだけ)。
// 先頭が gzip で後ろにも符号化を重ねた応答は、解いても exact でない。gzip の頭が壊れていれば、本文を読むと誤りになる。
func decodeBody(r *http.Response) (body io.Reader, h http.Header, exact bool) {
	encodings := r.Header.Values("Content-Encoding")
	if !strings.EqualFold(r.Header.Get("Content-Encoding"), "gzip") {
		return r.Body, r.Header, len(encodings) == 0
	}
	h = r.Header.Clone()
	h.Del("Content-Encoding")
	return &lazyGzip{src: r.Body}, h, len(encodings) == 1
}

// plainAfterDecode は、decodeBody が解いた後に残る符号化が無いか (Content-Encoding の値を , で分けた項目のうち、identity と
// 空でないものが、decodeBody が解いた先頭の gzip 1 つだけか、1 つも無い)。
func plainAfterDecode(h http.Header) bool {
	left := 0
	for _, v := range h.Values("Content-Encoding") {
		for _, item := range strings.Split(v, ",") {
			if item = strings.TrimSpace(item); item != "" && !strings.EqualFold(item, "identity") {
				left++
			}
		}
	}
	if strings.EqualFold(h.Get("Content-Encoding"), "gzip") {
		left--
	}
	return left == 0
}

// lazyGzip は最初の読み取りで gzip の頭を読む (頭が壊れていれば、読み取りの誤りとして返す)。
type lazyGzip struct {
	src io.Reader
	zr  *gzip.Reader
	err error
}

func (z *lazyGzip) Read(p []byte) (int, error) {
	if z.zr == nil && z.err == nil {
		z.zr, z.err = gzip.NewReader(z.src)
	}
	if z.err != nil {
		return 0, z.err
	}
	return z.zr.Read(p)
}

// refusalGrace は、本文が拒否の本文と同じところまで届いた後に、本文の終わりを待つ時間。サーバの拒否は本文の直後に終わるので、
// 終わりが来ないのは途中の代理の応答 (入ったか分からない側)。
var refusalGrace = 2 * time.Second

// readRefusal は 503 の本文を、拒否の本文のどれかの先頭の部分である間だけ読む。拒否の本文と同じところで終われば refused。
// 拒否の本文から外れた時点で読むのを止めるので、読む量は拒否の本文の長さ + 1 回の読み取りの分まで (本文の終わりを待たない)。
// 読んだ分が JSON の値として閉じたら (誤りの文と code はもう読める)、残りの一致と本文の終わりを合わせて refusalGrace だけ待ち、
// 来なければ拒否と認めない (JSON の後ろの改行や本文の終わりを代理が送らずに止めても、クライアントの期限まで待たない)。
// rest は誤りの文に読ませる続き (待ち切れなかったときは、待っている読み取りと重ねて読まないよう空)。
func readRefusal(status int, body io.Reader) (raw []byte, refused bool, rest io.Reader) {
	buf := make([]byte, 512)
	for {
		n, err := body.Read(buf)
		raw = append(raw, buf[:n]...)
		prefix, exact := api.RefusalPrefix(status, raw)
		switch {
		case !prefix:
			return raw, false, body
		case err == io.EOF:
			return raw, exact, body
		case err != nil:
			return raw, false, body
		case exact || json.Valid(raw):
			return endsWithin(status, raw, body, refusalGrace)
		}
	}
}

// endsWithin は、raw (拒否の本文の先頭の部分) の続きを読み、wait のうちに拒否の本文と同じところで本文が終わるかを見る。
// 終われば拒否。続きが拒否の本文から外れた・読み取りの誤り・wait を過ぎたら拒否と認めない。
func endsWithin(status int, raw []byte, body io.Reader, wait time.Duration) ([]byte, bool, io.Reader) {
	type read struct {
		raw     []byte
		refused bool
	}
	ch := make(chan read, 1)
	go func() {
		got := append([]byte(nil), raw...)
		buf := make([]byte, 512)
		for {
			n, err := body.Read(buf)
			got = append(got, buf[:n]...)
			prefix, exact := api.RefusalPrefix(status, got)
			switch {
			case !prefix || (err != nil && err != io.EOF):
				ch <- read{got, false}
				return
			case err == io.EOF:
				ch <- read{got, exact}
				return
			}
		}
	}()
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case r := <-ch:
		return r.raw, r.refused, body
	case <-t.C:
		// 読み取りは本文を閉じる (postOnce の defer) まで待つ。続きは読まない
		return raw, false, strings.NewReader("")
	}
}

// errorText は誤りの応答の文。本文の先頭の JSON の値が誤りの形で error があれば、その文と状態・code と、中身のある details
// を出す (サーバは詳細の無い誤りにも空のオブジェクトを返す)。読めなければ状態の行だけ。本文は先頭の値の分だけ読み、
// 大きさの上限を掛けない (base_conflict の 409 は記録の今の本文を details に返し、読み直す案内も文にある)。
func errorText(url string, r *http.Response, body io.Reader) error {
	var e struct {
		Error, Code string
		Details     any
	}
	if json.NewDecoder(body).Decode(&e) == nil && e.Error != "" {
		if hasDetails(e.Details) {
			d, _ := json.Marshal(e.Details)
			return fmt.Errorf("%s (%d %s) %s", e.Error, r.StatusCode, e.Code, d)
		}
		return fmt.Errorf("%s (%d %s)", e.Error, r.StatusCode, e.Code)
	}
	return fmt.Errorf("%s: %s", url, r.Status)
}

// readResponse は成功の応答の本文を終わりまで読む。途中で切れた・maxResponseBytes を超えたら、それまでに読んだ分と誤りを返す。
func readResponse(body io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(body, maxResponseBytes+1))
	if err != nil {
		return raw, fmt.Errorf("本文が途中で切れた: %v", err)
	}
	if len(raw) > maxResponseBytes {
		return raw, fmt.Errorf("本文が %d バイトを超える", maxResponseBytes)
	}
	return raw, nil
}

// jsonObject は本文全体を JSON のオブジェクト 1 つとして読み、欄の名前 → 値を返す。後ろに空白でない余りがある・
// 同じ名前の欄が 2 つある・オブジェクトでない本文は誤りにする (encoding/json は同じ名前の欄の後ろを黙って採り、
// 構造体へは名前の大文字小文字を問わず読むので、欄の名前はここで決まった綴りと照らす)。
func jsonObject(raw []byte) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, fmt.Errorf("JSON のオブジェクトでない")
	}
	fields := map[string]json.RawMessage{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		name, _ := tok.(string)
		if _, dup := fields[name]; dup {
			return nil, fmt.Errorf("欄 %q が 2 つある", name)
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		fields[name] = v
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("JSON の後ろに余りがある")
	}
	return fields, nil
}

// printWrite は書き込みの結果を出す (作った記録の ID を 1 行ずつ・版・止めずに知らせること)。
func printWrite(e env, res store.WriteResult, asJSON bool) error {
	if asJSON {
		return printJSON(e, res)
	}
	keys := make([]string, 0, len(res.Created))
	for k := range res.Created {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		fmt.Fprintln(e.stdout, res.Created[k])
	}
	what := "版"
	if res.DryRun {
		what = "dry-run (入れていない) の版"
	}
	records := strings.Join(res.Records, " ")
	switch {
	case len(res.Records) > 0 || len(res.Revisions) == 0:
	case len(res.Proposals) > 0:
		records = "道具は変わらなかった (候補を採っても最新の改訂と同じ。版も改訂も足していない)"
	default:
		records = "変わらなかった (送った値はこの版の値と同じ。版も改訂も足していない)"
	}
	// 道具を変えない候補の操作は、版を足さない
	if records != "" || len(res.Proposals) == 0 {
		fmt.Fprintf(e.stderr, "%s %d: %s\n", what, res.Version, records)
	}
	for _, p := range res.Proposals {
		existing := ""
		if p.Existing {
			existing = "。同じ中身の開いた候補が既にあるので、足していない"
		}
		fmt.Fprintf(e.stderr, "候補 %d (%s) は版 %d・元の改訂 %d・%s (世代 %s)%s\n", p.Number, p.Tool, p.Version, p.BaseRevision, p.State, res.Generation, existing)
	}
	// 道具と構成は、続けて読んだ改訂と世代を渡す操作に使う値を出す
	for _, id := range slices.Sorted(maps.Keys(res.Revisions)) {
		fmt.Fprintf(e.stderr, "%s は改訂 %d (世代 %s)\n", id, res.Revisions[id], res.Generation)
	}
	if res.Pinned > 0 {
		fmt.Fprintf(e.stderr, "構成に入れた道具の改訂 %d\n", res.Pinned)
	}
	for _, n := range res.Notices {
		fmt.Fprintf(e.stderr, "知らせ: %s\n", n)
	}
	return nil
}

// opCommand は操作の口のコマンド。build が位置の引数とフラグから要求を作る (位置の引数の先頭 2 つは project と記録の ID)。
func opCommand(op string, minArgs, maxArgs int, setup func(fs *flag.FlagSet) func(pos []string, in *store.OpInput) error) command {
	return func(e env, args []string) error {
		fs := flag.NewFlagSet("records "+op, flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "")
		base := fs.Int64("base", 0, "")
		generation := fs.String("base-generation", "", "")
		build := setup(fs)
		pos, err := parseArgs(fs, args, -1)
		if err != nil {
			return err
		}
		if len(pos) < minArgs || len(pos) > maxArgs {
			return errUsage
		}
		// 照合の欄は黙って捨てない: --base は 1 以上で --base-generation と組にし (サーバは世代の無い base を断る)、
		// --base-generation だけなら世代だけを照らす
		in := store.OpInput{}
		switch {
		case isSet(fs, "base") && *base < 1:
			return fmt.Errorf("%w: --base は 1 以上の版: %d", errUsage, *base)
		case isSet(fs, "base-generation") && *generation == "":
			return fmt.Errorf("%w: --base-generation が空", errUsage)
		case isSet(fs, "base") && *generation == "":
			return fmt.Errorf("%w: --base には --base-generation (読んだときの世代) も付ける", errUsage)
		}
		if isSet(fs, "base") {
			in.Base = base
		}
		in.BaseGeneration = *generation
		if err := build(pos, &in); err != nil {
			return err
		}
		u, err := apiBase(e)
		if err != nil {
			return err
		}
		res, err := postJSON(e, projectPath(u, pos[0], "records", pos[1], "ops", op), in)
		if err != nil {
			return err
		}
		return printWrite(e, res, *asJSON)
	}
}

// isSet はフラグが渡されたか (空の値を渡したときと区別する)。
func isSet(fs *flag.FlagSet, name string) bool {
	set := false
	fs.Visit(func(f *flag.Flag) { set = set || f.Name == name })
	return set
}

func atoiStep(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%w: 手順の番号は 1 からの整数: %q", errUsage, s)
	}
	return n, nil
}

var opCommands = map[string]command{
	"records row": opCommand("row", 3, 3, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
		state := fs.String("state", "", "")
		ref := fs.String("ref", "", "")
		return func(pos []string, in *store.OpInput) error {
			if *state == "" {
				return errUsage
			}
			in.Row, in.State = pos[2], *state
			if isSet(fs, "ref") {
				in.Ref = ref
			}
			return nil
		}
	}),
	"records step": stepCommand(),
	"records confirm": opCommand("confirm", 3, 4, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
		return func(pos []string, in *store.OpInput) error {
			in.PR = pos[2]
			if len(pos) == 4 {
				in.Note = pos[3]
			}
			return nil
		}
	}),
	"records decide": opCommand("decide", 4, 4, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
		reason := fs.String("reason", "", "")
		return func(pos []string, in *store.OpInput) error {
			in.Issue, in.Choice, in.Reason = pos[2], pos[3], *reason
			return nil
		}
	}),
	"records log-decision": opCommand("log-decision", 4, 4, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
		return func(pos []string, in *store.OpInput) error {
			in.Decision, in.Reason = pos[2], pos[3]
			return nil
		}
	}),
	"records withdraw": opCommand("withdraw", 2, 2, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
		undo := fs.Bool("undo", false, "")
		return func(pos []string, in *store.OpInput) error {
			in.Undo = *undo
			return nil
		}
	}),
	"records wontdo": opCommand("wontdo", 2, 3, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
		undo := fs.Bool("undo", false, "")
		return func(pos []string, in *store.OpInput) error {
			// 理由と --undo のどちらか 1 つ
			if *undo == (len(pos) == 3) {
				return errUsage
			}
			in.Undo = *undo
			if len(pos) == 3 {
				in.Reason = pos[2]
			}
			return nil
		}
	}),
	"records priority": opCommand("priority", 3, 3, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
		return func(pos []string, in *store.OpInput) error {
			in.Priority = &pos[2]
			return nil
		}
	}),
	"records issue-update": opCommand("issue-update", 2, 2, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
		title := fs.String("title", "", "")
		bodyFile := fs.String("body-file", "", "")
		return func(pos []string, in *store.OpInput) error {
			if isSet(fs, "title") {
				in.Title = title
			}
			body, err := readFrom(*bodyFile)
			if err != nil {
				return err
			}
			in.Body = body
			if in.Title == nil && in.Body == nil {
				return errUsage
			}
			return nil
		}
	}),
	"records ng-issue": opCommand("ng-issue", 4, 4, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
		title := fs.String("title", "", "")
		return func(pos []string, in *store.OpInput) error {
			n, err := atoiStep(pos[3])
			if err != nil {
				return err
			}
			if strings.TrimSpace(*title) == "" {
				return errUsage
			}
			in.Row, in.No, in.Title = pos[2], n, title
			return nil
		}
	}),
	"records skip": opCommand("skip", 4, 4, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
		return func(pos []string, in *store.OpInput) error {
			in.Row, in.Reason = pos[2], pos[3]
			return nil
		}
	}),
	"records due": opCommand("due", 4, 4, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
		return func(pos []string, in *store.OpInput) error {
			in.Row, in.Due = pos[2], pos[3]
			return nil
		}
	}),
}

// stepCommand は `records step <project> <ID> <検証の ID> <番号> --ok [<備考>] | --ng <備考> | --clear` と `... <検証の ID> --all-ok`。
func stepCommand() command {
	return func(e env, args []string) error {
		fs := flag.NewFlagSet("records step", flag.ContinueOnError)
		ok := fs.Bool("ok", false, "")
		ng := fs.Bool("ng", false, "")
		clear := fs.Bool("clear", false, "")
		allOK := fs.Bool("all-ok", false, "")
		fs.Bool("json", false, "")
		fs.Int64("base", 0, "")
		fs.String("base-generation", "", "")
		pos, err := parseArgs(fs, args, -1)
		if err != nil {
			return err
		}
		marks := 0
		for _, b := range []bool{*ok, *ng, *clear, *allOK} {
			if b {
				marks++
			}
		}
		if marks != 1 {
			return errUsage
		}
		if *allOK {
			if len(pos) != 3 {
				return errUsage
			}
			return opCommand("steps", 3, 3, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
				fs.Bool("all-ok", false, "")
				return func(pos []string, in *store.OpInput) error {
					in.Row = pos[2]
					return nil
				}
			})(e, args)
		}
		return opCommand("step", 4, 5, func(fs *flag.FlagSet) func([]string, *store.OpInput) error {
			fs.Bool("ok", false, "")
			fs.Bool("ng", false, "")
			fs.Bool("clear", false, "")
			return func(pos []string, in *store.OpInput) error {
				n, err := atoiStep(pos[3])
				if err != nil {
					return err
				}
				in.Row, in.No = pos[2], n
				if len(pos) == 5 {
					in.Note = pos[4]
				}
				switch {
				case *ok:
					in.Mark = "ok"
				case *ng:
					if in.Note == "" {
						return errUsage
					}
					in.Mark = "ng"
				default:
					if len(pos) == 5 {
						return errUsage
					}
					in.Mark = "open"
				}
				return nil
			}
		})(e, args)
	}
}

func readFrom(path string) (*string, error) {
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s, err := readText(path, b)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// cmdIssuesNew は `issues new <project> <slug> [--title <題名>] [--from <ファイル>]` (題名を省くと slug を題名にする)。
func cmdIssuesNew(e env, args []string) error {
	fs := flag.NewFlagSet("issues new", flag.ContinueOnError)
	title := fs.String("title", "", "")
	from := fs.String("from", "", "")
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, 2)
	if err != nil {
		return err
	}
	body, err := readFrom(*from)
	if err != nil {
		return err
	}
	in := store.IssueInput{Slug: pos[1], Title: *title}
	if in.Title == "" {
		in.Title = pos[1]
	}
	if body != nil {
		in.Body = *body
	}
	u, err := apiBase(e)
	if err != nil {
		return err
	}
	res, err := postJSON(e, projectPath(u, pos[0], "issues"), in)
	if err != nil {
		return err
	}
	return printWrite(e, res, *asJSON)
}

// cmdRecordNew は `<plans|audits|flows> new <project> <slug> [--title <題名>] [--from <ファイル>]`。
// 本文を省くと題名だけの形で作り、題名を省くと slug を題名にする。本文の ID は `{{id}}` と書く (サーバが振る)。
func cmdRecordNew(kind string) command {
	return func(e env, args []string) error {
		fs := flag.NewFlagSet(kind+" new", flag.ContinueOnError)
		from := fs.String("from", "", "")
		title := fs.String("title", "", "")
		asJSON := fs.Bool("json", false, "")
		pos, err := parseArgs(fs, args, 2)
		if err != nil {
			return err
		}
		in := store.RecordInput{Kind: kind, Slug: pos[1]}
		if *title != "" {
			in.Title = title
		}
		body, err := readFrom(*from)
		if err != nil {
			return err
		}
		if body != nil {
			in.Body = *body
		}
		u, err := apiBase(e)
		if err != nil {
			return err
		}
		res, err := postJSON(e, projectPath(u, pos[0], "records"), in)
		if err != nil {
			return err
		}
		return printWrite(e, res, *asJSON)
	}
}

// cmdNotesAdd は `notes add <project> (<本文> | --from <ファイル>)`。
func cmdNotesAdd(e env, args []string) error {
	fs := flag.NewFlagSet("notes add", flag.ContinueOnError)
	from := fs.String("from", "", "")
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, -1)
	if err != nil {
		return err
	}
	if (len(pos) == 2) == (*from != "") || len(pos) < 1 || len(pos) > 2 {
		return errUsage
	}
	text := ""
	if *from != "" {
		b, err := readFrom(*from)
		if err != nil {
			return err
		}
		text = *b
	} else {
		text = pos[1]
	}
	u, err := apiBase(e)
	if err != nil {
		return err
	}
	res, err := postJSON(e, projectPath(u, pos[0], "notes"), store.NoteInput{Body: text})
	if err != nil {
		return err
	}
	return printWrite(e, res, *asJSON)
}

// cmdNotesPromote は `notes promote <project> <N-ID>`: メモの題名で起票を作り、本文にメモへの参照を入れる (メモは残す)。道具の棚では、題名か
// 題名を取った行に秘密らしい文字列があれば、その字をサーバへ送らずに断る (認証と権限の断りが先)。
func cmdNotesPromote(e env, args []string) error {
	fs := flag.NewFlagSet("notes promote", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, 2)
	if err != nil {
		return err
	}
	u, err := apiBase(e)
	if err != nil {
		return err
	}
	var doc store.RecordDoc
	if err := getJSON(projectPath(u, pos[0], "records", pos[1]), &doc); err != nil {
		return err
	}
	if doc.Kind != "note" {
		return fmt.Errorf("%s はメモでない (%s)", pos[1], doc.Kind)
	}
	title := doc.Title
	if title == "" {
		title = pos[1]
	}
	endpoint, in := projectPath(u, pos[0], "issues"), store.IssueInput{Title: title, Body: "メモ " + pos[1] + " から起こした。\n"}
	// 鍵の形は行の頭で見る。送る題名は見出しの印を外して空白を整えた字なので、サーバには元の行が見えない。サーバの照らす字 (題名と、空白を
	// まとめた題名) と元の行をここで照らし、当たれば題名を送らずに断る
	if pos[0] == core.CatalogProject {
		_, line := core.NoteTitleLine(doc.Body)
		for _, text := range []string{line, title, strings.Join(strings.Fields(title), " ")} {
			if problem := core.SecretProblem("title", text); problem != "" {
				if err := issueAllowed(e, pos[0], endpoint); err != nil {
					return err
				}
				return directError(&store.Error{Status: http.StatusUnprocessableEntity, Code: "check_failed", Message: problem})
			}
		}
	}
	res, err := postJSON(e, endpoint, in)
	if err != nil {
		return err
	}
	return printWrite(e, res, *asJSON)
}

// issueAllowed は、token が起票の口 endpoint に書けるかをサーバに確かめ、書けなければ起票を送ったときと同じ断りを返す。送るのは題名が空の
// 起票だけで、サーバは認証と権限の後、ロックの前に 422 invalid で断る (クエリが途中で落ちても保存されない)。応答の字は何が入っているか
// 分からないので写さない: 断りは、手元の文と一字一句同じときだけ手元の文で出し、ほかは状態の番号だけを出す。
func issueAllowed(e env, project, endpoint string) error {
	token, err := required(e, "ISSUEHUB_TOKEN")
	if err != nil {
		return err
	}
	// 送れない字のある token は送る前に止まるが、その誤りはほかの送信の誤りと見分けられないので、先に見る
	if strings.ContainsFunc(token, func(r rune) bool { return r < ' ' && r != '\t' || r == 0x7f }) {
		return errors.New("ISSUEHUB_TOKEN に改行などの送れない字がある (起票は送っていない)")
	}
	const failed = "起票できるかをサーバに確かめられず、何も作らなかった"
	for attempt := range postAttempts {
		time.Sleep(postRetryWait * time.Duration(attempt))
		var req *http.Request
		if req, err = http.NewRequest("POST", endpoint+"?dryRun=1", strings.NewReader(`{"title":""}`)); err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		// 接続を使い回すと、Transport が応答の後ろの余りの字を標準エラーのログに写す
		req.Close = true
		r, sendErr := httpClient.Do(req)
		if sendErr != nil {
			// 誤りの文は、壊れた応答の字を含みうるので出さない
			err = errors.New(failed + " (接続できないか、応答が読めない)")
			continue
		}
		var got struct{ Error, Code string }
		if json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&got) != nil {
			got.Error, got.Code = "", ""
		}
		r.Body.Close()
		if r.StatusCode == http.StatusUnprocessableEntity && got.Code == "invalid" {
			return nil
		}
		for _, refusal := range []error{
			&store.Error{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "token が要る (Authorization: Bearer <token>)"},
			&store.Error{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "token が無いか、取り消されたか、期限が切れている"},
			store.Principal{}.Allows(project),
			store.Principal{Project: project}.Allows(project),
			&store.Error{Status: http.StatusTooManyRequests, Code: "rate_limited", Message: "token ごとの回数の上限 (1 分 600 回) を超えた"},
		} {
			var known *store.Error
			if errors.As(refusal, &known) && known.Status == r.StatusCode && known.Code == got.Code && known.Message == got.Error {
				return directError(known)
			}
		}
		err = fmt.Errorf("%s (応答の状態 %d)", failed, r.StatusCode)
		if r.StatusCode < 500 {
			return err
		}
	}
	return err
}

// cmdNotesRm は `notes rm <project> <N-ID>`: メモを消す (変更のまとまりの削除)。
func cmdNotesRm(e env, args []string) error {
	fs := flag.NewFlagSet("notes rm", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, 2)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(pos[1], "N-") {
		return fmt.Errorf("%s はメモの ID でない", pos[1])
	}
	u, err := apiBase(e)
	if err != nil {
		return err
	}
	res, err := postJSON(e, projectPath(u, pos[0], "changesets"), store.ChangesetInput{
		Message: "notes rm " + pos[1],
		Changes: []store.Change{{Op: "delete", ID: pos[1]}},
	})
	if err != nil {
		return err
	}
	return printWrite(e, res, *asJSON)
}

func init() {
	for k, v := range opCommands {
		commands[k] = v
	}
	commands["issues new"] = cmdIssuesNew
	commands["plans new"] = cmdRecordNew("plan")
	commands["audits new"] = cmdRecordNew("audit")
	commands["flows new"] = cmdRecordNew("flow")
	commands["reviews new"] = cmdReviewsNew
	commands["notes add"] = cmdNotesAdd
	commands["notes promote"] = cmdNotesPromote
	commands["notes rm"] = cmdNotesRm
}

// cmdReviewsNew は `reviews new <project> (--target <ID>@<改訂> | --target-sha <40 桁> --base-sha <40 桁> [--pr <番号>] [--plan <ID>]) [--kind review|code-review] [--slug <slug>] [--from <ファイル>]`。
func cmdReviewsNew(e env, args []string) error {
	fs := flag.NewFlagSet("reviews new", flag.ContinueOnError)
	in := store.RecordInput{Kind: "review"}
	fs.StringVar(&in.Target, "target", "", "")
	fs.StringVar(&in.TargetSHA, "target-sha", "", "")
	fs.StringVar(&in.BaseSHA, "base-sha", "", "")
	fs.IntVar(&in.PR, "pr", 0, "")
	fs.StringVar(&in.Plan, "plan", "", "")
	fs.StringVar(&in.ReviewKind, "kind", "", "")
	fs.StringVar(&in.Slug, "slug", "", "")
	from := fs.String("from", "", "")
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	body, err := readFrom(*from)
	if err != nil {
		return err
	}
	if body != nil {
		in.Body = *body
	}
	u, err := apiBase(e)
	if err != nil {
		return err
	}
	res, err := postJSON(e, projectPath(u, pos[0], "records"), in)
	if err != nil {
		return err
	}
	return printWrite(e, res, *asJSON)
}
