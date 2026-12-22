# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（Claude Code・R-new33 の取り込みの後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-plan-review-18322f63 |
| 作成日時 | 2026-12-22 18:52 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `docs/agent-catalog` |
| 対象版 | 18322f63d7ebe2303c3269a1165e14d981ddc4bd |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |
| 派生先 | I-new-catalog-verify2-result | 生成 |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 対象版 `18322f63`。R-new33 の B1〜B3 は、人の決定 D90 = b（検証 2・4 を使い捨ての worktree で流す）で閉じた。BLOCKER は無い |
| Plan 判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 2 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 判断ログの D90 の 2 行・進捗表（Codex 9 → D90 で直した）・系譜の R-new33・R-new33 の「## 対応」・I-new-catalog-review32-nice の役目の終わりを照合した |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | 検証 2 の 1 行目 [Plan L509](../plans/P-new-agent-catalog.md#L509)（前置き L497） | 検証 4 の行（L537）は「`$AI7` から使い捨ての worktree を作り（…の 1）」と作る手順から始まるが、検証 2 の 1 行目は `kits render … --dir <使い捨ての worktree>` から始まり、作る手順（1。無いことの確かめと、作った直後の HEAD と `--ignored` 付きの `git status` の確かめ）への参照が前置きの「で行う」だけになっている。作る手順を飛ばしても安全は崩れない（無いパスへの render は人のファイルに触れない）が、読み手によっては前の手順の結果から流せない | 1 行目の先頭に「`$IH` から使い捨ての worktree を作り（検証 1 の前置きの「使い捨ての worktree」の 1）、」を足して検証 4 と揃える |
| [NICE-TO-HAVE] N2 | 使い捨ての worktree の 1 [Plan L476](../plans/P-new-agent-catalog.md#L476) | 「どの作業ツリーの中でもない」パスを選ぶことは書いてあるが、確かめるコマンドが無い（`test ! -e` が確かめるのは無いことだけ）。本体の中（例 `/home/sdt_op/issuehub/verify2`）を選ぶと、本体に未追跡のディレクトリを作ることになり「本体に書き込まない」に当たる。消すときは `worktree remove` で中だけが消えるので人のファイルは失われない | 1 に「使い捨てのパスの親で `git -C <親> rev-parse --is-inside-work-tree` が true を返さないこと」を確かめる 1 句を足す |

## 妥当性レビュー

| 前回の指摘 | 対象版での確認 |
|---|---|
| R-new33 B1（`git rm` が pathspec を展開して照らしていないファイルを消す） | 置き換えは使い捨ての worktree の中で `rm -r -- <使い捨てのパス>/<置き換えのパス>` で消し、git の pathspec を通さない（L477）。消える追跡パスの `ls-tree` と、検証 2 の「残す」の `git rm` は `--literal-pathspecs` 付き（L477・L511・L533）。中は基準の commit と検証の書いたものだけなので、消し過ぎても人のファイルは失われず、差分の期待（3）で見つかる。置き換えのパスは、親が symlink なら設計のパスの検査（L254・L295）で置き換えでない「止まる」になるので、`rm -r` がパスの外へ辿ることも無い。閉じた |
| R-new33 B2（基準の commit に無い空のディレクトリを消す） | 使い捨ての worktree は作った直後に `--ignored` 付きの `git status` が空で HEAD が基準の commit であることを確かめる（L476）。人が作った空のディレクトリは中に無く、人の作業ツリーでは何も消さない（L474）。閉じた |
| R-new33 B3（片付けの後に `git restore` で人の変更を上書きする） | 戻す手順は無くなり、消した後に止まったら中を戻さずに worktree ごと消して作り直す（L479）。使い捨ての worktree には人の作業を置かない（L474）。閉じた |

- **作り方と消し方が人の場所に触れないか**: 作るのは `test ! -e` で無いことを確かめたパスだけで、あれば消さず使わず別の名前にする。git の `worktree add` も空でないパスには作らない（空のディレクトリには作るが、人のファイルは無い）。消すのは `worktree list --porcelain` に出たパスだけで、`git worktree remove --force` は登録した worktree にしか効かず、本体・人の worktree・ほかのディレクトリは消さない（L480）。作った後に人の作業を置かないので `--force` で捨てるのは検証のものだけ。`git -C <リポジトリ>` で書くのは共通の `.git/worktrees` だけで、本体と ai_edu 本体の checkout は変えない（ai_edu の git-workflow.md の「各セッションは自分の worktree を作る」の `git -C <本体> worktree add` と同じ形）。手元の issuehub・ai_edu には `core.hooksPath` も `post-checkout` のフックも無く、作った直後の `status --ignored` が空になる前提と合う。パスの選び方の確かめだけが弱い（N2）
- **検証 2・3・4 の順**: 検証 2 は 作る（N1）→ 1 行目の render → 2 行目で置き換えを消して流し直し（消した後に構成か採否を直すなら 4 で作り直す）→ 3 で差分を照らす → 3 行目で「残す」を `--literal-pathspecs` の `git rm` → 4 行目で detached のまま commit して Claude Code を起動 → 5 行目の `kits propose`。検証 3 の前置きが同じ worktree で `kits status` と `refactor-cleaner` の `kits propose` を流してから 5 で消し、検証 3 の本体（ブラウザ）は worktree を使わない。5 の「検証 2 は検証 3 の前置きの `kits propose` の後」と食い違わない。検証 4 は 1 で作る → render → 2 で消して流し直す（止まれば手順 3 か 4 に戻り 4 で作り直す）→ 3 で照らす → `switch -c` と commit → 5 で消す（ブランチと commit は残る）。手順 6 の「今」を「作ったばかりの使い捨ての worktree と同じ `$AI7` の中身」にしたので、置き換えの一覧と止まった一覧を照らす前提も合う
- **消した手順の参照**: `片付け方`・`git rm -r`・`rmdir`・`git restore`・`restore --source`・`status --ignored` の照合・`ls-tree` の照合・「worktree を切った」を本文・コマンドの表・PR 1〜5 の試験・検証 0〜4・リスク表で探した。残るのは判断ログ（L625・L626・L629 の経緯）だけで、`ls-tree` は消える追跡パスを並べる用途（L477・L533）、`--ignored` は作った直後の確かめ（L476）、`git rm` は `--literal-pathspecs` 付きの「残す」の削除（L511）だけ。リスク表の行（L551）も使い捨ての worktree に替わっている
- **書き出し本体の決まり（D84・D88）**: 対象版の差分は Plan の L57（系譜）・L473〜480・L497〜537（検証 2〜4）・L551（リスク）・判断ログ・進捗表だけで、設計の節（書き出しの 3 つの組の表・パスの検査・当てる順・止まった一覧）と PR 1〜5 の試験は変わっていない
- **D90 の本文の閉じ方**: 判断ログの D90 の 2 行・R-new33 の「## 対応」・Plan の本文が同じ 5 つの手順を指す。I-new-catalog-review32-nice の役目の終わりは、片付け方の 4 の戻り方が消えたことと合う（状態の欄を `未着手` のまま本文に書く形は、ほかの役目を終えた起票と同じ）

## 過去事例からの教訓

- R-new27（D84）・R-new29（D88）・R-new33（D90）は、どれも人のファイルを消す・上書きする操作に守りの規則を足すたびに、規則の照らす範囲と実際に消す範囲がずれて差し戻された。D90 は危ない操作そのものを人の場所から外したので、照らす範囲と消す範囲のずれが起きる場所が無くなった。今後も、検証の手順に消す・戻す操作が要るときは、まず使い捨ての場所で行えるかを先に考える
- 使い捨ての場所の作り方は「無いことを確かめる」だけでなく「どこの中にあるか」も確かめないと、別の規則（本体に書き込まない）に当たりうる（N2）

## 検証

- [x] 読む前に `git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD` が `18322f63d7ebe2303c3269a1165e14d981ddc4bd` であることを確かめた（作業ツリーは clean）
- [x] `git show 18322f63` の差分（Plan・R-new33・I-new-catalog-review32-nice）を読み、Plan の検証 0〜4・リスク表を対象版で通して読んだ
- [x] 消した手順の語（`片付け方`・`git rm`・`rmdir`・`git restore`・`--ignored`・`ls-tree`・`worktree を切`・`から切った`）を Plan 全体で grep し、判断ログの外に古い参照が無いことを確かめた
- [x] 設計のパスの検査（親の symlink で止まる）を読み、`rm -r` が worktree の外へ辿らないことを確かめた
- [x] 手元の issuehub と ai_edu に `core.hooksPath` と git のフックが無いこと、issuehub の worktree の一覧を読み取りで確かめた
- [ ] `git worktree add --detach`・`rm -r`・`worktree remove --force` の実行による再現は行っていない（読むだけの依頼）

## フォローアップ

- [ ] N1・N2 を見送るなら、取り込む側が起票し、Plan の判断ログと「## 対応」に起票の ID を書く
- [ ] Codex の計画レビュー 10 回目（マージ前の別の製品の APPROVE）を取る

verdict: APPROVE

## 対応

APPROVE（BLOCKER 0・NICE-TO-HAVE 2）。APPROVE の後に本文を変えると計画レビューを取り直すので、N1（検証 2 の 1 行目を使い捨ての worktree を作る所から始める）と N2（パスがどの作業ツリーの中でもないことの確かめ）は本文を直さずに見送り、I-new-catalog-review34-nice に起票した。Plan の判断ログに書いた。次は Codex の計画レビュー 10 回目。
