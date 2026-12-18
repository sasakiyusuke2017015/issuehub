# I-new-ai-hub-later-stages: 道具の棚の後の段（構成を画面で組む・成長の履歴の画面・効果の分析・使われ方の計測・組織が強制する道具・複数の AI エージェント）を決める

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-18 14:10 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | I-0002 | P-new-agent-catalog が I-0002 の最初の段（Library・配布・Claude Code 連携）と主体 ID だけを持ち、残りの段をここに切り出した |

P-new-agent-catalog の対象外にしたもの:

- Studio（資産を組み合わせて AI の構成を画面で作る・構成図・継承と依存の図）
- Evolution の画面（成長の履歴の一覧・過去の構成の閲覧と復元。版と改訂の履歴そのものは P-new-agent-catalog で持つ）
- Insights の全体（同種の障害の再発・解決までの時間・再利用の率などの分析）と、使われ方の計測（フックで使ったコマンド・スキルを issuehub に送る。P-new-agent-catalog の論点 5）
- 組織が強制する道具（プロジェクトで外せない道具）と、組織・プロジェクトの間の読み取りの分離（I-0002 の「次の Plan で決めること」の 2 行目）
- Claude Code 以外の AI エージェントへの配布のアダプター（Codex の `.agents/skills` は P-new-agent-catalog でファイルとして書き出す）
- 道具を `採用` にする条件に、別の製品のレビューや試用の結果を足すか（P-new-agent-catalog の論点 6）
- I-0002 の Library のうち Knowledge・Workflows・Templates の種類と、P-new-agent-catalog が取り込まない置き場（wanonwan の `.claude/contexts` など）
- I-0002 の Projects の機能（メンバーと権限・資産の継承・複製とアーカイブ）と、課題から知見を抜き出して資産の改善を提案する流れ
- I-0002 の「次の Plan で決めること」のうち、埋め込みの外部のプロバイダーを許すか（P-0001 の論点 5 は自前だけ）と、Studio の画面の部品の選び方
