package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"issuehub/core"
	"issuehub/internal/store"
)

// 手元のファイルとのやりとり: records checkout・status・push と reviews kit。
// 取り出した本文の SHA-256 を控え、変更はその値と比べて決める (今のサーバの本文とは比べない)。

const (
	stateFile = ".issuehub/state.json"
	kitFile   = "kit.json"
)

// fileRecord は取り出した記録 1 件の控え。Version はその本文を取り出したプロジェクトの版 (push の base になる)。
type fileRecord struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Slug        string `json:"slug"`
	Revision    int    `json:"revision"`
	Version     int64  `json:"version"`
	Path        string `json:"path"`
	SHA256      string `json:"sha256,omitempty"`
	Role        string `json:"role,omitempty"`
	Unavailable bool   `json:"unavailable,omitempty"`
}

// fileState は state.json (checkout) と kit.json (reviews kit) の形。Draft があれば一式。
// Version は控えの記録のうち最も新しく取り出した版 (表示用。push の base は記録ごとの Version から決める)。
type fileState struct {
	Project    string       `json:"project"`
	Generation string       `json:"generation"`
	Version    int64        `json:"version"`
	Draft      string       `json:"draft,omitempty"`
	TakenAt    time.Time    `json:"takenAt"`
	Records    []fileRecord `json:"records"`
	// loadedSum は読んだ控えのファイルの SHA-256 (読んでいなければ空文字)。控えを書き直す直前の確かめに使う
	loadedSum string
}

func sha256Of(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// 置き場の記録のファイルの比べ方は 2 つだけ:
//   - 中身 (contentOf・contentSum): 先頭の BOM を 1 つ取り除いたもの。控えの SHA-256 とサーバの本文はこの形 (BOM なし) で、
//     ファイルが控えやサーバの本文と同じか (status・push の送る判定・checkout の事前の確かめ) はどこでも中身で比べる。
//     push が送る本文も中身 (readText)。サーバの書く口は BOM で始まる本文を断るが、取り込んだ記録 (git の記録のバイト列の
//     まま) は BOM で始まりうるので、サーバから受けた本文も中身にしてから書き・比べ・控えのハッシュを取る (serverContent)
//   - 生のバイト列 (sha256Of(raw)): 書く直前に、読んだときから利用者が書き換えていないか (writeFileIn の want) だけに使う
func contentOf(raw []byte) []byte { return bytes.TrimPrefix(raw, []byte(bom)) }

func contentSum(raw []byte) string { return sha256Of(contentOf(raw)) }

// serverContent はサーバから受けた本文を置き場の中身の形にする (checkout・push の取り出し直し・一式)。
func serverContent(body string) string { return strings.TrimPrefix(body, bom) }

// openWorkdir は置き場のディレクトリを開く (create なら無ければ作る)。置き場の中の読み書きはすべてこの root からの相対で行い、
// 置き場の外を指す symlink (ディレクトリもファイルも) を辿らない。
func openWorkdir(dir string, create bool) (*os.Root, error) {
	if create {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	return os.OpenRoot(dir)
}

// lockFile は置き場のロック。置き場の種別の確かめから本文と控えの保存までを、プロセスをまたいで 1 つずつ通す
// (O_EXCL で作る。flock と違い Windows でも同じに動く)。
const lockFile = ".issuehub.lock"

// lockWorkdir は置き場のロックを取り、外す関数を返す。ロックがあれば止まる (落ちたプロセスのロックは人が消す)。
func lockWorkdir(root *os.Root) (func(), error) {
	f, err := root.OpenFile(lockFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return nil, fmt.Errorf("置き場 %s は別の issuehub が使っている (%s がある。何も書いていない)。動いている issuehub が無ければ %s を消してから流し直す",
			root.Name(), lockFile, filepath.Join(root.Name(), lockFile))
	}
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(f, "pid %d %s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339))
	f.Close()
	return func() { root.Remove(lockFile) }, nil
}

// afterWorkdirCheck は試験の継ぎ目: 置き場の種別を確かめた直後 (書き始める前) に呼ぶ。
var afterWorkdirCheck func(cmd string)

// localPath は置き場の中の相対パス (OS の区切り・filepath.Clean で整えたもの) を返す。置き場の外を指すパスは誤り (書かずに止まる)。
// 確かめと書き込みは、整えた後のこのパスだけを使う (`a/../x` の形で、確かめた経路と書く経路をずらさない)。
func localPath(rel string) (string, error) {
	p := filepath.FromSlash(rel)
	if !filepath.IsLocal(p) {
		return "", fmt.Errorf("置き場の外を指すパスは書かない: %q", rel)
	}
	return filepath.Clean(p), nil
}

// kitRecordPath は一式の記録のパスが記録の置き場の形 (recordFilePath。番号付きの ID と slug のファイル名か台帳) かを確かめる。
// 一式はサーバから来るので、控え・鍵 (kit.json・.issuehub/) やほかの名前を指すパスを書かない。
func kitRecordPath(id, slug, path string) error {
	want := recordFilePath(id, slug)
	name := core.ParseFileName(strings.TrimPrefix(want, core.PrefixDirs[strings.SplitN(id, "-", 2)[0]]+"/"))
	ledger := id == "V" && want == path
	if !ledger && (path != want || name == nil || name.Provisional || name.ID != id || name.Slug != slug) {
		return fmt.Errorf("一式の %s のパス %q は記録の置き場の形でない (何も書いていない)", id, path)
	}
	return nil
}

// readFileIn は置き場の rel を読む。読む前に checkPath で経路を確かめ、通常のファイルと確かめてから開く (FIFO・デバイス・
// ディレクトリを開かない。開く間に差し替えられた FIFO でも待たないよう、unix では O_NONBLOCK で開いて、開いた物が確かめた
// 通常のファイルと同じかを見る)。無ければ os.ErrNotExist。
func readFileIn(root *os.Root, rel string) ([]byte, error) {
	fi, err := checkPath(root, rel)
	if err != nil {
		return nil, err
	}
	if fi == nil {
		return nil, &fs.PathError{Op: "open", Path: rel, Err: fs.ErrNotExist}
	}
	f, err := root.OpenFile(filepath.Clean(filepath.FromSlash(rel)), os.O_RDONLY|openNonblock, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(fi, opened) {
		return nil, fmt.Errorf("%s が確かめている間に差し替えられた。流し直す", rel)
	}
	return io.ReadAll(f)
}

// fileSum は置き場の rel の今の本文の SHA-256 (無ければ空文字)。経路と種類は readFileIn が確かめる。
func fileSum(root *os.Root, rel string) (string, error) {
	raw, err := readFileIn(root, rel)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return sha256Of(raw), nil
}

// 置き場の書き込みの一時ファイルの名前は tempPrefix + crypto/rand.Text() (base32 の 26 文字) + tempSuffix。
// 一時ファイルは書く先と同じディレクトリに置く (別のマウントでも rename できる)。
const (
	tempPrefix = ".issuehub-tmp-"
	tempSuffix = ".tmp"
)

var tempNameRe = regexp.MustCompile(`^` + regexp.QuoteMeta(tempPrefix) + `[A-Z2-7]{26}` + regexp.QuoteMeta(tempSuffix) + `$`)

func tempName() string { return tempPrefix + rand.Text() + tempSuffix }

// isTempName は issuehub が作る一時ファイルの名前の完全な形か (同じ接頭辞で始まる利用者のファイルと分ける)。
func isTempName(name string) bool { return tempNameRe.MatchString(name) }

// beforeWorkdirRename は試験の継ぎ目: 一時ファイルを書き終えて、置き換える前に呼ぶ (誤りを返すと書き込みが失敗する)。
var beforeWorkdirRename func(rel string) error

// beforeWorkdirPlace は試験の継ぎ目: 無かったはずのファイルを、最後の確かめの後・置く直前に呼ぶ。
var beforeWorkdirPlace func(rel string)

// checkPath は置き場の rel を書くか読む前に、置き場から rel までの各要素を symlink を辿らずに 1 つずつ確かめる。途中の
// 要素は通常のディレクトリか無い (無ければその先も無い)、末端は通常のファイルか無い。無ければ nil、通常のファイルなら
// その情報を返す。os.Root は置き場の外へ出る symlink を拒むが、置き場の中を指す symlink は途中でも末端でも辿るので、
// ここで中を指すものも拒む (書く先・読む先が控えのパスと別のファイルになり、rename は末端の symlink を置き換えてしまう)。
// 置き場の書き込みと読み取りはすべてここを通る。誤りの文は読む口でも使うので、何をしなかったか (書いていない・
// 送っていない) は呼ぶ側が足す。
func checkPath(root *os.Root, rel string) (os.FileInfo, error) {
	p, err := localPath(rel)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(filepath.Clean(p), string(filepath.Separator))
	for i := range parts {
		sub := filepath.Join(parts[:i+1]...)
		fi, err := root.Lstat(sub)
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if i < len(parts)-1 {
			if !fi.IsDir() {
				return nil, fmt.Errorf("%s の途中の %s は symlink か通常のディレクトリでない。通常のディレクトリに置き換えてから流し直す", rel, filepath.ToSlash(sub))
			}
			continue
		}
		if !fi.Mode().IsRegular() {
			return nil, fmt.Errorf("%s は symlink か通常のファイルでない。通常のファイルに置き換えてから流し直す", rel)
		}
		return fi, nil
	}
	return nil, nil
}

// errChanged は、置き換える直前の書く先が、書く前に確かめたときと違った (そのファイルは書いていない)。
var errChanged = errors.New("書く前に確かめた後に変わった")

// writeFileIn は置き場の rel を body にする。同じディレクトリの一時ファイルに書き終えてから rename で置き換えるので、途中で
// 失敗しても元のファイルは元のまま残る (置き場の書き込みはすべてここを通る)。元のファイルがあればそのモードを継ぐ
// (所有者とハードリンクは継がない)。書く先は checkPath で確かめる。
// want は書く前に確かめたときの本文の SHA-256 (無かったなら空文字)。一時ファイルを書いて同期した後、rename の直前に、
// 書く先の経路・種類・有無・本文をもう一度確かめ、違えば書かずに errChanged を返す (先のファイルを書いている間や、
// 一時ファイルを用意している間の利用者の保存を上書きしない。確かめてから rename までの間はまだ残る)。
// 失敗したときは、自分が作った一時ファイルだけを消す (Windows で rename が失敗したときも同じ)。rename の前にプロセスが
// 落ちると一時ファイルは残る (issuehub は消さない)。
func writeFileIn(root *os.Root, rel string, body []byte, want string) error {
	p, err := localPath(rel)
	if err != nil {
		return err
	}
	// 途中の symlink を辿って別の所にディレクトリを作らないよう、作る前にも確かめる。確かめ・作る・書く・置き換えるは整えた p だけで行う
	if _, err := checkPath(root, p); err != nil {
		return err
	}
	if err := root.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	fi, err := checkPath(root, p)
	if err != nil {
		return err
	}
	mode, keepMode := os.FileMode(0o644), fi != nil
	if keepMode {
		mode = fi.Mode().Perm()
	}
	tmp := filepath.Join(filepath.Dir(p), tempName())
	w, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	err = func() error {
		if keepMode {
			// OpenFile のモードは umask で削られるので、元のモードを付け直す。
			if err := w.Chmod(mode); err != nil {
				w.Close()
				return err
			}
		}
		if _, err := w.Write(body); err != nil {
			w.Close()
			return err
		}
		if err := w.Sync(); err != nil {
			w.Close()
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
		if beforeWorkdirRename != nil {
			if err := beforeWorkdirRename(rel); err != nil {
				return err
			}
		}
		now, err := fileSum(root, p)
		if err != nil {
			return fmt.Errorf("%s: %w (%v)", rel, errChanged, err)
		}
		if now != want {
			return fmt.Errorf("%s: %w", rel, errChanged)
		}
		if want == "" {
			return placeNew(root, tmp, p, rel)
		}
		return root.Rename(tmp, p)
	}()
	if err != nil {
		root.Remove(tmp)
	}
	return err
}

// placeNew は無かったはずの p に一時ファイルを置く。rename は確かめた後に利用者が同じ名前で保存したファイルを黙って置き換えるので、
// 既にあれば失敗するハードリンクで付けてから一時ファイルの名前を消す (既にあれば errChanged)。ハードリンクを作れないファイルシステム
// (linkUnsupported の誤り) では rename に戻す。そのときは、最後の確かめから rename までに同じ名前で保存されたファイルを置き換えうる。
// ほかの誤り (EMLINK・EIO など) はそのまま返す (一時ファイルは呼び出し元が消す)。
func placeNew(root *os.Root, tmp, p, rel string) error {
	if beforeWorkdirPlace != nil {
		beforeWorkdirPlace(rel)
	}
	err := rootLink(root, tmp, p)
	switch {
	case err == nil:
		root.Remove(tmp)
		return nil
	case errors.Is(err, os.ErrExist):
		return fmt.Errorf("%s: %w", rel, errChanged)
	case linkUnsupported(err):
		return root.Rename(tmp, p)
	}
	return err
}

// rootLink は試験の継ぎ目 (ハードリンクの誤りを作る)。
var rootLink = func(root *os.Root, oldname, newname string) error { return root.Link(oldname, newname) }

// linkUnsupported は、置き場のファイルシステムがハードリンクを作れないときの誤りか (FAT・一部のネットワークのファイルシステムは
// EPERM・ENOTSUP・EOPNOTSUPP、Windows は ERROR_NOT_SUPPORTED など。ENOTSUP などは errors.ErrUnsupported に当たる)。
func linkUnsupported(err error) bool {
	if errors.Is(err, errors.ErrUnsupported) || errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EXDEV) {
		return true
	}
	// Windows の FAT・exFAT の CreateHardLink は ERROR_INVALID_FUNCTION (1) か ERROR_NOT_SUPPORTED (50) を返す
	var en syscall.Errno
	return runtime.GOOS == "windows" && errors.As(err, &en) && (en == 1 || en == 50)
}

// saveState は控えを書く。控えも置き換える直前に、読んだときのままか (読んだ控えが無ければ無いままか) を確かめる。
func saveState(root *os.Root, rel string, st fileState) error {
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return writeFileIn(root, rel, append(raw, '\n'), st.loadedSum)
}

// exists は置き場の中の rel があるか (symlink は辿らずに、名前があるかだけを見る)。
func exists(root *os.Root, rel string) (bool, error) {
	_, err := root.Lstat(filepath.FromSlash(rel))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// emptyWorkdir は置き場にファイルが無いか (空のディレクトリ・自分が取ったロックのファイル・issuehub が作る名前の完全な形の
// 一時ファイルは数えない。途中で止まった一式の書き込みが残したもので、書き直しを止めない)。
func emptyWorkdir(root *os.Root) (bool, error) {
	errFound := errors.New("found")
	err := fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || path == lockFile || isTempName(d.Name()) {
			return nil
		}
		return errFound
	})
	if errors.Is(err, errFound) {
		return false, nil
	}
	return err == nil, err
}

// errNoState は置き場に控えが無いこと (読めない控えと分ける)。
var errNoState = errors.New("取り出した記録が無い")

// loadState は置き場の控えを読む (kit.json なら一式、state.json なら取り出した記録)。控えが無ければ errNoState。
// 両方がある置き場は読まない (一式の本文を checkout の控えの変更として送らない)。控えの書き先が symlink か通常のファイルで
// なければ誤り (本文を書いた後に控えを書けずに止まらないよう、読む時点で止める)。
func loadState(root *os.Root) (fileState, bool, error) {
	var st fileState
	kitInfo, err := checkPath(root, kitFile)
	if err != nil {
		return st, false, err
	}
	stateInfo, err := checkPath(root, stateFile)
	if err != nil {
		return st, false, err
	}
	kitThere, stateThere := kitInfo != nil, stateInfo != nil
	if kitThere && stateThere {
		return st, false, fmt.Errorf("%s に %s と %s の両方がある (一式と取り出した記録の置き場を混ぜない。どちらかの置き場を作り直す)", root.Name(), kitFile, stateFile)
	}
	for _, c := range []struct {
		rel string
		kit bool
	}{{kitFile, true}, {stateFile, false}} {
		raw, err := readFileIn(root, c.rel)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return st, false, err
		}
		if err := json.Unmarshal(raw, &st); err != nil {
			return st, false, fmt.Errorf("%s が読めない: %v", c.rel, err)
		}
		if c.kit && st.Draft == "" {
			return st, false, fmt.Errorf("%s に下書きの Review の ID が無い", c.rel)
		}
		// 同じ記録 (ID かファイル) が 2 つある控えは壊れている (どちらの版と本文の組で送るかを決められない)
		for i, r := range st.Records {
			clean := func(p string) string { return filepath.Clean(filepath.FromSlash(p)) }
			if j := slices.IndexFunc(st.Records[:i], func(o fileRecord) bool { return o.ID == r.ID || clean(o.Path) == clean(r.Path) }); j >= 0 {
				return st, false, fmt.Errorf("%s が壊れている: %s (%s) と %s (%s) が同じ記録を指す。別の置き場に records checkout し、要る差分を移す", c.rel, st.Records[j].ID, st.Records[j].Path, r.ID, r.Path)
			}
		}
		st.loadedSum = sha256Of(raw)
		return st, c.kit, nil
	}
	return st, false, fmt.Errorf("%s に%w (%s も %s も無い)", root.Name(), errNoState, stateFile, kitFile)
}

// changedFiles は控えと違う記録 (消したファイルは消えたとして返す)。
func changedFiles(root *os.Root, st fileState) (changed []fileRecord, missing []fileRecord, err error) {
	for _, r := range st.Records {
		if r.Unavailable {
			continue
		}
		raw, err := readFileIn(root, r.Path)
		if errors.Is(err, os.ErrNotExist) {
			missing = append(missing, r)
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		if contentSum(raw) != r.SHA256 {
			changed = append(changed, r)
		}
	}
	return changed, missing, nil
}

func dirArg(pos []string) (string, error) {
	switch len(pos) {
	case 0:
		return ".", nil
	case 1:
		return pos[0], nil
	}
	return "", errUsage
}

func cmdRecordsCheckout(e env, args []string) error {
	fs := flag.NewFlagSet("records checkout", flag.ContinueOnError)
	dir := fs.String("dir", ".", "")
	pos, err := parseArgs(fs, args, -1)
	if err != nil {
		return err
	}
	if len(pos) < 2 {
		return errUsage
	}
	project, ids := pos[0], pos[1:]
	// 同じ ID を 2 回渡すと、同じファイルを 2 回書き、控えに同じ記録が 2 つ入る
	for i, id := range ids {
		if slices.Contains(ids[:i], id) {
			return fmt.Errorf("使い方が違う: 同じ ID を 2 回渡した: %s (何も読み書きしていない)", id)
		}
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	// 1 つの版にそろうまで読み直す (読んでいる間に版が進んだら、全部を同じ版で読み直す)
	var docs []store.RecordDoc
	for try := 0; ; try++ {
		docs = docs[:0]
		for _, id := range ids {
			var doc store.RecordDoc
			if err := getJSON(projectPath(base, project, "records", id), &doc); err != nil {
				return err
			}
			doc.Body = serverContent(doc.Body)
			docs = append(docs, doc)
		}
		if !slices.ContainsFunc(docs, func(d store.RecordDoc) bool {
			return d.Version != docs[0].Version || d.Generation != docs[0].Generation
		}) {
			break
		}
		if try == 4 {
			return fmt.Errorf("読んでいる間に版が進み続けた (もう一度流す)")
		}
	}
	root, err := openWorkdir(*dir, true)
	if err != nil {
		return err
	}
	defer root.Close()
	unlock, err := lockWorkdir(root)
	if err != nil {
		return err
	}
	defer unlock()
	if kitThere, err := exists(root, kitFile); err != nil || kitThere {
		if err != nil {
			return err
		}
		return fmt.Errorf("%s は一式の置き場 (%s がある)。取り出す記録は別の置き場に書く", *dir, kitFile)
	}
	if afterWorkdirCheck != nil {
		afterWorkdirCheck("checkout")
	}
	st := fileState{Project: project, Generation: docs[0].Generation, Version: docs[0].Version, TakenAt: time.Now().UTC(), Records: []fileRecord{}}
	old, kit, oldErr := loadState(root)
	if oldErr != nil && !errors.Is(oldErr, errNoState) {
		return fmt.Errorf("%v (何も書いていない)", oldErr)
	}
	taken := map[string]string{}
	if oldErr == nil && !kit {
		// 別のプロジェクト・別の世代 (作り直した後) の控えがある置き場には取り出さない (前の控えの記録を黙って外さない)
		if old.Project != project || old.Generation != st.Generation {
			return fmt.Errorf("%s には別のプロジェクトか別の世代の控えがある (%s の世代 %s。何も書いていない)。別の置き場に records checkout し、要る差分を移す", *dir, old.Project, old.Generation)
		}
		for _, r := range old.Records {
			taken[r.Path] = r.SHA256
		}
	}
	// 書く前に、上書きするファイルと、この checkout で控えから外れるファイル (同じ ID でパスが変わる記録の前のファイル) を
	// 照らす (書き先の種類は writeFileIn も確かめるが、ほかの記録を書き終えた後になる。控えの書き先は loadState が確かめた)。
	// 上書きするファイルは控えの本文のままか取り出す本文と同じ、外れるファイルは控えの本文のままでなければ、何も書かずに
	// 止まる。外れるファイルは消さずに残して知らせる (issuehub は置き場のファイルを消さない)
	edited, untracked, left := []string{}, []string{}, []string{}
	// seen は確かめたときの本文の SHA-256 (無ければ空文字)。書く直前にこのままかを writeFileIn がもう一度確かめる
	seen := map[string]string{}
	// check は path のファイルが控えの本文のまま (か、body が空でなく body と同じ) か。違えば、控えにあるファイル (未送信の
	// 編集。push で送れる) と控えに無いファイル (push では送れない) に分けて控える。ファイルが無ければ空文字を返す
	check := func(id, path, body string) (string, error) {
		raw, err := readFileIn(root, path)
		if errors.Is(err, os.ErrNotExist) {
			seen[path] = ""
			return "", nil
		}
		if err != nil {
			return "", err
		}
		seen[path] = sha256Of(raw)
		if (body == "" || string(contentOf(raw)) != body) && contentSum(raw) != taken[path] {
			if _, ok := taken[path]; ok {
				edited = append(edited, id+" ("+path+")")
			} else {
				untracked = append(untracked, id+" ("+path+")")
			}
		}
		return path, nil
	}
	paths := map[string]string{}
	for _, d := range docs {
		paths[d.ID] = recordFilePath(d.ID, d.Slug)
		if _, err := check(d.ID, paths[d.ID], d.Body); err != nil {
			return fmt.Errorf("%v (何も書いていない)", err)
		}
	}
	for _, r := range old.Records {
		if p, ok := paths[r.ID]; ok && p != r.Path && !kit && oldErr == nil {
			there, err := check(r.ID, r.Path, "")
			if err != nil {
				return fmt.Errorf("%v (何も書いていない)", err)
			}
			if there != "" {
				left = append(left, there)
			}
		}
	}
	stops := []string{}
	if len(edited) > 0 {
		stops = append(stops, fmt.Sprintf("控えと違うファイル (未送信の編集) がある: %s。%s", strings.Join(edited, "・"), editedHint))
	}
	if len(untracked) > 0 {
		stops = append(stops, fmt.Sprintf("控えに無いファイルがある (records push では送れない): %s。%s", strings.Join(untracked, "・"), untrackedHint))
	}
	if len(stops) > 0 {
		return fmt.Errorf("何も書いていない。%s", strings.Join(stops, "。"))
	}
	if oldErr == nil && !kit {
		// 前に取り出した記録の控えを、取り出した版のまま残す (同じ記録は今の版で置き換える)
		for _, r := range old.Records {
			if !slices.Contains(ids, r.ID) {
				st.Records = append(st.Records, r)
			}
		}
		st.Version = max(st.Version, old.Version)
		st.loadedSum = old.loadedSum
	}
	// 書く直前に確かめたときと違っていたファイル (書いている間の利用者の保存) は書かずに残し、その記録の控えは前のまま
	// (前の控えが無ければ控えに入れない)。残したファイルは status に出て、控えにあれば push で送れる
	written, keptEdited, keptUntracked := 0, []string{}, []string{}
	for _, d := range docs {
		path := paths[d.ID]
		err := writeFileIn(root, path, []byte(d.Body), seen[path])
		if errors.Is(err, errChanged) {
			i := -1
			if oldErr == nil && !kit {
				i = slices.IndexFunc(old.Records, func(r fileRecord) bool { return r.ID == d.ID })
			}
			if i >= 0 {
				st.Records = append(st.Records, old.Records[i])
			}
			// 控えにそのファイルがあれば status と push で扱える。無ければ (初めて取り出す記録・名前の変わった記録) 扱えない
			if i >= 0 && old.Records[i].Path == path {
				keptEdited = append(keptEdited, d.ID+" ("+path+")")
			} else {
				keptUntracked = append(keptUntracked, d.ID+" ("+path+")")
			}
			continue
		}
		if err != nil {
			return checkoutStopped(err, d.ID+" ("+path+") を書けなかった", written, oldErr == nil)
		}
		written++
		st.Records = append(st.Records, fileRecord{ID: d.ID, Kind: d.Kind, Slug: d.Slug, Revision: d.Revision, Version: d.Version, Path: path, SHA256: sha256Of([]byte(d.Body))})
		fmt.Fprintln(e.stdout, path)
	}
	if err := saveState(root, stateFile, st); err != nil {
		return checkoutStopped(err, "控えを書けなかった", written, oldErr == nil)
	}
	for _, p := range left {
		fmt.Fprintf(e.stderr, "古い名前のファイルが残っている (%s)。要らなければ消す\n", p)
	}
	if len(keptEdited)+len(keptUntracked) > 0 {
		msg := []string{fmt.Sprintf("%d 件を書いた。次のファイルは確かめた後・書く前に変わったので書いていない (手元の編集を残した)", written)}
		if len(keptEdited) > 0 {
			msg = append(msg, fmt.Sprintf("控えにあるファイル (控えは前のまま。records status に出る): %s。%s", strings.Join(keptEdited, "・"), editedHint))
		}
		if len(keptUntracked) > 0 {
			msg = append(msg, fmt.Sprintf("控えに無いファイル (records push では送れない): %s。%s", strings.Join(keptUntracked, "・"), untrackedHint))
		}
		return errors.New(strings.Join(msg, "。"))
	}
	return nil
}

// checkoutStopped は checkout が本文か控えの書き込みの途中で止まったときの誤り。書いた本文は取り出す本文と同じなので、
// 同じ checkout を流し直せば (事前の確かめで止まらずに) 本文と控えが揃う。hadState は前の控えがあったか (無ければ控えは
// まだ無く、置き場は status と push で扱えない)。
func checkoutStopped(err error, what string, written int, hadState bool) error {
	state := "控えは前のまま (書いた記録は records status に変更と出る)"
	if !hadState {
		state = "控えはまだ無い (この置き場は records status と push で扱えない)"
	}
	return fmt.Errorf("%s: %v。%d 件の本文は書いたが、%s。原因を直してから同じ records checkout を流し直す", what, err, written, state)
}

// checkout の案内の部品 (事前の確かめと、書く直前に変わって残したファイルで同じ文を使う)。
const (
	editedHint    = "送るなら records push、手元を残したまま取り出すなら別の置き場に records checkout して差分を移す、編集を捨てるならそのファイルを消してから流し直す"
	untrackedHint = "手元を残したまま取り出すなら別の置き場に records checkout して差分を移す、要らなければそのファイルを消してから流し直す"
)

// recordFilePath は記録の置き場の形のパス (`plans/P-0001-<slug>.md`・台帳は `verification-ledger.md`)。
func recordFilePath(id, slug string) string {
	if id == "V" {
		return "verification-ledger.md"
	}
	if prefix, _, ok := strings.Cut(id, "-"); ok {
		if dir, ok := core.PrefixDirs[prefix]; ok {
			return dir + "/" + id + "-" + slug + ".md"
		}
	}
	return "notes/" + id + ".md"
}

func cmdRecordsStatus(e env, args []string) error {
	fs := flag.NewFlagSet("records status", flag.ContinueOnError)
	pos, err := parseArgs(fs, args, -1)
	if err != nil {
		return err
	}
	dir, err := dirArg(pos)
	if err != nil {
		return err
	}
	root, err := openWorkdir(dir, false)
	if err != nil {
		return err
	}
	defer root.Close()
	st, kit, err := loadState(root)
	if err != nil {
		return err
	}
	changed, missing, err := changedFiles(root, st)
	if err != nil {
		return err
	}
	what := "取り出した"
	if kit {
		what = "一式 (下書き " + st.Draft + ")"
	}
	fmt.Fprintf(e.stdout, "%s %s の版 %d\n", what, st.Project, st.Version)
	for _, r := range changed {
		fmt.Fprintf(e.stdout, "M  %s  %s\n", r.ID, r.Path)
	}
	for _, r := range missing {
		fmt.Fprintf(e.stdout, "D  %s  %s\n", r.ID, r.Path)
	}
	return nil
}

func cmdRecordsPush(e env, args []string) error {
	fs := flag.NewFlagSet("records push", flag.ContinueOnError)
	message := fs.String("m", "", "")
	draft := fs.String("draft", "", "")
	dryRun := fs.Bool("dry-run", false, "")
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, -1)
	if err != nil {
		return err
	}
	dir, err := dirArg(pos)
	if err != nil {
		return err
	}
	if *message == "" {
		return fmt.Errorf("%w: -m <メッセージ> が要る", errUsage)
	}
	root, err := openWorkdir(dir, false)
	if err != nil {
		return err
	}
	defer root.Close()
	// 控えを読んでから、送った記録を取り出し直して控えを保存するまで、ほかのコマンドに置き場を書かせない
	unlock, err := lockWorkdir(root)
	if err != nil {
		return err
	}
	defer unlock()
	st, kit, err := loadState(root)
	if err != nil {
		return fmt.Errorf("%v (何も送っていない)", err)
	}
	// 送った記録は取り出し直して書くので、書き先 (全部の記録のファイルの経路と種類) を changedFiles が送る前に確かめる
	// (送った後の取り出し直しで止まらない。FIFO などを開いて読み取りで待たない)
	changed, missing, err := changedFiles(root, st)
	if err != nil {
		return fmt.Errorf("%v (何も送っていない)", err)
	}
	if len(missing) > 0 {
		ids := []string{}
		for _, r := range missing {
			ids = append(ids, r.ID+" ("+r.Path+")")
		}
		return fmt.Errorf("取り出したファイルが無い (何も送っていない。消すのは records push ではできない): %s", strings.Join(ids, "・"))
	}
	if kit {
		// kit.json は一式のディレクトリ (レビュアーが書ける所) にあるので、送る下書きの ID は依頼した側が引数で渡し、
		// kit.json の下書きと控えの形がその一式のままかを確かめる (別の Review と、その対象の Plan の計画行を書かせない)
		if err := checkKitState(st, *draft); err != nil {
			return err
		}
	} else if *draft != "" {
		return fmt.Errorf("%w: --draft は一式 (reviews kit) の置き場だけで使う", errUsage)
	}
	if kit {
		// 一式から送るのは下書きの Review だけ。ほかのファイルを変えていたら、古い改訂で対象を上書きしないよう何も送らない
		others := []string{}
		for _, r := range changed {
			if r.ID != st.Draft {
				others = append(others, r.ID+" ("+r.Path+")")
			}
		}
		if len(others) > 0 {
			return fmt.Errorf("一式の下書きでないファイルが変わっている (何も送っていない。一式は下書きの Review だけを送る): %s", strings.Join(others, "・"))
		}
	}
	if len(changed) == 0 {
		fmt.Fprintln(e.stderr, "変わったファイルが無い (何も送っていない)")
		return nil
	}
	// base は送る記録を取り出した版のうち最も古いもの (どの本文にも、取り出した後の変更を競合として見せる)
	baseVersion := changed[0].Version
	for _, r := range changed {
		baseVersion = min(baseVersion, r.Version)
	}
	in := store.ChangesetInput{Base: &baseVersion, BaseGeneration: st.Generation, Message: *message, Changes: []store.Change{}}
	// bodies は送る本文 (中身)、rawSums は送る前に読んだファイルの生のバイト列の SHA-256 (取り出し直しの直前に、利用者が
	// 書き換えていないかを照らす。BOM 付きのファイルも、読んだときのままならサーバの本文 (BOM なし) で書き直す)
	bodies, rawSums := map[string]string{}, map[string]string{}
	for _, r := range changed {
		raw, err := readFileIn(root, r.Path)
		if err != nil {
			return err
		}
		body, err := readText(r.ID+" ("+r.Path+")", raw)
		if err != nil {
			return err
		}
		bodies[r.ID], rawSums[r.ID] = body, sha256Of(raw)
		in.Changes = append(in.Changes, store.Change{Op: "update", ID: r.ID, Body: &body})
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	planNote := ""
	if kit {
		// kit.json は一式のディレクトリ (レビュアーが書ける所) にあるので、下書きの ID がサーバで今も判定の無い Review
		// (review-kit が一式を組む下書きと同じ条件) であることを確かめる。判定済みの Review の判定を書き換えて送らない。
		// 世代が違えば (drop の後) 送ると 409 になるので、ここでは止めない
		stale, err := checkKitDraft(base, st)
		if err != nil {
			return err
		}
		// 計画レビューの判定は、対象版が Plan の今の改訂のときだけ、同じ変更のまとまりで計画行に写す。
		// 世代が違えば計画行を組まずに下書きだけを kit.json の世代で送り、サーバの 409 を受ける (作り直したプロジェクトに対象が無くてもよい)
		if !stale {
			change, note, err := planRowChange(base, st, bodies[st.Draft])
			if err != nil {
				return err
			}
			if change != nil {
				in.Changes = append(in.Changes, *change)
			}
			planNote = note
		}
	}
	u := projectPath(base, st.Project, "changesets")
	if *dryRun {
		u += "?dryRun=1"
	}
	res, err := postJSON(e, u, in)
	if err != nil {
		return err
	}
	if err := printWrite(e, res, *asJSON); err != nil {
		return err
	}
	// 更新は {{id}}・{{new:…}} を置き換えないので、コードの外に語のある記録を知らせる (前の改訂からある語かは見分けない)
	for _, r := range changed {
		if _, tokens := core.ReplacePlaceholders(bodies[r.ID], func(string) (string, bool) { return "", false }); len(tokens) > 0 {
			fmt.Fprintf(e.stderr, "%s (%s) の %s は置き換えていない (置き換えるのは作る記録だけで、更新は送った文字のまま保存する)\n", r.ID, r.Path, strings.Join(slices.Compact(slices.Sorted(slices.Values(tokens))), "・"))
		}
	}
	if *dryRun {
		return nil
	}
	if kit {
		if planNote != "" {
			fmt.Fprintln(e.stdout, planNote)
		}
		return nil
	}
	// 送った記録を、入った版の本文で取り出し直す (サーバが生成物を差し込み直す)。流れは 1 本:
	// (1) 送った記録の今の本文と、送った版の改訂を全部そろえる。どの応答も送った結果の世代でなければ、何も書かずに止まる
	// (2) ファイルを 1 つずつ、取り出した本文で置き換える。置き換える直前 (一時ファイルを書いた後) に writeFileIn が送った
	// 本文のままかを確かめ、違えば (送った後の利用者の保存) 書かずに残す
	// (3) 控えを最後に 1 回書く。控えの本文と版はいつも同じ改訂の組にする (置き換えた記録は取り出した本文・その版・その改訂、
	// 残した記録は送った本文・送った版・その改訂。取り出した版は送った後に別の人が変えた後の版でありうるので、送った本文とは組にしない)
	// 途中で止まったら控えは送る前のまま (置き場のファイルは一部だけ置き換わっていることがある)。次の push は 409 で止まる。
	// 送った後の手元の編集を残せるよう、同じ置き場への checkout ではなく、別の置き場に取り出して差分を移す形を案内する。
	// 取り出し直したファイルはサーバの本文 (BOM なし) になる (BOM 付きで書いたファイルの BOM は外れる)
	stopped := func(err error) error {
		if errors.Is(err, errRecreatedAfterPush) {
			return err
		}
		return fmt.Errorf("送った分は版 %d に入ったが、取り出し直しの途中で止まった (控えは送る前のまま。手元の編集を残すため、別の置き場に records checkout して、この置き場の差分を移す): %w", res.Version, err)
	}
	type fetched struct {
		doc  store.RecordDoc
		sent int
	}
	got := map[string]fetched{}
	for _, r := range st.Records {
		if _, ok := bodies[r.ID]; !ok {
			continue
		}
		var doc store.RecordDoc
		if err := getJSON(projectPath(base, st.Project, "records", r.ID), &doc); err != nil {
			return stopped(err)
		}
		if doc.Generation != res.Generation {
			return errRecreatedAfterPush
		}
		sent, err := revisionAt(base, st.Project, r.ID, res.Version, res.Generation)
		if err != nil {
			return stopped(err)
		}
		got[r.ID] = fetched{doc, sent}
	}
	for i, r := range st.Records {
		f, ok := got[r.ID]
		if !ok {
			continue
		}
		body, revision, version := serverContent(f.doc.Body), f.doc.Revision, f.doc.Version
		err := writeFileIn(root, r.Path, []byte(body), rawSums[r.ID])
		if err != nil && !errors.Is(err, errChanged) {
			return stopped(err)
		}
		if err != nil {
			body, revision, version = bodies[r.ID], f.sent, res.Version
			fmt.Fprintf(e.stderr, "%s (%s) は送った後に書き換えられていたので取り出し直していない (送った分は版 %d に入った。今の変更は次の records push で送る。サーバの本文は records get で見る)\n", r.ID, r.Path, version)
		}
		st.Records[i].Revision, st.Records[i].Version, st.Records[i].SHA256 = revision, version, sha256Of([]byte(body))
		st.Version = max(st.Version, version)
	}
	// 送らなかった記録は、取り出した版のまま残す
	if err := saveState(root, stateFile, st); err != nil {
		return stopped(err)
	}
	return nil
}

var errRecreatedAfterPush = errors.New("送った後にプロジェクトが作り直された (送った変更は前の世代に入った。置き場は書き換えていない。別の置き場に records checkout して、この置き場の差分を移す)")

// revisionAt は記録の改訂のうち、版 version で入ったものの番号を返す (改訂の一覧は新しい順)。どのページも世代 generation で
// 読めなければ止まる。
func revisionAt(base, project, id string, version int64, generation string) (int, error) {
	u := projectPath(base, project, "records", id, "revisions") + "?limit=100"
	for {
		var list store.Paged[store.Revision]
		if err := getJSON(u, &list); err != nil {
			return 0, err
		}
		if list.Generation != generation {
			return 0, errRecreatedAfterPush
		}
		for _, r := range list.Items {
			if r.Version == version {
				return r.Revision, nil
			}
			if r.Version < version {
				return 0, fmt.Errorf("%s に版 %d の改訂が無い", id, version)
			}
		}
		if list.NextCursor == nil {
			return 0, fmt.Errorf("%s に版 %d の改訂が無い", id, version)
		}
		u = projectPath(base, project, "records", id, "revisions") + "?limit=100&cursor=" + url.QueryEscape(*list.NextCursor)
	}
}

// checkKitState は一式の控えを確かめる: 送る下書きの ID (引数) が kit.json の下書きと同じ・下書きの記録がちょうど 1 つ・
// 全記録の版が一式の版と同じ。違えば何も送らない (版を書き換えて base を進める形・別の Review を足す形を止める)。
func checkKitState(st fileState, draft string) error {
	if draft == "" {
		return fmt.Errorf("%w: 一式の置き場の push は送る下書きの ID を --draft <ID> で渡す (reviews kit が出した ID。何も送っていない)", errUsage)
	}
	if draft != st.Draft {
		return fmt.Errorf("kit.json の下書き (%s) が --draft (%s) と違う (何も送っていない)", st.Draft, draft)
	}
	drafts := 0
	for _, r := range st.Records {
		if r.ID == st.Draft {
			drafts++
		}
		if r.Version != st.Version {
			return fmt.Errorf("kit.json の %s の版 (%d) が一式の版 (%d) と違う (何も送っていない)", r.ID, r.Version, st.Version)
		}
	}
	if drafts != 1 {
		return fmt.Errorf("kit.json に下書き %s の記録が %d 個ある (1 個のはず。何も送っていない)", st.Draft, drafts)
	}
	return nil
}

// checkKitDraft は一式の下書きを送ってよいかを確かめる。送ってよいのは、同じ世代で判定の無い Review と確かめられたときと、
// サーバの世代が kit.json と違う (送れば 409 になる) と確かめられたとき (stale) だけ。読み出しに失敗したら送らない。
func checkKitDraft(base string, st fileState) (stale bool, err error) {
	var doc store.RecordDoc
	err = getJSON(projectPath(base, st.Project, "records", st.Draft), &doc)
	if err == nil {
		if doc.Generation != st.Generation {
			return true, nil
		}
		if doc.Kind != "review" || core.ParseVerdict(serverContent(doc.Body)) != "" {
			return false, fmt.Errorf("kit.json の下書き %s はサーバで判定の無い Review でない (何も送っていない)", st.Draft)
		}
		return false, nil
	}
	if otherGeneration(base, st) {
		return true, nil
	}
	return false, fmt.Errorf("kit.json の下書き %s を確かめられない (何も送っていない): %v", st.Draft, err)
}

// otherGeneration は、サーバのプロジェクトの世代が控えと違うと確かめられたか (読めなければ false)。
func otherGeneration(base string, st fileState) bool {
	var p store.Project
	return getJSON(projectPath(base, st.Project), &p) == nil && p.Generation != st.Generation
}

// planRowChange は一式から送る計画レビューの判定に合わせて、対象の Plan の計画行を変える更新を返す。
// 変えるのは対象版の改訂が Plan の今の改訂と同じときだけで、古い改訂の Review は判定を記録するだけ (変えないことを note で返す)。
// 更新は下書きと同じ変更のまとまりに入れる (base は kit.json の版なので、その後に Plan が変わっていれば両方入らない)。
func planRowChange(base string, st fileState, draft string) (*store.Change, string, error) {
	verdict := core.ParseVerdict(draft)
	fx := core.ReviewFixedOf(draft)
	target, rev, ok := core.RevisionTarget(fx.TargetVersion)
	if verdict == "" || !ok || !strings.HasPrefix(target, "P-") {
		return nil, "", nil
	}
	var plan store.RecordDoc
	if err := getJSON(projectPath(base, st.Project, "records", target), &plan); err != nil {
		// 下書きを確かめた後に作り直されたと確かめられたら、計画行を組まずに下書きだけを送り、サーバの世代の 409 を受ける
		if otherGeneration(base, st) {
			return nil, "計画行は変えていない: プロジェクトの世代が kit.json と違う", nil
		}
		return nil, "", fmt.Errorf("対象の %s を読めない (何も送っていない): %v", target, err)
	}
	if plan.Generation != st.Generation {
		return nil, "計画行は変えていない: プロジェクトの世代が kit.json と違う", nil
	}
	if plan.Revision != rev {
		return nil, fmt.Sprintf("計画行は変えていない: 対象版 %s は %s の今の改訂 %d と違う (判定は記録した)", fx.TargetVersion, target, plan.Revision), nil
	}
	// 取り込んだ Plan は本文が BOM で始まりうる。置き場のほかの所と同じに中身 (BOM を除いたもの) を読んで書き換え、送る
	body := serverContent(plan.Body)
	// 画像の参照のある本文は、画像の対応を付けずに送ると書き込みの口が 422 にする (判定も入らなくなる) ので、判定だけを記録する
	if refs := core.ShotRefs(body); len(refs) > 0 {
		return nil, fmt.Sprintf("計画行は変えていない: %s の本文に画像の参照 (%d 個) があり、画像の対応を付けて Plan を送れない (判定は記録した)", target, len(refs)), nil
	}
	// 判定を写すのは 承認 でない唯一の計画行。決められなければ判定だけを記録する
	open := core.OpenPlanRows(core.ParsePlan(body, target))
	if len(open) != 1 {
		return nil, fmt.Sprintf("計画行は変えていない: %s の 承認 でない計画行が %d 本で、判定を写す行を決められない (判定は記録した)", target, len(open)), nil
	}
	row := open[0].ID
	state := "差し戻し"
	if verdict == "APPROVE" {
		state = "承認"
	}
	next, err := core.SetRow(core.KindPlan, body, row, state, nil)
	if err != nil {
		return nil, fmt.Sprintf("計画行は変えていない: %s の %s を %s にできない: %v (判定は記録した)", target, row, state, err), nil
	}
	return &store.Change{Op: "update", ID: target, Body: &next}, fmt.Sprintf("%s の計画行 %s を %s にした (%s)", target, row, state, verdict), nil
}

func cmdReviewsKit(e env, args []string) error {
	fs := flag.NewFlagSet("reviews kit", flag.ContinueOnError)
	dir := fs.String("dir", "", "")
	pos, err := parseArgs(fs, args, 2)
	if err != nil {
		return err
	}
	if *dir == "" {
		return fmt.Errorf("%w: --dir が要る", errUsage)
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	var kit store.Kit
	if err := getJSON(projectPath(base, pos[0], "records", pos[1], "kit"), &kit); err != nil {
		return err
	}
	st := fileState{Project: kit.Project, Generation: kit.Generation, Version: kit.Version, Draft: kit.Draft, TakenAt: kit.TakenAt, Records: []fileRecord{}}
	for _, r := range kit.Records {
		if err := kitRecordPath(r.ID, r.Slug, r.Path); err != nil {
			return err
		}
	}
	root, err := openWorkdir(*dir, true)
	if err != nil {
		return err
	}
	defer root.Close()
	unlock, err := lockWorkdir(root)
	if err != nil {
		return err
	}
	defer unlock()
	// 一式は空か無い置き場にだけ書く (取り出した記録や手元の直しを、一式の古い改訂の本文で上書きしない)
	if empty, err := emptyWorkdir(root); err != nil || !empty {
		if err != nil {
			return err
		}
		return fmt.Errorf("一式は空か無い置き場にだけ書く: %s に何かある (何も書いていない)", *dir)
	}
	// 控えの書き先 (空のディレクトリは空と数えるので、同じ名前のディレクトリがありうる) を本文より先に確かめる
	if _, err := checkPath(root, kitFile); err != nil {
		return fmt.Errorf("%v (何も書いていない)", err)
	}
	if afterWorkdirCheck != nil {
		afterWorkdirCheck("kit")
	}
	for _, r := range kit.Records {
		sum := ""
		if !r.Unavailable {
			r.Body = serverContent(r.Body)
			sum = sha256Of([]byte(r.Body))
		}
		st.Records = append(st.Records, fileRecord{ID: r.ID, Kind: r.Kind, Slug: r.Slug, Revision: r.Revision, Version: kit.Version, Path: r.Path, SHA256: sum, Role: r.Role, Unavailable: r.Unavailable})
		if r.Unavailable {
			fmt.Fprintf(e.stdout, "%s  %s@%d は履歴なし (一式に入れていない)\n", r.Role, r.ID, r.Revision)
			continue
		}
		// 一式は空の置き場に書くので、どのファイルも置き換える直前まで無いはず (あれば書かずに止まる)
		if err := writeFileIn(root, r.Path, []byte(r.Body), ""); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "%s  %s\n", r.Role, r.Path)
	}
	if err := saveState(root, kitFile, st); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "判定を書いたら送る: issuehub records push %s --draft %s -m <メッセージ>\n", *dir, kit.Draft)
	return nil
}
