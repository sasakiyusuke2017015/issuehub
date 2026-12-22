# I-new-issuehub-port-bind-default: P-0004 の issuehub のポートを開くアドレスが .env で渡す違いの一覧に無く、既定の向きが決まっていない

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 19:58 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new4-issuehub-deploy-backup-review | Claude Code の計画レビュー 3 回目（P-0004）の NICE-TO-HAVE N4 |

- stg で `issuehub` のポートを `127.0.0.1` にだけ開くことは、開発 PC と同じ `compose.yaml` なら `.env` で渡すことになるが、`.env` で渡す違いの一覧にポートを開くアドレスが無い。値が抜けたときに全てのアドレスで開く既定だと、ログインと token が平文で外を流れる（Docker の公開ポートはホストの firewall の規則の前に通る）。検証 2a にも開いたアドレスを確かめる行が無い
- 直し方の方向: 一覧に「`issuehub` のポートを開くアドレス」を足し、値が無いときの既定を `127.0.0.1` にする（開発 PC も `localhost` で足りるなら常に `127.0.0.1`）。2a の 2 行目の期待に `docker compose port issuehub 6020` が `127.0.0.1:` で始まることを足す
