package store

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"time"
)

// Manifest は書き出しの目録 (写しからの復元が照らす)。
type Manifest struct {
	Project string           `json:"project"`
	Version int64            `json:"version"`
	Next    map[string]int   `json:"nextNumbers"`
	Records []ManifestRecord `json:"records"`
	// Files は書き出した各ファイルのパス → SHA-256
	Files map[string]string `json:"files"`
}

// ManifestRecord は目録の記録 1 本。
type ManifestRecord struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Slug       string `json:"slug"`
	Revision   int    `json:"revision"`
	HumanState string `json:"humanState"`
	Path       string `json:"path"`
}

// exportFile は書き出すファイル 1 つ。
type exportFile struct {
	Path string
	Body []byte
}

// snapshot は今の版の書き出し: 記録の置き場 (`<outputs>/<種類>/<ID>-<slug>.md`) の Markdown (生成物を差し込んだもの) と目録。
// 版・本文・次の番号は 1 つのスナップショットで読む (取り込みと重なっても、前か後のどちらかの版に揃う)。
func (s *Store) snapshot(ctx context.Context, project string) ([]exportFile, Manifest, error) {
	type snap struct {
		c current
		p ProjectDetail
	}
	// 全部の記録の本文を読むので、重い読む口と同じ順番を取る (同時に読む数を抑える)
	got, err := heavyRead(ctx, s, func(q Querier) (snap, error) {
		c, err := loadCurrent(ctx, q, project)
		if err != nil {
			return snap{}, err
		}
		p, err := getProject(ctx, q, project)
		return snap{c, p}, err
	}, func(s snap) (snap, error) { return s, nil })
	if err != nil {
		return nil, Manifest{}, err
	}
	c, p := got.c, got.p
	m := Manifest{Project: project, Version: c.Project.Version, Next: p.Next, Records: []ManifestRecord{}, Files: map[string]string{}}
	files := []exportFile{}
	for i, r := range c.Records {
		rel := path.Join(c.Project.OutputsName, recordPath(r.ID, r.Slug))
		body := c.Rendered[i].Text
		files = append(files, exportFile{rel, []byte(body)})
		m.Files[rel] = sha256Hex(body)
		m.Records = append(m.Records, ManifestRecord{ID: r.ID, Kind: r.Kind, Slug: r.Slug, Revision: r.Revision, HumanState: r.HumanState, Path: rel})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, m, nil
}

// ExportDir は今の版を dir に書き出す。legacy なら記録の置き場だけ (issueflow の書式のファイルの木。切り替えを戻すときの形。道具と構成は書かない)、
// そうでなければ目録 manifest.json も置く (API の tar.gz と同じ中身)。dir は無いか空であること。
func (s *Store) ExportDir(ctx context.Context, project, dir string, legacy bool) (Manifest, error) {
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return Manifest{}, fmt.Errorf("書き出し先が空でない: %s", dir)
	}
	files, m, err := s.snapshot(ctx, project)
	if err != nil {
		return Manifest{}, err
	}
	if legacy {
		files, m = withoutCatalog(files, m)
	} else {
		raw, err := json.MarshalIndent(m, "", "  ")
		if err != nil {
			return Manifest{}, err
		}
		files = append(files, exportFile{"manifest.json", append(raw, '\n')})
	}
	for _, f := range files {
		full := filepath.Join(dir, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return Manifest{}, err
		}
		if err := os.WriteFile(full, f.Body, 0o644); err != nil {
			return Manifest{}, err
		}
	}
	return m, nil
}

// ExportTar は今の版の書き出し (記録の置き場と manifest.json) を tar.gz で w に書く。
func (s *Store) ExportTar(ctx context.Context, project string, w io.Writer) (Manifest, error) {
	files, m, err := s.snapshot(ctx, project)
	if err != nil {
		return Manifest{}, err
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return Manifest{}, err
	}
	files = append(files, exportFile{"manifest.json", append(raw, '\n')})
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	now := time.Now()
	dirs := map[string]bool{}
	for _, f := range files {
		for d := path.Dir(f.Path); d != "." && !dirs[d]; d = path.Dir(d) {
			dirs[d] = true
		}
	}
	dirList := make([]string, 0, len(dirs))
	for d := range dirs {
		dirList = append(dirList, d)
	}
	sort.Strings(dirList)
	for _, d := range dirList {
		if err := tw.WriteHeader(&tar.Header{Name: d + "/", Typeflag: tar.TypeDir, Mode: 0o755, ModTime: now}); err != nil {
			return m, err
		}
	}
	for _, f := range files {
		if err := tw.WriteHeader(&tar.Header{Name: f.Path, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(f.Body)), ModTime: now}); err != nil {
			return m, err
		}
		if _, err := tw.Write(f.Body); err != nil {
			return m, err
		}
	}
	if err := tw.Close(); err != nil {
		return m, err
	}
	return m, gz.Close()
}

// withoutCatalog は道具と構成のファイルと目録の行を除く (issueflow の書式は道具と構成の種類を知らない)。
func withoutCatalog(files []exportFile, m Manifest) ([]exportFile, Manifest) {
	skip := map[string]bool{}
	records := m.Records[:0:0]
	for _, r := range m.Records {
		if catalogKind(r.Kind) {
			skip[r.Path] = true
		} else {
			records = append(records, r)
		}
	}
	out := files[:0:0]
	for _, f := range files {
		if !skip[f.Path] {
			out = append(out, f)
		}
	}
	sums := make(map[string]string, len(m.Files))
	for p, sum := range m.Files {
		if !skip[p] {
			sums[p] = sum
		}
	}
	m.Records, m.Files = records, sums
	return out, m
}
