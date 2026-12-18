# I-new-catalog-snapshot: 写し（export と restore-snapshot）に、道具の改訂の候補・書き出しの報告・版の主体を入れるか決める

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-18 14:28 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-new-agent-catalog | Claude Code の計画レビュー 1 回目（R-new-agent-catalog-plan-review）の NICE-TO-HAVE。P-0004 への申し送り |

P-new-agent-catalog が足す `tool_proposals`（改訂の候補）・`tool_reports`（書き出しの報告）・`changesets.principal` と `api_tokens` の主体の列は記録の改訂ではないので、P-0004 の写し（`export` の tar.gz と `restore-snapshot`）に入らず、写しから戻すと失われる（毎日のバックアップからは戻る）。
写しの `manifest.json` に入れて戻すか、失ってよい（開いた候補は `kits propose` で作り直す）とするかを、P-0004 の写しの設計で決める。
