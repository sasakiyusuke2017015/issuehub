# /issue-sync — 進捗表の照合と同期

Plan の進捗表（`## 進捗`）と実態（Gitea の PR・期限・`保留` のトリガー・検証台帳）のずれと、確認待ちの課題（フローの `## 実施の対応` の `行` が空の `#<PR>` の行で、その PR がマージ済み）を**毎回同じ手順**で検出し、`outputs/audits/` にレポートを出し、承認のうえで進捗表・台帳・生成物を更新する docs PR を出す。

- 規約: [`.claude/rules/plan-review-workflow.md`](../rules/plan-review-workflow.md) の「進捗表とステータスの導出」
- 実行タイミング: **マイルストーン毎**（棚卸し）と、**コードの PR がマージされた後**。複数のマージをまとめて 1 回・1 本の docs PR で同期してよい（1 マージ = 1 docs PR にしない）
- ステータスは手で付けない。この手順で直すのは進捗表の**行**で、Plan 全体の値は生成 script が導出する

## 手順

### 1. 検査（読み取りだけ）

```powershell
pnpm issueflow check
pnpm issueflow audit
```

CI / CD の所要時間を比べる script を持つリポジトリ（ai-education は `pnpm ci:timing --since <日付>`。PR CI / Deploy の成功 run の中央値を境の日付の前後で並べ、`--steps pr-ci.yml` で step ごとも出す）では、速さに効く変更（CD の工程・CI の step・Node / TypeScript の版）を含む棚卸しでその表も並べ、その変更の Plan の検証行（または判断ログ）に写す。片側の本数が足りなければ次の棚卸しに回す（1 回の run は runner の混み具合でぶれるので、中央値がそろうまで判定しない）。読むだけで何も書かない。

前者は repo の中の整合（進捗表の書式・生成物のずれ）。後者は照合先の API（`issueflow.config.json` の `forge`。PAT は tea config から読む）で PR の実態を引き、次を報告する:

| 種別 | 意味 | 決着のしかた |
|---|---|---|
| `drift` | `マージ待ち` なのにマージ済み / `マージ済み` なのに未マージ / PR が close で未マージ | 行の状態を実態に合わせる（close は `廃止（理由）` か `統合`（行き先の子 Plan の `## 系譜` に `分岐元` を書く）） |
| `pr-missing` | 参照の PR 番号が Gitea に無い | 番号を直す |
| `overdue` | 検証行（台帳の行）の期限を過ぎて `未` のまま | **必ず決着**: `済み`（実施記録）/ `未` + 新しい期限 / `スキップ（理由）` |
| `trigger-reached` | `保留` の待ち先（PR がマージ・Plan のコード行が全終端・台帳が `済み`・同じ Plan の `行 <ID>` が終端）が到達 | 期限を付けて `未` に進める |
| `trigger-gone` | `保留` の待ち先が close / 撤回 / 🔗 / 台帳がスキップ | `未` + 期限 か `スキップ（理由）` |
| `long-hold` | `保留` が 90 日を超えた | 待つ理由を確かめ、続けるなら判断ログに 1 行 |
| `merge-rechain` | `統合` の先の Plan が自前のコード行を持たず、別の Plan に転送している（🔗 のヘッダ、またはコード行がすべて `統合`） | 参照を最終の統合先に付け替える |
| `ledger-candidate` | 台帳に無い同じ文言の検証行が 2 本以上の Plan にある | 台帳に 1 件足し、各 Plan の行を ID 参照に置き換える |
| `issue-unconfirmed` | フローの `#<PR>` の行の `行` が空（確認待ち）で、その PR がマージ済み（報告はフローと PR ごと） | 行が扱う条件を確かめたら、その行の `行` を `<日付> <誰が>確認` にする（棚のフローか起票のページの確認の欄で保存してもよい）。確かめられなければ起票を `やらない`（理由は起票の本文に書けば残る） |

### 2. 案を作る

報告の行ごとに、Plan 本文と Gitea を読んで新しい状態の案を作り、`outputs/audits/A-new-plan-progress.md`（仮の名前。番号は push の直前に `pnpm issueflow assign` が振る）に書く。**変更と要決裁の行を先に**並べ、共有する検証は台帳の行単位で承認を求める。

必須セクション: ヘッダ表（実施日時 / 基準ブランチの SHA / 検査した Plan 数 / 報告数）・報告種別ごとの表（Plan / 行 / 今の値 / 案 / 根拠）・台帳の更新案・決裁が要る行。

### 3. 反映（承認後）

1. Plan の進捗表と `outputs/verification-ledger.md` の行を直す（`済み` には実施記録を書く）
2. `pnpm issueflow sync` でヘッダの `ステータス` 行とフロー・起票の `状態` を生成し、`pnpm issueflow check --draft` が緑になることを確かめる
3. 1 本のブランチにまとめて commit → push の直前に `git fetch origin` → `pnpm issueflow assign`（番号を振り、既定の check まで流す）→ commit → push → PR（commit / push / PR は都度確認）。
   番号を振ったら間を空けずに push し、push の直後と `WIP:` を外す直前に重なりを確かめる（`plan-review-workflow.md` の「番号の衝突」）

### 4. してはいけないこと

- ステータスを手で書く（ヘッダの `ステータス` 行は ❌ 撤回 / 🔗 親 Plan に統合 以外は生成物）
- 期限超過の行をレポートに載せたまま放置する（このコマンドの実行で必ず決着させる）
- `issueflow audit` を CI に足す（PAT を runner に持ち込まない）
