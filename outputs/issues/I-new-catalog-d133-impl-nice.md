# I-new-catalog-d133-impl-nice: 値の変わらない操作（D133）の実装で満たす細部 4 件（空の records を送り直す試験の応答・ng-issue の受け方・kits add の使い方の表示・保存した応答の版と改訂の説明）

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-24 00:33 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | Claude Code の計画レビュー（R-new10-agent-catalog-plan-review・APPROVE）の NICE-TO-HAVE N1〜N3 と、Codex の計画レビュー（R-new11-agent-catalog-plan-review・APPROVE）の N2 のうちコードで合わせる所。本文を変えずに、PR 1b の D133 の実装と試験で満たす |

P-0005 の「値の変わらない操作」を PR 1b で実装するときに、一緒に満たす。

1. **空の `records` を送り直す試験の応答**（N1）: 自動テストの「`kit-add`・`kit-remove`・`tool-delete` の空の `records` の応答は送り直す」は、応答の `revisions` に対象の ID を入れて試す。`revisions` の無い応答で試すと、「`revisions` に対象があれば受ける」を全部の操作に広げた実装も通る。4 つの操作（`tool-state`・`tool-scope`・`kit-pin`・`kit-value`）の側は、`revisions` の欄が無い応答と、別の ID だけの応答の 2 つで、送り直すことを見る
2. **`ng-issue` の受け方**（N2）: 「空の `records` を受けるのはこの 4 つの操作だけ」は、道具と構成の 7 つの操作の中の話。P-0001 の `ng-issue` の起票済みの応答（空の `records`。`cmd/issuehub/write.go` の `reusable`）は、今のまま受ける（`TestCheckResultAcceptsServerShapes` が見ている）。次に P-0005 の本文を直すときに、「7 つの操作のうち」と書き足す
3. **`kits add` の使い方の表示**（N3）: `issuehub` の一覧の `kits add` は、改訂を付けたときだけ `--generation` を付けられると読める。コマンドの表（`[<改訂>] [--generation <読んだ世代>]`）と、改訂なしでも世代を受ける実装に合わせる。`tools history`・`kits remove`・`kits value` の表示と一緒に直す
4. **保存した応答の版と改訂の説明**（Codex 16 回目の N2）: 値の変わらない操作の応答の `version` と `revisions` は、初めに判定したときの値。`opId` の送り直しでは保存した値を返すので、間にほかの書き込みが入れば今の先頭ではない。OpenAPI の説明にそう書き、コマンドの表示は応答に入っている改訂として出す

## 対応

- 2026-12-24 実装者（Claude Code）: 4 件とも PR 1b の D133 の実装で満たした（e50689e4）。残りは無い
  - 1: `TestWriteRejectsSuccessNotForTheRequest`（`cmd/issuehub/write_test.go`）に、`revisions` に対象の ID を入れた `kit-add`・`kit-remove`・`tool-delete` の空の `records` と、4 つの操作の `revisions` の無い応答・別の ID だけの応答を足した。「`revisions` に対象があれば受ける」を全部の操作に広げた写しと、`revisions` の欄があるかだけを見る写しで、落ちることを確かめた
  - 2: `ng-issue` の受け方は変えていない（`TestCheckResultAcceptsServerShapes`）。P-0005 の字面（「7 つの操作のうち」）は I-new-catalog-d133-review-nice の 5
  - 3: `cmd/issuehub/main.go` の `tools history`・`kits add`・`kits remove`・`kits value` の表示をコマンドの表に合わせた
  - 4: `internal/api/openapi.json` の操作の口と `WriteResult` の説明。コマンドの表示は「版 N: 変わらなかった (送った値はこの版の値と同じ…)」と応答の改訂
