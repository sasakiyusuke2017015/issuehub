# I-new-catalog-snapshot: 写し（export と restore-snapshot）に、道具の改訂の候補・書き出しの報告・版の主体・構成が固定する改訂を入れるか決める

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-18 14:28 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-new-agent-catalog | Claude Code の計画レビュー 1 回目（R-new-agent-catalog-plan-review）の NICE-TO-HAVE と、Codex の計画レビュー 1 回目（R-new5-agent-catalog-plan-review）の B6。P-0004 への申し送り |

P-new-agent-catalog が足す `tool_proposals`（改訂の候補）・`tool_reports`（書き出しの報告）・`changesets.principal` と `api_tokens` の主体の列は記録の改訂ではないので、P-0004 の写し（`export` の tar.gz と `restore-snapshot`）に入らず、写しから戻すと失われる（毎日のバックアップからは戻る）。
写しの `manifest.json` に入れて戻すか、失ってよい（開いた候補は `kits propose` で作り直す）とするかを、P-0004 の写しの設計で決める。

構成（`K`）が固定する道具（`T`）の改訂のうち最新でないものも写しに入らない（P-0004 の写しが持つのは最新と依頼中の Review が指す改訂）。写しから戻した構成は、最新でない改訂を固定していると書き出せない（Codex の計画レビュー 1 回目（R-new5-agent-catalog-plan-review）の B6）。
構成が固定する改訂を写しに入れ、古い改訂を固定した構成を戻して同じ中身を書き出せることを確かめるか、写しで戻したら構成を最新の改訂に上げてから書き出す運用とするかを、P-0004 の写しの設計で決める。
