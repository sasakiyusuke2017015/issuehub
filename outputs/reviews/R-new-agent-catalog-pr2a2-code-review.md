# Review: 道具の棚（P-0005）PR 2a-2「小さい直し」のコードレビュー（Claude Code 1 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a2-code-review-31b336ca |
| 作成日時 | 2026-12-29 02:15 JST |
| レビュアー | Claude Code（1 回目） |
| ブランチ | `fix/agent-catalog-pr-2a-2` |
| 対象版 | 31b336ca04fd1135ba422a99ae9222916c9e2fb4 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a-2 |
| 派生先 | I-new-catalog-echoed-fields | 生成 |

## 依頼

```text
あなたは issuehub のコードレビュー役です（Claude Code・実装者とは別のエージェント）。P-0005「道具の棚」の PR 2a-2（小さい直し）をコードレビューし、Review ファイルを 1 つ書いて commit してください。コード・計画の本文は直しません。

## 対象
- worktree: /home/sdt_op/issuehub-agent-catalog（ブランチ fix/agent-catalog-pr-2a-2・未 push）
- 対象版: 31b336ca04fd1135ba422a99ae9222916c9e2fb4（コードの最後の commit は b51fddbf7360c709e51f358255b845b44cce055f。31b336c は HANDOVER.md だけを足した版）
- HEAD: 6cda87974582020a3ee918e26a132cd82ff230b4（対象版からの差は outputs/ だけのはず。作業ツリーが空であることと一緒に最初に確かめる）
- 差分: git -C "/home/sdt_op/issuehub-agent-catalog" diff 5011936231d55a360723f43b6bd2ca259921037c 31b336ca04fd1135ba422a99ae9222916c9e2fb4 -- . ":(exclude)outputs"
- 計画: outputs/plans/P-0005-agent-catalog.md（承認済み。実装計画の PR 2a-2 の項と自動テストの列挙・「重なりの調べ方」「前からある分は断らない」「メッセージと操作の値の秘密」）。計画の妥当性は見ない（計画レビューは Codex 24 回目で APPROVE 済み）。計画と違う作り・計画の抜けで害が出る所は書く

## 何を変えた PR か
1. 道具のファイルのパスと登録の重なりを、全部の組で比べず、名前ごとの木と鍵の表で見つける。断りの文・並び・残りの数は前と同じはず（I-0243）
2. 改訂の候補の検査で、変える前の文書の読みを使い回し、合わせた文書を 1 度で組み立てる（I-0243）
3. プロジェクト tools の候補と版のメッセージと、起票・メモの題名を、秘密らしい文字列で照らして断る（I-0244）。前からあるメッセージはそのまま返す
4. 値の形の誤りの文に、秘密らしい値を写さない（I-0244）
5. 値の途中から切り出す所を読む側にそろえる・フェンスの印を作り直さない・足りない試験（I-0248・I-0249・I-0250・I-0217 の 10・I-new-catalog-pr2a2-test-gaps）
migration は無い。

## 手順
1. .claude/commands/issue-code-review.md・.claude/rules/plan-review-workflow.md（Review の書式）・.claude/rules/agent-orchestration.md・.claude/rules/testing.md を読む。規約の develop は main に、Gitea は GitHub に読み替える。書式は前回の outputs/reviews/R-0383-agent-catalog-pr2a-code-review.md に合わせる。
2. 差分を全部読み、呼び出す側と呼ばれる側もたどる。とくに見る所:
   - 重なりの新しい見つけ方が、前と同じ断りを同じ順・同じ残りの数で出すか。main の比べ方を写した試験の比べる相手と、無作為の入力の作り方が、境目（同じパス・親子・大文字小文字だけ違う・末尾の /・空・とても深い・Unicode の畳み込み）を本当に通るか。自分でも別の作り方の入力で突き合わせる
   - 合わせた文書の組み立てが、改行の種類・CR・末尾の改行の有無・フェンスの長さ・足す/消す/変えるの混ざりで、前と 1 バイトも違わないか
   - 読みの使い回しで、同じ要求の中で文書が変わったとき（候補の作成と更新が混ざる・同じ道具を 2 度変える）に古い読みを使わないか
   - 秘密の照らし: tools に版か候補を書く口の全部（REST・MCP・変更のまとまり・操作の口・管理のコマンド・記録の作成・notes promote・notes rm・予行）で、送った message と題名が照らされ、ほかのプロジェクトでは変わらないか。断りの文・標準エラー・ログに値が出ないか。断る順（権限・世代・opId の再送）に、情報の漏れや、保存済みの結果が取れなくなる害が無いか
   - 誤りの文に値を写さない所で、別の道（包んだ誤り・JSON の誤り・コマンドの標準エラー）から値が出ないか
   - 前からある道具と候補が、この PR の後に変えられなくなる組が無いか
   - 足した試験が、直しを元に戻すと落ちるか（担当は 32 個の写しで確かめたと言っている。全部は繰り返さず、自分で選んだ 6〜10 個で確かめる）
   - OpenAPI・README・コマンドの説明が動きと合うか
3. 試験: 対象版の写し（scratchpad /tmp/claude-1000/s/550776841467/scratchpad/coderev-2a2/ に git archive か git worktree でなくコピーで作る）で、gofmt -l・go build ./...・go vet ./... と、全パッケージの試験（-count=1・DB あり: ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres）を流す。互いに独立したパッケージは分けて同時に流してよいが、PC は 2 コア・メモリ 3.9GB なので同時に 2 本まで。試験は減らさない。自分で書く確かめのプログラムは 1 本 1 分ほどで終わる量にする（足りなければ長くしてよい）。Go は $HOME/sdk/go/bin。
4. 自分が作った DB・プロセス・写しだけを片付ける。コンテナ issuehub-test-pg は止めない・作り直さない。

## レビュー方針
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けする。[BLOCKER] は、セキュリティの穴・ランタイムのバグ・承認済みの計画の要件を満たさない、のどれか。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- この PR で変更されていない既存コードの bad practice は指摘しない。人が決めたこと（D166〜D168）は覆さない。
- 起票済みの残り（I-0238・I-0241・I-new-catalog-echoed-fields・I-new-flow-create-alone-refused・I-new-catalog-kits-new-placeholder・I-new-catalog-import-from-trim-wording など）は重ねて挙げない。
- 指摘ごとに、場所（ファイルと行）・何が起きるか（入力 → 結果）・直し方の案・自分で動かして確かめたか推測かを書く。
- Review file 末尾に verdict（APPROVE / NEEDS WORK / BLOCKED）を 1 行で明示する。

## 書くもの
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new-agent-catalog-pr2a2-code-review.md だけ（R-new2-agent-catalog-pr2a2-code-review.md は Codex の下書きなので触らない）
- 書いた後に pnpm issueflow sync と pnpm issueflow check --draft。outputs/ の中だけを commit する。末尾は Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>。git の書き込みは git -C "/home/sdt_op/issuehub-agent-catalog" と絶対パスを直書きして 1 コマンドずつ。commit の直前に branch --show-current と diff --cached --name-only を確かめる。

## してはいけないこと
push・PR の作成・codex の起動・コードや計画の変更・起票の作成・ほかの worktree と本体（/home/sdt_op/issuehub）と /home/sdt_op/ai_edu への書き込み。token の値や個人の連絡先を出力に書かない（試験に使う偽の値も、報告にはそのまま書かない）。

## 報告
verdict・BLOCKER と NICE の数・指摘ごとの 1〜2 文（平易な言葉で）・試験の本数と結果・元に戻して落ちることを見た数・commit の 40 桁・確かめられなかったこと。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | [BLOCKER] は無い。[NICE-TO-HAVE] 1 件（説明の文） |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない |
| 実装判定 | APPROVE | 5 つの直しは計画どおりで、前の版との違いは計画に書いた分だけ |
| 記録整理 | OK | HANDOVER.md の書き換え（PR 2a-2 の状態・P-0004 の計画レビューが R-0317 で承認済み）は、記録と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Low | [internal/api/openapi.json:429](../../internal/api/openapi.json#L429)・[internal/api/openapi.json:722](../../internal/api/openapi.json#L722)・[internal/api/openapi.json:984](../../internal/api/openapi.json#L984)・[README.md:218](../../README.md#L218) | N1 [NICE-TO-HAVE] メッセージを断る説明が、動きより少し狭い。(1) 候補を作る口の 422 の一覧（429 行）は、`check_failed` を「道具の本文にできない中身」だけと書いていて、`message` の秘密らしい文字列が無い（欄の説明の 984 行にはある）。(2) 断る形を「`-----BEGIN` で始まる行か表のセル」と書いているが、見出しの値も当たる。`message` を `# -----BEGIN X`・`### -----BEGIN X`・`# x: -----BEGIN X` にすると 422 になる。動きは計画どおり（照らし方は道具の本文と同じ）で、直すのは説明だけ。動かして確かめた | (1) 429 行の `check_failed` に「秘密らしい文字列のある message」を足す。(2) 722・984 行と README を「行・見出し・表のセル」にする |

## Plan レビュー

- N/A

## 実装レビュー

分岐元（5011936）の `core` を別の名前のパッケージにして対象版の写しに入れ、同じ入力を両方に渡して結果を並べた。入力の作り方は、足された試験とは別に書いた。

### 1. 重なりの見つけ方

**前と同じ。** 断りの文・並び・残りの数・知らせ・外から読む改訂の順まで比べて、違いは 0。

| 比べたもの | 量 |
|---|---|
| 道具と構成の集まりの検査（`CheckCatalog`） | 2,487 組 |
| 同じ集まりから作った候補の検査（`Next` で読みを使い回す） | 11,940 件 |
| うち断りが出たもの / 残りの数が出たもの | 13,900 / 2,251 |

- 混ぜた形: 同じパス・親と子・末尾の `/`・空の名前・`.` と `..`・200〜400 段のパス・UTF-8 でないバイト・3 つの字が同じになる畳み込み（`ǆ` `ǅ` `Ǆ`、`θ` `ϑ` `ϴ` など）・畳み込みで同じにならない `İ` `ı` `ß` `ss`・消す道具・変えない道具・`廃止` と `採用`・前の改訂を固定した構成・同じ道具が 2 行ある構成・数の書き方だけ違う登録
- `foldKey` は、全部のコードポイントで `strings.EqualFold` と合うことを足された試験が見ている。UTF-8 でないバイトは、両方とも U+FFFD と同じに扱う
- 足された試験の比べる相手（`allPairs`）は、分岐元の `readFiles`・`checkPacks`・`checkPinnedOverlap`・`filesOverlap`・`registrationsOverlap` と同じ順で組を回している

時間（秒。ほかの試験と同時に測った目安。「今」は文書の読みを含む）:

| 形 | 前 | 今 |
|---|---|---|
| 1 つの道具に、重ならない 4,000 / 40,000 ファイル | 3.58 / 測っていない | — / 0.40 |
| 200 個の道具が同じ 500 ファイルを持つ構成 | 8.81 | 1.09 |
| 200 個の道具の、大文字小文字だけ違う 500 ファイルずつの構成 | 12.52 | 1.06 |
| 100 個の道具が同じ 500 ファイルを持つパック | 5.60 | 0.74 |
| 1,000 個の道具が同じ 5 ファイルを持つ構成 | 0.79 | 0.53 |
| 1 段ずつ深くなる 2,000 本のパス（4 MB） | 測っていない | 1.08 |

起票に「残る増え方」と書いてある形（3 つ以上の道具が同じファイルを何本も共有する）でも、測った範囲では前より速い。

### 2. 合わせた文書の組み立て

**前と 1 バイトも違わない。** 候補を 91,767 組作り、採る（48,733 回）・付け替える（72,900 回）・検査の結果・断りの文を並べた。違いは 0。

- 混ぜた形: LF と CRLF と行ごとの混ざり・CR で終わる行（CR が 2 つの行も）・終わりの改行の有無・`~` 3〜6 個のフェンスを含む本文・節の順の入れ替え・節が無い・節が空・ファイルの塊の間に空行が無い・全部消す・足すと消すと変えるの混ざり・先頭の BOM
- 後ろの 2 回（種 7・11）は、最新の文書を字のまま壊した形（行を消す・途中で切る・余りのフェンス）も混ぜた。組み立てられない断り 766 件の文も同じ
- 書き換えの並べ替えは安定でない `slices.SortFunc` に替わったが、始まりの行が同じ書き換えは 2 つできない（節と節の間には見出しの行があり、ファイルを足す所は最後のファイルの後ろ）

### 3. 読みの使い回し

**古い読みを使う組は無い。** 使い回すのは `proposalWriter.docs`（1 つの要求の中で、今の記録から 1 度だけ作る）の文書だけ。候補を作る・直す・付け替える操作は道具の本文を変えず、採る操作は変更を返した後に、別に作る文書（`writer.checkCatalog`）で検査する。変更のまとまりは、同じ記録を 2 度変える要求を先に断る。要求をまたいで持ち越すものは無い。検査は読んだ道具を書き換えない。

### 4. 秘密の照らし

**照らす口の漏れは無い。** 版を書く所（`INSERT INTO changesets`）は `write` と `projects import` の 2 つだけで、送られた字が入るのは `Submit` を通る口・起票とメモの題名・候補の `message` だけ。どれも `checkSentText` を通る。`--as` の口と `notes promote`・`notes rm`・`records push` も同じ関数に着く。

| 見たもの | 結果 |
|---|---|
| REST と MCP の書く口の全部へ、秘密らしい字を本番と予行で送り（596 回）、DB の 27 の表の全部の列を探す | token の形は 0 行。鍵の形は、メモ `# T-0001: -----BEGIN X` の題名だけが残る（題名 `T-0001: -----BEGIN X` は鍵の形で始まらないので、計画どおり通る） |
| 応答とサーバのログ | 値は無い。500 も無い |
| 断る順 | token の権限（403）→ 要求の形 → 照らし → 世代・保存済みの結果・凍結。読むだけの token に、送った字の当否は返らない。`opId` の送り直しを保存済みの結果より先に断るのは、計画に書いてある |
| ほかのプロジェクト | メッセージも `slug` の誤りの文も変わらない（足された試験で見ている） |

### 5. 誤りの文

一覧の欄（状態・範囲・値の名前と値・道具の ID・`slug`・`kits new` の入れ先）は、値を写す所の全部で `HideSecret` を通る。JSON の型の誤り（改訂に字・`message` に配列など 8 通り。REST と MCP）も値を写さない。操作の口が文書に入れた後の誤り（`setRowCell`・`editCatalogRow`）も、送った値を写さない。

参考（指摘ではない）: I-new-catalog-echoed-fields の表に無い欄が、コマンドに 2 つある。どちらも main からある動きで、要求は送らない。

- `notes rm tools <N- で始まらない字>`: 「… はメモの ID でない」に字が出る（動かして確かめた）
- `kits add <K> <T> <改訂>` と `kits pin` の改訂: 番号でない字が誤りの文に出る（`kits add` は動かして確かめた。`kits pin` は同じ `kitToolArgs` を通ることをコードで読んだ）

### 6. 切り出しを狭めたこと

**読む側が値として読むのに照らさない欄は無い。** 秘密らしい値をまき散らした道具と構成の文書 56,155 件で、読む側（`ParseTool`・`ParseKit`・`ParseLineage`・範囲の限定先）が返す値の全部と、照らしの結果を並べた。

| 見たもの | 件数 |
|---|---|
| 読んだ値に秘密の形があるのに、断らない文書 | 0（秘密の形を読んだ文書 43,234 件のうち） |
| 前は通って今断る文書 | 0 |
| 前は断って今通る文書 | 2,132。どれも、読んだ値に秘密の形は無い |
| 同じ本文の更新で、前は通って今断る文書 | 0（前からある道具が変えられなくなる組は無い） |

照らしだけの時間は、空行 4 MB で 4.56 → 0.99 秒、表の行 4 MB で 0.57 → 0.15 秒。

### 7. 足された試験

計画の PR 2a-2 の自動テストの列挙と 1 つずつ突き合わせ、抜けは無かった。消したものを否定で固定する試験も無い（分岐元の比べ方は、今の決まりの全部の組の比べとして持っている）。

直しを 1 か所ずつ戻すか壊した写し 16 個で、全部、足された試験が落ちた。

| 壊した所 | 落ちた試験 |
|---|---|
| 最初に重なるファイルを選ばない・残りの数を足さない・変えない道具どうしも比べる | `TestOverlapsMatchAllPairs` |
| 尽きたパスどうしを 1 つにまとめる・畳み込みを小文字化にする | `TestOverlapsInMatchesPairs`・`TestOverlapsMatchAllPairs` |
| 終わりの行が消えるときの改行のそろえを外す | `TestLineDocReplaceMatchesOneByOne` |
| 範囲の切り出しをやめる | `TestCatalogSecretsInReadValues` ほか 2 本 |
| フェンスの印を作り直す | `TestSecretCheckAllocation` |
| 読みを使い回さない | `TestProposalChecksReadTheToolOnce` |
| 変更のまとまりの `message`・候補の `message`・メモの題名を照らさない・ほかのプロジェクトも照らす | `TestSecretMessages` |
| 照らしを世代と保存済みの結果の後ろに移す | `TestSecretMessageOrder` |
| 誤りの文の値を行ごとに照らさない・`slug` を隠さない | `TestSecretValuesInReasons` |

## 運用 / インフラ影響

- 無し。migration・表・env・compose は変わらない
- 互換に響くのはプロジェクト `tools` だけで、計画に書いた分のとおり

## 検証

- [x] 対象版と HEAD の差が `outputs/` だけ・作業ツリーが空
- [x] 対象版の写しで `gofmt -l` が空・`go build ./...`・`go vet ./...`・`git diff --check`（`outputs/` を除く）
- [x] 全パッケージの試験（DB あり・`-count=1`）: 最上位 629 本が成功・失敗 0・飛ばし 3
- [x] 分岐元との突き合わせ 3 種・DB の全部の表の走査・時間・壊した写し 16 個（上の 1〜7）
- [ ] 飛ばした試験: ai_edu の clone が要る `TestBacklogMatchesIssueflowOnAIEdu`・`TestIssueCreateWithin3sOnAIEdu`（もう 1 本の `TestServeSigtermChild` は、ほかの試験が子プロセスとして使うもの）
- [ ] 時間は、ほかの試験や確かめと同時に測った 1 回の値（比べる目安。単独では測っていない）
- [ ] README の「道具の棚」のコマンドは変わっていないので、流し直していない
- [ ] 本物の GitHub の API・Windows では流していない
- [ ] `scripts/test-history-audit.mjs` はこのリポジトリに無いので、足された試験を目で見た

## フォローアップ

- [ ] N1 を直すか、見送って起票する
- [ ] 参考の 2 つの欄を I-new-catalog-echoed-fields の表に足すか決める

## 対応

2026-12-29 Claude Code（実装者）: N1 は直した（412f275。README.md と openapi.json の説明だけで、動きと試験は変えていない）。Codex のコードレビュー 1 回目の対象版は 412f275e9dbda3babf7ff53b38cdaf8a1538c29f になる。

- N1 の (1): 候補を作る口の 422 の一覧の `check_failed` に、`message` の秘密らしい文字列を足した
- N1 の (2): 版と候補の `message` の説明と README を「`-----BEGIN` で始まる行・見出し・表のセル」にした。`# x: -----BEGIN X` のように、`#` の見出しは `:` の後ろの値も当たるので、それも書いた。直す前に、断る形と断らない形を写しで確かめた（`## x: -----BEGIN X` と、行の途中・箇条書きの中は断らない）。同じ言い回しは、コマンドの説明とほかの OpenAPI の文には無い
- 参考の 2 つ（`notes rm` のメモの ID・`kits add` と `kits pin` の改訂）は、コードで確かめて [I-new-catalog-echoed-fields](../issues/I-new-catalog-echoed-fields.md) の表に足した

verdict: APPROVE
