# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 24 回目・横断）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-24-d8ed3c54 |
| 作成日時 | 2026-12-10 00:35 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。R-new20・R-new22・R-new24・R-new28 のレビュアーと同じ。役は領域ではなく横断） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | d8ed3c54e95d243afdd16fc2ffe9434b315bb067 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の全体（`git diff origin/main...d8ed3c54 -- . :!outputs`）を、Codex の指摘の型と領域の境目で横断して見た。重点は 663f69f8..d8ed3c54 の新しい仕組み。HEAD e02d8f31 と対象版の差は outputs/ だけ（`git diff --name-only d8ed3c54 e02d8f31` で確かめた） |
| 派生先 | I-new-plan-text-write-api-audit-lines | 生成 |

## 依頼

PR 3 の Claude Code のコードレビュー 24 回目をお願いします。core は前回の 21（APPROVE）から、比べの試験の間引き（通常は 3 件おき・ISSUEHUB_CORE_FULL=1 で全件）しか変わっていません。今回のあなたの役は領域ではなく「横断」: ほかの 2 人が領域ごとに読んでいるので、領域の境目と、Codex がこれまで見つけてきた型を PR 3 の全体に当ててください。

- worktree: /home/sdt_op/issuehub。対象版 d8ed3c54e95d243afdd16fc2ffe9434b315bb067（コードの最後の commit。HEAD は記録の commit e02d8f31bc7005f821b72369aa7ca63d0347aac1）。PR 3 の全体は git diff origin/main...d8ed3c54e95d243afdd16fc2ffe9434b315bb067 -- . :!outputs。前回の対象版からは git diff 663f69f8cdf558f836c84463af91be2f29a49066 d8ed3c54e95d243afdd16fc2ffe9434b315bb067 -- . :!outputs
- 保存先: outputs/reviews/R-new31-extract-issueflow-code-review.md（新しく作る。レビュアー欄 Claude Code、レビュー ID extract-issueflow-claude-code-review-24-d8ed3c54、系譜に 対象 P-0001、対象版は上の 40 桁、作成日時は今の JST）。別のレビュアーが R-new29・R-new30 を並行して書くので触らない。書くのはこの 1 ファイルだけ。commit・push をしない。
- やり方:
  1. Codex の 7 回のコードレビュー（outputs/reviews/R-new4・R-new6・R-new7・R-new10・R-new12・R-new13・R-new16 の指摘の表だけ。B1〜B43）を読み、指摘を型に分ける（例: 確かめてから使うまでの間・先頭だけ見る検査・検査と保存で読み方が違う・ロックや接続を持ったまま重い処理・利用者のファイルを消す / 上書きする・再送で結果が変わる・案内の文が実際と違う・Plan の文と実装の食い違い）。型ごとに、PR 3 の全体でまだ当てていない所を探す。領域の境目を優先する: CLI が作る要求とサーバの検査の食い違い（CLI が送るのにサーバが弾く / サーバが受けるのに CLI が作れない・CLI の事前の検査とサーバの検査の差）・core の関数を store と cmd が違う前提で呼ぶ所・migration の制約と store の検査の差・openapi.json と CLI の usage と Plan のコマンドの表の 3 つの食い違い（既に起票されているものは除く。起票は outputs/issues/I-new-*.md）。
  2. Plan との照合: outputs/plans/P-0001-extract-issueflow.md の PR 3 の節（実装計画 3・番号と書き込みの節・検証の前書き）を 1 文ずつ、実装か試験か起票のどれが受けているかを当てる。受けが無い文を挙げる（前回、BOM の文が 1 つ漏れていた）。
  3. 今回の差分で入った新しい仕組み（heavyRead・checkQuery・unpairedSurrogate・OpFields・placeNew・kitRecordPath・checkUTF8）を、作った人と違う目で 1 つずつ読み、単純な読み違い（境の条件・誤りの握りつぶし・返し忘れ）を探す。ほかの 2 人も見るが、重なってよい。
  4. serve の起動と終了（SIGTERM の間の書き込み・温めの間の要求・timeout の設定）と、今回の heavyRead の枠の関係。
- 見つけたものは、できる限り試験か小さなプログラムで再現してから書く。DB を使う再現は 1 つの package に絞って流す（ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres。ほかの 2 人が cmd と internal の全体を流しているので、全体は流さない）。
- 検査: gofmt -l・go build ./...・go vet ./...・go test -count=1 ./core（Go は $HOME/sdk/go/bin）。外のサービスの API は叩かない。実験のファイルはスクラッチパッド（/tmp/claude-1000/s/432626741806/scratchpad/r31/ の下）に置く。比べ用の git worktree を作ったら終わりに消す。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

報告: 判定・指摘ごとの再現・型の表と当てた所・Plan の文で受けの無いもの・流した検査・見た範囲と見ていない範囲。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | 今回足した BOM の扱い（`records push` は先頭の BOM を取り除いて読む）が、checkout と push の取り出し直しの照らし方に入っておらず、BOM の付いたファイルで checkout が止まり続け、push が事実と違う案内を出す（B47。再現した） |
| Plan 判定 | N/A | 計画は見ていない（Plan の文と実装の照合は記録整理と N64） |
| 実装判定 | NEEDS WORK | B47。ほかは NICE-TO-HAVE の N63・N65 |
| 記録整理 | FOLLOW-UP | 受けの無い Plan の文が 3 つ（N64） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B47 | [cmd/issuehub/files.go:396](../../cmd/issuehub/files.go#L396)（`changedFiles`。BOM を取り除いて照らす）・[files.go:520-521](../../cmd/issuehub/files.go#L520-L521)（checkout の `check`。生のバイト列で照らす）・[files.go:855](../../cmd/issuehub/files.go#L855)（push の取り出し直し。`want` は BOM を取り除いた本文の SHA-256 で、`writeFileIn` は生のバイト列と照らす） | **検査と保存で BOM の読み方が違う。** 今回 `changedFiles` と `readText` は先頭の BOM を取り除いて読むようにしたが、checkout の「未送信の編集」の判定と push の取り出し直しの照合は、ファイルの生のバイト列（BOM 込み）を控えの SHA-256（BOM なしの本文）と比べる。(1) BOM だけを足したファイルは、`records status` と `records push` では「変わっていない」なのに、`records checkout` は「控えと違うファイル（未送信の編集）がある。送るなら records push …」で止まる（push は「変わったファイルが無い」と返すので、案内の 1 つ目は行き止まり）。(2) BOM と編集のあるファイルを push すると、送って版も進むのに「送った後に書き換えられていたので取り出し直していない…今の変更は次の records push で送る」と出る（送った後の編集は無く、次の push は「変わったファイルが無い」）。ファイルは BOM 付きで残るので、その後の checkout も (1) と同じに止まり続ける。主な開発環境の PowerShell 5.1 の `Set-Content -Encoding UTF8`・`Out-File` は BOM を付けて書くので、Windows で編集した記録で普通に起きる。消えるデータは無いが、手元を消すまで checkout できず、案内が実際と違う | BOM を取り除いた本文で照らす関数を 1 つにし、`changedFiles`・checkout の `check`（`string(raw) != body` と `sha256Of(raw) != taken`）・`writeFileIn` に渡す `want` の照合（push の取り出し直しと checkout の書く直前の確かめ）を同じ読み方にする。push の取り出し直しで、違いが BOM だけのファイルはサーバの本文で書き直す（BOM を外す）。下の再現を cmd の試験に足す（BOM だけを足したファイルの checkout し直しが通る・BOM と編集の push の後に注意が出ず、置き場のファイルがサーバの本文になる） |
| [NICE-TO-HAVE] LOW N63 | [internal/store/admin.go:21](../../internal/store/admin.go#L21)（`tokenNameRe`）・[migrations/0002_writes.sql:17](../../migrations/0002_writes.sql#L17)（`api_tokens.name` の CHECK） | **migration の制約と store の検査の差。** 同じ形 `^[^/\s]+/[^/\s]+$` だが、Go の `\s` は `[\t\n\f\r ]`、PostgreSQL（en_US.utf8）の `\s` は全角の空白・U+2028・`\v` なども含む。`tokens create --name "a　b/c"`（全角の空白）・`"a\vb/c"`・`"a b/c"` は store の検査を通り、INSERT で `violates check constraint "api_tokens_name_check" (SQLSTATE 23514)` の生のエラーになる（何も作られないので害は無い。名前の形の 422 の文の代わりに DB のエラーが出る） | store の正規表現を DB と同じ集合にする（`[^/\s\v\x{00A0}…]` か、`unicode.IsSpace` で手書き）か、CHECK を Go の集合に合わせる。どちらかに寄せた試験を 1 つ足す |
| [NICE-TO-HAVE] LOW N64 | [P-0001](../plans/P-0001-extract-issueflow.md) の 379 行・575 行・376 行 | **受けの無い Plan の文が 3 つ。** (a) 379 行「書き込みの口: `/api/v1/` の `POST` と `DELETE`」: DELETE の口は無い（削除は変更のまとまりの `op: delete`）。ほかの Plan と起票にも無い。(b) 575 行（実装計画 3）「`audit list`（期限を過ぎた検証・保留の到達・論点。…）」: `core/audit.go` は論点を出さない（論点は `turn` が出し、`TestTurnAndAudit` も `turn.Decide` で見る）。481 行のコマンドの表（棚卸しは確認待ちの PR のマージ・期限超過・保留の到達）と実装は一致していて、575 行だけが食い違う。(c) 376 行「compose の issuehub に `stop_grace_period: 35s` を書く」: compose は PR 6（P-new-issuehub-deploy-backup）に移ったが、そちらの Plan に `stop_grace_period` も SIGTERM の待ちも無い。コードの側（`shutdownWait = 30s`・`TestServeSigterm`）は受けている | (a) は 379 行を `POST` だけにする（削除は変更のまとまり）。(b) は 575 行から「論点」を外して 481 行に合わせる。(c) は P-new-issuehub-deploy-backup の compose の節に `stop_grace_period: 35s` と理由を移す（P-0001 の文は PR 6 を指す形に） |
| [NICE-TO-HAVE] LOW N65 | [cmd/issuehub/server.go:41-96](../../cmd/issuehub/server.go#L41-L96)・[internal/store/views.go:129](../../internal/store/views.go#L129)（`heavyRead`） | **止まるときと重い読む口の枠。** (1) `srv.Shutdown` は走っている要求の context を切らないので、`heavyRead` の枠を待っている要求は、SIGTERM の後も枠が空くまで待って計算する。枠は接続の数の半分なので、重い GET が積まれていると `shutdownWait` を超えて `Shutdown` が `context deadline exceeded` を返し、serve は誤りで終わる（書き込みは先に Drain で待ち終えているので、半端な版は残らない）。(2) `st.Warm(ctx)` の途中で SIGTERM を受けると、Warm は ctx の誤りで返り「温められなかった」と Warn を出した後、`Listen` と `Serve` を始めてから止まる（一瞬だけ要求を受ける）。どちらもコードを読んだだけで、流していない | (1) `http.Server.BaseContext` に止まるときに切る context を渡すか、`heavyRead` の枠の待ちに止まる印を足し、止まった後は 503（`shutting_down`）で返す。(2) Warm の後に `ctx.Err()` を見て、受け付ける前に終わる |

### B47 の再現

対象版の worktree（スクラッチパッド）の cmd/issuehub に試験を 1 つ足し、`clientFixture`（DB あり）で流した（cmd/issuehub の 1 つの試験だけ）:

| 手順 | 結果 |
|---|---|
| checkout した `plans/P-0001-sample.md` の先頭に BOM だけを足し、`records status` | 終了コード 0・`M` の行なし（変わっていない） |
| 続けて同じ置き場に `records checkout sample P-0001` | 終了コード 2・「何も書いていない。控えと違うファイル (未送信の編集) がある: P-0001 (plans/P-0001-sample.md)。送るなら records push、…」 |
| BOM と本文の編集を書いて `records push -m …` | 終了コード 0・版 2 に入った。stderr に「P-0001 (plans/P-0001-sample.md) は送った後に書き換えられていたので取り出し直していない (… 今の変更は次の records push で送る …)」。ファイルは BOM 付きのまま |
| 続けて `records status`・`records push` | status は版 2 で `M` なし、push は「変わったファイルが無い (何も送っていない)」 |

既存の `TestWritesStopOnInvalidUTF8` の BOM の部分は、push の終了コードとサーバの本文だけを見ていて、注意の文と置き場のファイル・その後の checkout を見ていない。

### N63 の再現

同じ worktree の cmd/issuehub で `runWith(vars, "tokens", "create", "--project", "sample", "--scope", "read", "--name", n)` を 3 つの名前で流した。どれも終了コード 2 で、stderr は `ERROR: new row for relation "api_tokens" violates check constraint "api_tokens_name_check" (SQLSTATE 23514)`。PostgreSQL に直接 `SELECT $1 ~ '^[^/\s]+/[^/\s]+$'` を当てると、全角の空白・U+2028・`\v`・`\f` で偽、NBSP・U+0085 で真だった（DB の `datctype` は en_US.utf8）。

## 実装レビュー

### Codex の指摘の型と、PR 3 の全体に当てた所（やり方 1）

| 型 | Codex の指摘 | 当てた所（今回） | 結果 |
|---|---|---|---|
| 検査と保存で読み方が違う | B24・B25・B28・B32・B41 | BOM（`changedFiles`・checkout の `check`・push の取り出し直し・`readText`）・`unpairedSurrogate` と `encoding/json`・`checkOpFields` と構造体への復号（大文字小文字）・`newLineDoc` と `splitLineBreaks`（R-new28 で確かめ済み） | **B47**。`unpairedSurrogate` は `encoding/json` が U+FFFD に置き換える入力と 30 万件で全部一致。`checkOpFields` は `EqualFold` で復号と同じに照らす |
| migration の制約と store の検査の差 | （型として新しい） | `api_tokens.name`・`op_results.op_id`（uuid 型。store は小文字にしてから UUID の形を見る）・`fingerprint` | **N63**。ほかは一致 |
| 先頭だけ見る・一部だけ見る検査 | B12・B13・B15・B43 | `checkQuery`（同じ欄の重複は `query` が先に 400 にするので `vs[0]` だけで足りる）・`unpairedSurrogate`（文字列の全部を走る）・`kitRecordPath`（ID・slug・置き場の形を全部照らす） | 穴なし |
| 確かめてから使うまでの間 | B3・B10・B16・B17・B21・B23・B30・B40・B42 | `placeNew`（無かったはずのファイルは、ハードリンクで「既にあれば失敗」にして置く。ハードリンクを作れないファイルシステムだけ rename に戻る。説明どおり）・`ReviewKit` の読み直し（線の文脈を導いた版と一式を読んだ版を照らし、違えば導き直す。`RecordDoc.Version` はプロジェクトの版なので照らし方は合う） | 穴なし |
| ロックや接続を持ったまま重い処理 | B22・B27 | `heavyRead`（読むトランザクションを閉じてから計算）・`ReviewKit` の最後の手（6 回違ったら枠を取って 1 つのトランザクションの中で導く。枠が接続の半分なので書き込みの接続は残る）・`Warm`（受け付ける前） | 穴なし。止まるときの関係は N65 |
| 利用者のファイルを消す・上書きする | B2・B26・B30・B31・B40・B42 | `placeNew`・`kitRecordPath`（控え・鍵・ほかの名前を指す一式のパスを書かない）・`localPath` の整え（確かめと書き込みを同じ整えたパスで行う）・checkout の同じ ID の重なりと壊れた控え | 穴なし（B47 は消さず、止まる側） |
| 再送で結果が変わる | B7・B11・B16 | `opId` の小文字への揃え（指紋は送った本文のバイト列なので、大文字と小文字だけが違う同じ `opId` の送り直しは 409 `op_id_reused` になる。CLI は小文字の UUID だけを作るので、CLI からは起きない）・BOM を取り除いた後の本文で指紋を取る | 指摘にしない（Plan の「同じ `opId` と同じ要求の指紋」のとおり） |
| 案内の文が実際と違う | B26 | checkout の残したファイルの案内（控えの有無で分けた）・push の取り出し直しの注意・`checkOpFields` の「使う欄」・知らない操作（`checkOpFields` より先に 404） | **B47**（push の注意と checkout の案内） |
| 誤りの握りつぶし | B4 | `placeNew` の `root.Remove(tmp)` の誤り（残った一時ファイルは次の掃除が拾う名前）・`Warm` の誤り（説明どおり起動を続ける）・`ReviewKit` のループ | 穴なし（Warm と SIGTERM は N65） |
| Plan の文と実装の食い違い | B5・B6・B8・B11・B13・B14 | 下の「Plan との照合」 | **N64** |

**領域の境目**:

- **CLI が送る query とサーバの `checkQuery`**: CLI が付ける欄（`limit`・`kind`・`cursor`・`at`・`target`・`targetSha`・`noVerdict`・`by`・`dryRun`）はどれも口の受ける欄に入り、空の値は CLI が付けない（`--target ""` は欄を付けない）。`checkQuery` は認証の前に走るので、token の無い要求に打ち間違いの欄があると 401 でなく 400 になる（害なし。指摘にしない）
- **CLI の `checkUTF8` とサーバの UTF-8・サロゲートの検査**: CLI は `json.Marshal` の前に要求の値の文字列を全部照らし、ファイルの本文は `readText` で BOM を取ってから照らす。サーバは要求の本文の先頭の BOM を取ってから UTF-8 とサロゲートを照らす。どちらも先に止まるので、CLI が送るのにサーバが弾く形は見つからなかった。**JSON の文字列の中の BOM**（API の利用者が本文の頭に U+FEFF を入れたもの）は、サーバも取り除かずにそのまま持つ（要求の本文の先頭だけを取る）。Plan の文（616 行）は「先頭の BOM」なので食い違いではない
- **`OpFields` と CLI の操作の要求**: `OpInput` の欄はどれも `omitempty` なので、CLI は使わない欄を送らない
- **openapi.json と CLI の usage と Plan のコマンドの表**: 操作の表のコマンドは全部 usage にある。`dryRun` は API の全部の書く口が受けるが、CLI は `records push --dry-run` だけ（Plan の表もそのとおり）

### Plan との照合（やり方 2）

実装計画 3（自動テストの句を 1 つずつ）・「番号」・「書き込み」（dryRun・画像の参照・操作の ID・上限・凍結・止まったとき・token・書き込みの口）・「操作の口」の表と箇条・検証の前書き（616 行の BOM の文を含む）を、実装・試験・起票・後の PR の Plan に当てた（照合の一部は読むだけのサブエージェントに分け、結果の 3 件は自分で Plan とコードを開いて確かめた）。

- 受けの無い文は N64 の 3 つ
- 自動テストの句は全部、名前の付いた試験が受けていた。BOM の文（616 行）は、サーバ（[internal/api/write.go:137](../../internal/api/write.go#L137)・試験 [internal/api/write_test.go](../../internal/api/write_test.go)）と `records push`（`readText`・試験 `TestWritesStopOnInvalidUTF8`）が受けている。ただし push の後と checkout は B47
- 実装はあるが試験の無い文（「番号」の節。自動テストの句には無いので食い違いではない）: ID を書かない `ledger` の作成が `V` になり 2 件目は 409 `duplicate_id`・台帳の無いプロジェクトで `V` の行を変えると 404

### 新しい仕組みを 1 つずつ（やり方 3）

| 仕組み | 読んだこと | 結果 |
|---|---|---|
| `heavyRead`（[views.go:129](../../internal/store/views.go#L129)） | 枠の取り方（ctx が切れたらやめる）・読むトランザクションを閉じてから計算・計算の前の `ctx.Err()`・枠は `max(1, MaxConns/2)` | 穴なし |
| `checkQuery`（[api.go:72](../../internal/api/api.go#L72)） | 重複は `query` が先に 400・空の値・受けない欄・口ごとの欄の表（CLI が付ける欄と照らした） | 穴なし |
| `unpairedSurrogate`（[write.go](../../internal/api/write.go)） | 文字列の内外・2 文字のエスケープ（`\\u` を読み違えない）・対の後の進み方（12 バイト）・末尾の欠けた `\u`。`encoding/json` と 30 万件の乱数で比べて差 0 | 穴なし |
| `OpFields`・`checkOpFields` | 知らない操作は先に 404・共通の欄・`images` はどの操作にも置ける（受けない操作は store が 422）・大文字小文字 | 穴なし |
| `placeNew`（[files.go:293](../../cmd/issuehub/files.go#L293)） | ハードリンクの「既にあれば失敗」・ほかの誤りで rename に戻る・一時ファイルの消し忘れは次の掃除が拾う | 穴なし（説明どおり、ハードリンクの無いファイルシステムでは前の競合が残る） |
| `kitRecordPath`（[files.go:110](../../cmd/issuehub/files.go#L110)） | 台帳・知らない接頭辞・slug に `/` や `..` を含む一式（`ParseFileName` で外れる） | 穴なし |
| `checkUTF8`・`readText`・`checkStrings` | 構造体・ポインタ・map のキーと値・slice を全部たどる。先頭の 40 バイトの切り出しは誤りの文だけに使う | 穴なし。BOM の照らし方の食い違いは B47 |

### serve の起動と終了と heavyRead（やり方 4）

- 起動: migration の未適用を見てから、受け付ける前に Warm（接続を持ったまま全プロジェクトを導くが、まだ受けていないので書き込みを待たせない）。温めの間の要求は無い（Listen は Warm の後）。SIGTERM が Warm の途中に来たときの扱いは N65 (2)
- 終了: SIGTERM → `Drain`（新しい書き込みを 503・走っている書き込みを最大 30 秒）→ 残りの時間で `Shutdown`。重い読む口は書き込みの門を通らないので Drain に数えられず、Shutdown が待つ。枠を待つ要求の context は Shutdown で切れない（N65 (1)）
- timeout: `ReadHeaderTimeout` 10 秒・`ReadTimeout` 60 秒・`WriteTimeout` 120 秒・`IdleTimeout` 120 秒。`WriteTimeout` は要求の context を切らないので、枠を長く待った重い読む口は、応答を書けなくなった後も計算を続ける（N65 (1) と同じ直しで止まる）

## 検証

- [x] HEAD e02d8f31・対象版 d8ed3c54 を確かめ、差が outputs/ だけであることを確かめた。Codex の 7 つの Review の指摘の表（B1〜B43）を読んだ
- [x] 対象版の worktree（スクラッチパッド）で `gofmt -l .`（出力なし）・`go build ./...`・`go vet ./...` が通った。`go test -count=1 ./core` は ok（27.5 秒）
- [x] B47: cmd/issuehub の試験 1 つ（DB あり。`clientFixture`）で再現した
- [x] N63: cmd/issuehub の試験 1 つ（DB あり）と、PostgreSQL への `SELECT` で再現した
- [x] `unpairedSurrogate` と `encoding/json` の比べ（乱数 30 万件・DB なし）
- [x] Plan の照合: 実装計画 3・「番号」・「書き込み」・「操作の口」・検証の前書き。受けの無い 3 件は Plan とコードを開いて確かめた
- [x] 比べ用の worktree は終わった後に消した（足した試験も一緒に消えた）
- [ ] cmd と internal の全体の試験は流していない（依頼どおり。ほかの 2 人が流す）
- [ ] N65 は流していない（コードを読んだだけ）
- [ ] ハードリンクを作れないファイルシステム（FAT・一部の SMB）と Windows での `placeNew` は試していない

## フォローアップ

- [ ] B47: BOM を取り除いた本文で照らす関数を 1 つにし、checkout と push の取り出し直しも同じ読み方にする。再現を試験に足す
- [ ] N63（任意）: token の名前の空白の集合を DB と store でそろえる
- [ ] N64（任意）: Plan の 3 つの文を直す（DELETE・audit の論点・`stop_grace_period` を PR 6 の Plan へ）
- [ ] N65（任意）: 止まるときに重い読む口の待ちを切る・Warm の途中の SIGTERM で受け付けずに終わる

NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。この Review の N63 は R-new29 の N63 と番号が重なる（意味は別）ので、ここでは「R-new31 の N63」のように呼ぶ。
B47 は R-new29 の B47 と同じ穴で、6aa05ab50a7003ce8fe7fb1bb92be08e5c42535e で直した（比べる所の一覧と試験は R-new29-extract-issueflow-code-review の「対応」）。この Review の再現（BOM だけを足したファイルの status → checkout・BOM と編集の push の後の注意と次の checkout）は、`TestWorkdirBOMReadsTheSameEverywhere` の「BOM だけを足した」「BOM と編集」の行が受ける。
R-new31 の N63 は 054d7c4cc8b5bd62110afa9fbd588dd6a4e8c7e5、R-new31 の N65 は c556bfe5fb0c84df5d438438f5bf2ae8a3720bf9（R-new30 の B49 と同じ commit）、試験の無かった台帳の文は bfb80a1769a5ee7dd655bd037e7371a6548daa34 で受けた。
R-new31 の N63・N65 は試験を先に書き、直す前の版で落ちることを確かめてから直した。R-new31 の N64 は起票 I-new-plan-text-write-api-audit-lines と子 Plan への書き足し。

### R-new31 の N63（token の名前の検査が DB の制約と食い違う）

- **直し**: DB の制約（`~ '^[^/\s]+/[^/\s]+$'`）を正にし、store の検査を同じか狭くした。`twoPart` が `<前>/<後>`（どちらも空でなく `/` を含まない）を確かめ、Unicode の空白（`unicode.IsSpace`。`\v`・`\f`・全角の空白・U+2028・U+2029・U+1680・U+200A に加えて、DB の `\s` が含まない NBSP・U+0085 も弾く）と、DB に渡せない UTF-8 でない並び・NUL を 422 で断る。同じ形の制約を持つプロジェクトの `--repo` も同じ関数にした（同じ食い違いがあった）
- **試験**: `TestTokenNameCheckIsNoWiderThanDB`。名前ごとに、token の作成と `--repo` の検査の結果、弾いたものは 422 で「token の名前は」の案内、通したものは DB の `SELECT $1 ~ '^[^/\s]+/[^/\s]+$'` も真であることを見る。直す前の版では DB の生のエラー（SQLSTATE 23514）で落ちた
- **migration と store の検査の組**:

| DB の制約 | store の側 | 結果 |
|---|---|---|
| `projects.id ~ '^[a-z0-9][a-z0-9-]{0,62}$'` | `projectIDRe`（同じ式。ASCII の範囲だけなので Go と PostgreSQL で同じ集合） | 同じ |
| `projects.forge IN ('gitea','github')`・`(forge IS NULL) = (repo IS NULL)` | `ProjectSpec.validate` の switch | 同じ |
| `projects.repo ~ '^[^/\s]+/[^/\s]+$'` | `validate` の正規表現（Go の `\s`） | 食い違っていた → `twoPart` で直した |
| `api_tokens.name`（同じ式） | `tokenNameRe` | 食い違っていた → `twoPart` で直した |
| `api_tokens.scope IN ('read','write')` | `CreateToken` の検査 | 同じ |
| `api_tokens.hash`・`record_revisions.sha256`・`op_results.fingerprint` の `^[0-9a-f]{64}$` | SHA-256 の 16 進を store が作る | 入力を受けない |
| `records.kind`・`number_counters.prefix`・`records.human_state`・`changesets.channel`・導出の表の `section`・`mark` | 型付きの定数と導出から作る（利用者の文字列を入れない） | 入力を受けない |
| `version`・`revision`・`next`・`number`・`history_floor`・`deleted_version` の下限 | store が数える | 入力を受けない |
| `users.forge`・`user_id > 0`・`user_grants.scope` | store はまだ書かない（ログインの口は後の PR） | 対象なし |

### R-new31 の N64（Plan の文で受けの無い 3 つ）

P-0001 の本文は変えない。DELETE の口の記載と audit list の論点の記載は、起票 I-new-plan-text-write-api-audit-lines（次に P-0001 の本文を変えるときに直す）。compose の `stop_grace_period: 35s` は、計画レビューの前の子 Plan [P-new-issuehub-deploy-backup](../plans/P-new-issuehub-deploy-backup.md) の「image と置き場」に理由と一緒に書き足し、その判断ログに 1 行足した（P-0001 の文を PR 6 の Plan を指す形にするのも同じ起票）。

### R-new31 の N65（止まるときの重い読む口の枠・温めの間の SIGTERM）

- **直し (1)**: `Drain` が止まる印（チャネル）を閉じ、重い読む口の順番を取る `takeHeavy`（`heavyRead` と `ReviewKit` の最後の手が使う）は、待つ間に印が閉じたら 503（`shutting_down`）でやめる。止まった後に来た要求も待たずに 503。走っている計算と書き込みは今までどおり最後まで流す。BaseContext で要求の context を切る形にしなかったのは、Drain が待つ書き込みまで切れるため。503 を返しうる読む口（`GET .../records`（`kind=review`）・`line`・`kit`・`backlog`・`turn`・`audit`・`export`）の OpenAPI に 503 を足した
- **直し (2)**: serve は温め（`serveWarm`）の後に止める指示が来ていれば、受け付けを始めずに（Listen せずに）終了コード 0 で止まる
- **試験**: `TestHeavyReadWaitStopsOnDrain`（接続 2 本・枠 1 本で計算を止め、順番を待つ `Turn` と止まった後の `Backlog` が 503 `shutting_down`、計算していた呼び出しは最後まで流れる）。直す前の版では待つ要求が上限の 3 秒まで待って deadline exceeded で落ちた。`TestServeSigtermWhileWarming`（子のプロセスの serve の温めを継ぎ目で止めて SIGTERM を送り、終了コード 0 で、起動のログ（`issuehub を起動した`）が出ないこと）。直す前の版（継ぎ目だけを足した）では「温められなかった」の後に起動して落ちた。`TestShuttingDownMatchesOpenAPI`（Drain の後の 7 つの読む口が 503 で、定義にあり、本文が定義のスキーマに合う）。既存の `TestServeSigterm` も通る
- **子 Plan**: 止まるときの 503 と 30 秒の待ちは、P-new-issuehub-deploy-backup に書き足した `stop_grace_period` の理由に入れた

### 実装はあるが試験が無い文（「番号」の節）

`TestLedgerCreateAndMissingLedger`（台帳の無いプロジェクトで V の行を変えると 404・ID を書かずに作る台帳は ID が V で slug が `verification-ledger`・2 つ目は 409 `duplicate_id`・作った台帳の行は変えられる）。実装は前からあり、試験は足した時点で通った
