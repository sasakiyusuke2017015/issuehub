# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 83 回目・Codex v20 の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-83-3405385c |
| 作成日時 | 2026-12-14 17:05 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 3405385ce95cc1e9b949d8899e17da2ec2b95cc7 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Claude Code の途中のレビュー・通しで 83 回目 |

## 依頼

司令塔からの依頼（要旨）。

- P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装をコードレビューする。実装者と同じ製品の途中のレビュー
- 全体の差分は `git diff origin/main...3405385c -- . ':!outputs'`
- 焦点: Codex の v20（[R-new7](./R-new7-extract-issueflow-code-review.md)・BLOCKED・B1: MCP の dryRun の明示の null が検査を通って保存になる）への直し 293b36b7（`git diff 50fd3d97 293b36b7`）。R-new7 の `## 対応`（直し方・同じ形の調査の範囲と結果・MCP と REST の道具ごとの表・webhook の結果・REST の起票 I-new-rest-json-null-defaults）を読み、直しが指摘を解消しているか、新しい不具合を入れていないか、調査の結論が正しいかをコードで確かめる
- 必ず見る項目（全体の差分で）: (a) 入力や件数が大きいときの計算量と上限 (b) 同時に呼ばれたときの競合 (c) 外部の応答が途中で切れる・縮む・入れ違う・遅れて届くときに、取れていないものを取れたと記録しないか・古いもので新しいものを上書きしないか (d) Plan の要件と実装の突き合わせ (e) 公開している入力の形（tools/list のスキーマ・OpenAPI）と実際に受ける入力の食い違い（null・型違い・未知の欄・省略と明示の空の違い）と、同じ操作の REST と MCP の検査の食い違い
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしない。当 PR の差分の外の既存コード（REST の書き込みの口は PR 3 でマージ済み）の問題は BLOCKER にせず、既に起票があればそれを指す
- 書いてよいのはこの Review だけ。commit・add・assign・sync・push・GitHub への書き込み・codex の起動はしない。指摘の ID は B1…（BLOCKER）と N1…（NICE-TO-HAVE）

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。v20 の B1 は解消している。NICE-TO-HAVE 2 件 |
| Plan 判定 | N/A | 本 Review では Plan 妥当性は見ない |
| 実装判定 | APPROVE | 直しの論理を追い、`nullPath` を手元の写しで端の入力に当て、直しの試験を DB ありで流し直した |
| 記録整理 | OK（N2） | Plan の判断ログ・派生先の行・R-new7 の対応の節は直しと合っている。起票の作成日時だけ N2 |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| LOW [NICE-TO-HAVE] N1 | [internal/api/mcp.go:442-515](../../internal/api/mcp.go#L442)・[internal/api/mcp.go:390](../../internal/api/mcp.go#L390) | `nullPath` は「null が無い」と「null の場所の名前が空」を同じ空の文字列で返す。最上位の欄の名前が空の文字列で値が null（`{"project":"sample","":null}`）だと、`nullPath` は `""` を返して null の検査を素通りする（手元の写しで確かめた。入れ子なら `images.` のように空でない名前になるので素通りしない）。今は名前 `""` の欄が本体に回り、本体を持つ道具は `decodeStrict` の未知の欄の拒否で、持たない道具は「欄を使わない」で 400 になるので、保存には届かない。ただ null の検査がほかの検査に頼って成り立っている | 戻り値を `(path string, found bool)` にするか、空の名前を `""` と書いて返し、`TestNullPath` に `{"":null}` を足す |
| LOW [NICE-TO-HAVE] N2 | [outputs/issues/I-new-rest-json-null-defaults.md:7](../issues/I-new-rest-json-null-defaults.md) | 起票の作成日時が `2026-12-14 18:30 JST` で、起票を入れた commit（3405385c・17:03 JST）とこの Review の時刻（17:05 JST）より後になっている | `date` で取った実際の時刻に直す |

## 実装レビュー

- **v20 B1（解消）**: `callTool` は権限の検査の直後、本体の外の欄の復号（`dryRun` の `json.Unmarshal`）と本体の `decodeStrict` より前に、引数の生の JSON 全体へ `nullPath` を掛け、null があれば欄の場所つきで 400 を返す（[mcp.go:390](../../internal/api/mcp.go#L390)）。`dryRun: null` は保存の前に断られ、`TestMCPNullArgumentsRejected` が版・記録・改訂が増えないことを見る。`project` の null は `unmarshalString` が権限の検査の前に 400 にする（書けない token に入力の当否を返すのは「project が要る」と同じ段で、前から同じ）。同じ欄が 2 度出る JSON（`{"dryRun":true,"dryRun":null}`）は、map への復号が後ろの値を採っても `nullPath` が生の JSON を前から全部読むので断る
- **`nullPath` の論理**: オブジェクトでは「次の字句が欄の名前か」を `isKey` で持ち、値を 1 つ読み終えるたびに親を進める。空のオブジェクト・空の配列・入れ子の配列・オブジェクトの後の null（`{"a":{},"b":null}` → `b`、`{"a":[[],[null]]}` → `a[1][0]`、`{"x":[{"a":1},null]}` → `x[1]`）を手元の写しで当てて正しい。名前の中の `"` は名前のまま返り、誤りの文はほかの誤りと同じく JSON に符号化されて返る。読めない JSON は空を返すが、その前の `json.Unmarshal(raw, &args)` が読めない引数を 400 にしているので、ここに読めない JSON は来ない。名前が空の欄だけ N1
- **本体の外の欄の空の文字列**: `call.Env` の値が `""` なら 400（[mcp.go:394](../../internal/api/mcp.go#L394)）。REST の `checkQuery` の空の値の 400 とそろう。tools/list の形は本体の外の文字列の欄に `minLength: 1` を付け、`envProject`・`envID` のように道具の間で共有する map は `maps.Clone` してから書くので、共有の map を書き換えない（並行の tools/list でも競合しない）
- **調査の結論の確かめ**:
  - 本体の形（RecordInput・ChangesetInput・Change・Images・OpInput・NoteInput）は、どの欄も `type` を持ち、`["…","null"]`・`nullable`・型の無い欄（null も受ける自由な形）が無いことを openapi.json で確かめた。どの欄の null も断るのは公開している形と合う。`TestToolSchemaMatchesCallTool` は明示の null の許可だけを見るが、型の無い欄が無いので今は足りる
  - REST の書き込みの口（`decodeStrict`）は PR 3b の差分で変わっていない（api.go の差分は PR の状態の読む口と limiter の共有、store/ops.go は confirm の PR の状態の読み、write.go は `prepare` の追加だけ）。REST の null の扱いが PR 3 のコードという結論と、I-new-rest-json-null-defaults への起票は正しい。ops.go の confirm に REST で `pr: null` を送ると `in.PR` が空で番号として読めず、未取得のまま確認させない側に倒れる（PR 3b で足した経路は null で緩まない）
  - webhook（[hooks.go:96-132](../../internal/api/hooks.go#L96)）の `number`・`pull_request.number`・`repository.full_name` の null は 0 か空になり、知らないリポジトリか番号なしとして 202 で捨てる。PR の状態は forge から読み直すので、null で状態は変わらない。R-new7 の結論のとおり
- **(a) 計算量と上限**: `nullPath` は JSON の字句を 1 度だけ前から読み、場所の文字列は見つけたときに 1 度だけ組む。入れ子の段の数は、先に流れる `json.Unmarshal` の入れ子の上限（10000 段）で抑えられる。引数の大きさは MCP の要求の本文の上限に比例する 1 回の処理。本体の外の欄の空の検査は欄の数（道具ごとに数個）に比例
- **(b) 競合**: 直しは共有の状態を足していない。`toolSchema` は共有の envelope の map を写してから書く。`openAPISchemas` は `sync.OnceValue` のまま
- **(c) 外部の応答の切れ・縮み・入れ違い・遅れ**: 直しは外部の応答に触れない。82 回目（[R-new6](./R-new6-extract-issueflow-code-review.md)）で確かめた変更ファイルのページの続き・総件数の照合・遅れて届いた状態の扱いから変わっていない
- **(d) Plan との突き合わせ**: P-0001 の MCP の段（REST と同じ検査・同じ誤りの形で store の口を呼ぶ）に対し、MCP の方が null を断る側に寄った。食い違いは REST 側の既存の問題として起票され、Plan の判断ログと派生先の行に書かれている
- **(e) 公開する形と受ける入力**:
  - null: MCP はどの欄も 400、公開する形もどの欄も null を許さない（一致）。REST は本体の null を省いたのと同じに扱う（I-new-rest-json-null-defaults・差分の外）
  - 型違い: 文字列・真偽値・整数の欄に別の型は復号の誤りで 400。`limit`・`at` は整数で読むので `1.0` も 400 になる（JSON Schema の integer より狭く断る側。通さないものを通すことは無い）
  - 未知の欄: 本体の外に無い欄は本体に回り、`decodeStrict` か「欄を使わない」で 400。op の道具は `checkOpFields` でも操作に無い欄を 400。形は `additionalProperties: false`（一致）
  - 省略と明示の空: 本体の外の文字列の欄は省略が既定・空が 400 で、形の `minLength: 1` と一致。本体の文字列の欄（`ref`・`note` など）の空は REST と同じ意味で通る（形にも minLength は無い）
  - REST と MCP の同じ操作の食い違いは、R-new7 の表のとおり（null の扱いと、create_record の id の 422/400 の既存の起票 I-new-rest-record-id-422）。表の中身はコードと合っていた
- 足したテストは今の出し分け（null と空が 400・版と記録と改訂が増えない・null の場所・形が null を許さない）を固定していて、消した機能を否定で固定するものは無い

## 検証

- [x] `gofmt -l internal/` → 出力なし
- [x] `go vet ./internal/api/` green
- [x] DB あり（`ISSUEHUB_TEST_DATABASE_URL`・`-p 1`・`-count=1`）: `go test -run 'TestNullPath|TestMCP|TestToolSchema' ./internal/api/` ok
- [x] `nullPath` の写しを作業ツリーの外（scratchpad）で端の入力に当てた（空のオブジェクトの後・配列の中のオブジェクトの後・入れ子の空の配列・名前の中の `"`・同じ名前 2 度・空の名前）
- [ ] 全体の `go test ./...` と `-race` は機械の大きさのため流していない（実装担当の 3405385c での結果を参照）

## フォローアップ

- [ ] N1・N2 を直すか、見送るものを起票する（起票は取り込む側）

## 対象版の後の変更の確認

- 対象の commit: 742e9553b6a5539af932adf1c941a77ad8a87cd9（`git diff 3405385c 742e9553`。`internal/api/mcp.go` と `internal/api/mcp_test.go` だけ）と、N2 の未 commit の変更（[I-new-rest-json-null-defaults](../issues/I-new-rest-json-null-defaults.md) の作成日時）
- 判定: APPROVE
- 理由:
  - **N1（解消）**: `nullPath` は `(path, found)` を返し、呼び出し元は `found` で判定する（[mcp.go:390](../../internal/api/mcp.go#L390)）。名前が空の欄は `""` と書いて返すので、`{"project":"sample","":null}` も 400 になる。値の全体が null なら名前は空で「見つかった」を返し、`callTool` は名前を `引数` にする。ただし `callTool` は前の段で引数の全体の null を `{}` に置き換えるので、この分岐は `nullPath` の返り値をそろえるためのもので、MCP の口から届くことはない。`nullPath` の呼び出しはこの 1 か所だけ。`TestNullPath` は `{"project":"sample","":null}`・`{"a":{"":null}}`・`null` の 3 つを、`TestMCPNullArgumentsRejected` は名前 `""` の null を持つ `add_note` を足していて、今の出し分けを固定している。消した機能を否定で固定する試験はない。名前が `"` 1 文字の欄と空の名前は、誤りの文の上で同じ `""` に見えるが、表示だけの違いで判定は変わらない
  - **N2（解消）**: 作成日時が `2026-12-14 16:40 JST` になった。R-new7（16:33）より後で、起票を入れた commit（17:03）より前。commit はまだされていない（取り込む側が commit する）
  - 確認: `gofmt -l internal/api` は出力なし、`go vet ./internal/api/` は緑。DB を使う試験 `go test -p 1 -count=1 -run 'TestNullPath|TestMCPNullArgumentsRejected|TestToolSchemaMatchesCallTool' ./internal/api/` は ok

## 対応

実装担当（Claude Code）が取り込んだ。見送りは無い。

- **N1（直した・742e9553）**: nullPath は見つかったかを別に返し、名前が空の欄は `""` と書いて返す。引数の全体の null も見つかった扱いにする（MCP の口では前の段で `{}` になるので届かない）。
  TestNullPath に `{"project":"sample","":null}`・`{"a":{"":null}}`・`null` を、TestMCPNullArgumentsRejected に名前 `""` の null を持つ add_note を足した。TestNullPath は直す前の nullPath の戻り値の形では build が通らないことで落ちるのを確かめた（名前 `""` の null の add_note は、直す前も未知の欄の拒否で 400 だった）
- **N2（直した）**: I-new-rest-json-null-defaults の作成日時を、ファイルを作った時刻の 2026-12-14 16:40 JST に直した
- 対象版の後の変更（742e9553 と N2）は、同じレビュアーが上の「対象版の後の変更の確認」で APPROVE とした
- 検査（742e9553）: gofmt -l の出力なし・build・vet・go test -p 1 ./... の全 package ok・internal/api の -race ok

APPROVE
