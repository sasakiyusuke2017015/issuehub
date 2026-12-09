# I-new-write-request-memory: 書き込みの要求 1 件で持つメモリを減らし、本文でない欄の数え方を構造で決める

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-09 23:40 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new27-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 20 の N23 のうち、直さずに残した所 |

書き込みの口（[internal/api/write.go](../../internal/api/write.go) の `readWrite`）は、要求 1 件で、読み取りのバイト列（上限 37MiB）・`fieldBytes` の `any` への復号・構造体への復号（`decodeStrict`）と、作る記録の本文の写しを同時に持つ。
上限いっぱいの要求ではおよそ 100MiB を超えうる（測っていない）。指紋の `string(body)` の写しは N23 の対応で無くした。

- `fieldBytes` は、欄の名前が `body` の文字列をどこにあっても本文として数えない。今の口では、知らない欄は `decodeStrict` が 400 にし、操作の口の使わない欄は `checkOpFields` が 400 にするので、`body` の欄があるのは本文を受ける所だけ。ただし `images` の map のキーが `body` のときも数えない（値は画像の参照の検査で 422 になるが、読むまではメモリに持つ）
- 直すなら、`fieldBytes` と構造体への復号を 1 回の読みにまとめ、本文として数える場所を入力の型（`ChangesetInput.changes[].body`・`IssueInput.body`・`NoteInput.body`・`OpInput.body`）で決める。同時に読める要求の数（接続の数）とあわせて、上限いっぱいの要求を並べたときのメモリを測る
