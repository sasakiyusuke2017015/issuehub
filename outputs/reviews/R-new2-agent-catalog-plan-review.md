# Review: 道具の棚（P-0005）の計画レビュー（Claude Code・R-new-agent-catalog-plan-review の取り込みの後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-plan-review-8c5b8fe2 |
| 作成日時 | 2026-12-23 10:03 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1a` |
| 対象版 | 8c5b8fe2ccc1dc5fa6b0586aac36f62e83476da0 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 対象版は `8c5b8fe2`。前の回の B1・B2・N1〜N3 は本文で直っていて、D115・D116 の取り込みとも食い違わない。PR 1a の試験は main の今の口（`submit_changeset` の REST と MCP・`records checkout|push`・`projects export`）で流せる形になった。残ったのは文の食い違い 1 件と、書き足すとよい所 1 件（どちらも NICE-TO-HAVE） |
| Plan 判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 2 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 判断ログの 2026-12-23 の取り込みの行、進捗表（計画の行に Claude Code 27 を足した・PR 1a と PR 1b の内容）、系譜のレビュー行、I-new-catalog-restore-generation-test の追記を照らした |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | 「汎用の書く口も版と世代を必須にする」 [Plan L395](../plans/P-0005-agent-catalog.md#L395)・[L396](../plans/P-0005-agent-catalog.md#L396) | 前の回の N1 の直しで、L396 に「`base_required` の判定を、P-0001 の書き込みの 2 の世代の照らしより先に置く」が足された。一方、L395 には「判定は書き込みの検査の中で行い、口ごとに書かない（人の門と同じ）」が残っている。P-0001 の「書き込み」では、「検査」は 6 の段（「検査する（「検査」）。落ちたら戻して 422」）で、世代の照らし（2）と `base_conflict`（3）より後にある。main の `writeTx` も同じ順で、世代の照らしはモデルを読む前にある。L395 を読んで 6 の段に置くと、`base` なしで古い `baseGeneration` だけを付けた要求は 409 `generation_mismatch` になる。PR 1a の試験（L441 の「`base` が無く今と違う `baseGeneration` だけを付けたときも」422）とも、L396 の順とも合わない。返す順と試験は明示されているので実装の答えは 1 つに決まり、どの順でも何も入らないので安全は崩れない | L395 の「判定は書き込みの検査の中で行い」を、「判定は P-0001 の書き込みの 2 の中（権限を確かめ直した後・世代の照らしの前）で、変更の種類と今の記録から行い」に直す。「口ごとに書かない」はそのまま残す。人の門は 6 の検査の中のままなので、「（人の門と同じ）」は「口ごとに書かない」にだけ掛かるように書く |
| [NICE-TO-HAVE] N2 | PR 1a の前置き [Plan L439](../plans/P-0005-agent-catalog.md#L439) | PR 1a では、人の主体の成功を「store の書き込みに人の主体を渡す試験」で見る。ところが main の書き手（`internal/store/admin.go` の `Principal`）は token だけを表す。書き込みの 2 の確かめ直し（`Principal.recheck`）も、`api_tokens` を `TokenID` で引き、無ければ 401 を返す。このため PR 1a では、人の主体の種類を `Principal` に足すことに加えて、確かめ直しで人の主体をどう扱うかを決める必要がある。決めるのは、token を引かないこと・`grant` の確かめ（L178。`users grant` は PR 1b）は PR 1b で足すこと・PR 1a のどの口も人の主体を作れないこと。Plan には「PR 1a の口から届く主体は素の token だけ」とだけあり、確かめ直しの扱いは書かれていない。実装の判断で決まり、安全は崩れない（口から届かない） | L439 に 1 文足す。「PR 1a の人の主体は store の中の値で、API・MCP・コマンドのどれからも作れない。書き込みの 2 の確かめ直しは、人の主体では token を引かず、`grant` の確かめは PR 1b（`users grant` と `--as`）で足す」 |

## 妥当性レビュー

`git log --oneline 5296b200..8c5b8fe -- outputs/plans/P-0005-agent-catalog.md` のうち、本文を変えたのは `f88ad8a`（D115・D116）と `8c5b8fe`（前の回の取り込み）だけ。`git diff f88ad8a 8c5b8fe` の Plan の差分は 9 か所で、系譜のレビュー行、MCP の `update_row` の 1 文、`base_required` の 1 文、PR 1a の範囲・汎用の書く口の段・人の門の段、PR 1b の範囲・世代の段・人の門の段、判断ログの 1 行、進捗表の 3 行にある。I-new-catalog-restore-generation-test の 1 行の追記もある。

### 前の回の指摘が直っているか

| 前の回 | 直し | 確かめた結果 |
|---|---|---|
| B1（`records push` で流せない試験） | `base_required`・`generation_required`・削除・作成の組を REST と MCP の `submit_changeset` だけで試すことにした。`records push` は、前の世代で取り出したものの 409 と、ヘッダの `状態`・`範囲` を書き換えたときの 403 の 2 つに書き分けた（L441・L443）。PR 1b の代理の token の 403 も同じ形にした（L447） | main の `cmdRecordsPush` は、控えの版の最小を `Base` に、控えの世代を `BaseGeneration` にいつも付ける。送る変更は `update` だけで、ファイルが無ければ「消すのは records push ではできない」で止まる。直した後の `records push` の組は、どれもこの口で送れる。前の世代の組は、`drop` の後に書ける token を作り直せば、`writeTx` の世代の照らし（`baseGeneration != p.Generation`）で 409 になる。`records push` は kit でない置き場では送る前に世代を確かめないので、サーバまで届く。直った |
| B2（T と K の置き場が PR 1a と PR 1b の境目で決まっていない） | 置き場 `tools/`・`kits/`（`records checkout|push` と `projects export` の両方）と「`--legacy` は T と K を書かない」を、試験ごと PR 1a に寄せた（L438・L441）。PR 1b の範囲と試験からは外し（L445・L449）、進捗表の 2 行も合わせた（L662・L663） | main では、書き出しの `recordPath`（`internal/store/store.go`）も、取り出しの `recordFilePath`（`cmd/issuehub/files.go`）も、`core.PrefixDirs` を引く。PR 1a で `PrefixDirs` に T と K を足せば、2 つの口が同時に `tools/`・`kits/` に揃う。`--legacy` は `ExportDir` の `legacy` の分岐で T と K を落とせる。取り込み（`internal/parity`）は置き場を `kindByDir` で決めるので、`PrefixDirs` に足しても issueflow の木の読み方は変わらない。直った。ただし、これは D116 の行（L654）が PR 1b に置いた「`export` の T と K」を PR 1a に動かす直しでもある。判断ログの取り込みの行（L655）は「D116 の境目の直し」と書いている。人の決定の中身を動かしたことは、Codex の計画レビューに出すときの人への報告に 1 行入れておくとよい（指摘にはしない。境目の考え方（記録の種類に付くものは 1a）は変えていない） |
| N1（`baseGeneration` だけの要求の順） | 422 `base_required` を返し、判定を世代の照らしより先に置くと書いた（L396）。PR 1a の試験に足した（L441） | 順と試験は D115 の 9 の順に合う。ただし、L395 の「書き込みの検査の中で」と食い違う（今回の N1） |
| N2（`drop` で token と `grant` が消える） | PR 1a は token を（L441）、PR 1b は token と `grant` を（L446）作り直すと書いた。I-new-catalog-restore-generation-test に、戻した DB の token と `grant` の前提を書くと足した | main の `api_tokens` と `user_grants` は、どちらも `projects` から `ON DELETE CASCADE`。直った |
| N3（`update_row` の答え） | 「P-0001 のまま断る。今の main は `row` が記録の種類で断り 422」にした（L388） | main の `wantKind` は 422（`invalid`）を返す。直った |

### D115・D116 が本文に食い違いなく入っているか

- D115 の 1〜10 は、前の回で照らした行（状態の移り方 L238・`採用` の条件 L164・人の門 L190・PR 1b の `--as` の組・操作の口の表・`.issuehub-tmp`・242 バイト・`update_row`・`base_required`・世代の試験の手段）がそのまま残っている。今回の直しはどの項目の中身も変えていない。8 の「404」は今回 422 に直った（D115 の行 L653 の「404」は判断ログの過去の行なので、直さなくてよい）
- D116 の境目は、本文（L438・L439・L445）・表（migration）の L420・P-0001 との関係の L425・リスク表の L563 と L565・進捗表の L662 と L663 で揃っている。「PR 1」（a・b なし）の素の参照は、現状コンテキストの P-0001 の PR の参照（L123）と判断ログの過去の行だけ
- PR 2 の試験（L451・L452）は今回の差分の外で、D115 の 4（`tools accept|reject --as` は PR 2）と D115 の 10（PR 2 は `backups restore` のまま。起票が PR 2 の着手時に決めると受ける）を保っている

### PR 1a の試験は main の今の口で流せるか・1a だけでは試せない試験が残っていないか

- `submit_changeset`（REST・MCP）: `base`・`baseGeneration` を変更のまとまりごとに受ける（MCP の道具の `Fields` にもある）。`update`・`delete`・`create` を送れる。`generation_required` は `write` の入口で 422 になる（`base` があり `baseGeneration` が無いとき）。`generation_mismatch` は `writeTx` の確かめ直しの後で 409 になる。Plan の書き方と合う
- `records checkout|push`: 上の B1・B2 のとおり。取り出しは記録の GET（種類を問わない）で読むので、T と K も取り出せる
- `projects export`・`--legacy`: `ExportDir` の `legacy` の分岐で書き分けられる。API の tar.gz（`ExportTar`）は `--legacy` を持たないので、T と K を含む。設計の L168 と合う
- 人の主体の組: L439 のとおり store の試験で見るので PR 1a で流せる。ただし `Principal.recheck` の扱いが要る（今回の N2）
- migration: `records.kind` の CHECK（`migrations/0001_records.sql` L40）と `number_counters.prefix` の CHECK（L21）に、T・K と `tool`・`kit` を足す。L412・L413 と合う
- 1a に残っていて 1a だけでは試せない試験は無かった。代理の token・`--as`・`users grant`・主体の列・`tool_changed`・`already_in_kit`・`--generation` の省略・`tools history` は、どれも PR 1b にある

## 過去事例からの教訓

- 順を決める直しは、その判定が置かれた段の書き方（「どこで判定するか」）も一緒に直す。前の回の N1 は順だけを足したので、置き場所の文（L395）が古いまま残った（今回の N1）
- 試験の手段を「store に人の主体を渡す」のように口の外へ寄せたときは、その値が store の今の確かめ（`recheck`）を通るかを確かめる（今回の N2）

## 検証 (この Review 自体の)

- [x] `git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD` が `8c5b8fe2ccc1dc5fa6b0586aac36f62e83476da0` であることを確かめた
- [x] `git diff f88ad8a 8c5b8fe`（Plan・I-new-catalog-restore-generation-test）を word-diff で読み、前の回の「対応」と判断ログの 2026-12-23 の行に照らした
- [x] 対象 Plan の設計の節（L128〜L432）・実装計画（L433〜L469）・リスク表・判断ログの 2026-12-23 の 3 行・進捗表を読んだ
- [x] main の口を読んだ: `cmd/issuehub/files.go`（`cmdRecordsCheckout`・`recordFilePath`・`cmdRecordsPush`）、`internal/store/write.go`（`write`・`writeTx` の照らしの順）、`internal/store/export.go`（`snapshot`・`ExportDir` の `legacy`）、`internal/store/store.go`（`recordPath`）、`internal/store/admin.go`（`Principal`・`recheck`）、`internal/store/ops.go`（`wantKind`）、`internal/api/mcp.go`（`base`・`baseGeneration`）、`internal/parity/parity.go`（`kindByDir` と `PrefixDirs`）、`core/lineage.go`（`PrefixDirs`）、`migrations/0001_records.sql`・`0002_writes.sql`
- [x] P-0001 の「書き込み」の 1〜7 の段を読み、「検査」が 6 の段であることを確かめた
- [ ] 試験の組を実際に流しての再現は行っていない（読むだけの依頼）

## フォローアップ

- [ ] N1・N2 を見送るなら、取り込む側が起票し、Plan の判断ログと「## 対応」に起票の ID を書く（APPROVE の後に本文を直すなら計画レビューを取り直す）
- [ ] 人への報告に、B2 の直しで D116 の「`export` の T と K」が PR 1b から PR 1a に動いたことを 1 行入れる

verdict: APPROVE

## 対応

2026-12-23 Claude Code（取り込む側）: N1・N2 は見送り、I-new-catalog-review27-nice に起票した（APPROVE の後に本文を変えると計画レビューを取り直すため。返す答えと試験は Plan が決めていて、安全は崩れない）。PR 1a に着手する前に決める。B2 の直しで `projects export` の T と K が PR 1b から PR 1a に動いたことは、Codex の計画レビューの依頼と人への報告に書く。
