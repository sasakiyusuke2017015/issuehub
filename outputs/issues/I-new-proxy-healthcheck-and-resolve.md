# I-new-proxy-healthcheck-and-resolve: P-0004 の前置き proxy の health check の中身と issuehub の名前の引き方が無い

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 19:58 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new4-issuehub-deploy-backup-review | Claude Code の計画レビュー 3 回目（P-0004）の NICE-TO-HAVE N3 |

- health check が上流（`issuehub`）への要求を通す形だと、検証 2a の 11 行目の手順 3 と 14 行目で `issuehub` を止めている間に `issuehub-proxy` が `healthy` でなくなり、中止の条件に当たる
- nginx は `proxy_pass` の名前を起動のときに 1 度だけ引くので、本番の版の上げ（手順の 6 でコンテナが新しい image で作り直され、IP が変わりうる）の後に、前のコンテナの IP に送り続けて 502 になりうる。2a の 11 行目は同じ版の予行で、この経路を通らず、期待も入口を見ない
- 直し方の方向: 前置きの health check は nginx 自身だけを見る。compose の DNS を `resolver` にして名前を要求ごとに引くか、版を上げる手順の 6 の後に `proxy` を起こし直す。2a の 11 行目の期待に、6 の後に入口の `https://` で `/api/v1/version` が `200` になることを足す。中止の条件の例外を「`issuehub` を止めている間（11 行目の 3〜6・14 行目）は `issuehub` の health を見ない」に広げる
