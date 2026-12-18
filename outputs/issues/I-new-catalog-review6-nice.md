# I-new-catalog-review6-nice: 道具の棚の Plan の細部 5 件（戻した後の手直しの送り方・accept の試験の PR・操作の口の表・検証 0 の Codex の行・廃止の道具の写し）を PR 1〜3 の前に決める

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-18 18:10 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-new-agent-catalog | Claude Code の計画レビュー（R-new6-agent-catalog-plan-review・APPROVE）の NICE-TO-HAVE 5 件。APPROVE の後に本文を変えると計画レビューを取り直すので、本文を直さずに起票した |

P-new-agent-catalog の次の 5 件を、その行の PR に着手する前に決めて Plan に書く（Plan を直したら計画レビューを取り直す）。I-new-catalog-review4-nice と同じ扱い。

1. **戻した後の手直しの送り方**（PR 3）: `kits propose` は控えの世代が今と違うと止まり、P-0004 の `backups restore` と `restore-snapshot` はどちらも新しい世代を振る。「開いた改訂の候補は `kits propose` を流し直せば作り直せる」はどちらで戻した後も成り立たない。戻す前の手直しは `tools propose <T-ID> --from <ファイル>` で送る手順を書き、本文の言い方を直す
2. **`accept` の試験の PR**（PR 1・PR 2）: PR 1 の人の門の試験に `accept` があるが、改訂の候補は PR 2 で作るので PR 1 では試せない。PR 2 に移す。同じ段落で「`--as` の人が `grant` されていなければ止まる」が 2 回出るのを 1 つにする
3. **操作の口の表**（PR 1）: 「操作の口と API とコマンド」の表に `tools delete` が無く、`tools new` に `--as` が無い。人の門の節と PR 1 の記述に揃える
4. **検証 0 の Codex の行**（検証 0。Codex の計画レビュー 2 回目（R-new7-agent-catalog-plan-review）の総ざらいで Plan を直した。残りは無い）: 「プラグインの形で書き出して commit したもの」と読めるが、検証 0 は PR 3 の前なので、手で作ったプラグインと書く
5. **`廃止` の道具の写し**（PR 3・P-0004）: リスク表の「写しで戻すときは構成を最新の改訂に上げる」は、固定を変えられない `廃止` の道具には使えない（外すしかない）。リスク表と I-new-catalog-snapshot に書き足す
