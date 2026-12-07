# Verify Command

`pnpm verify` を叩いて、その JSON を読む。**手順を並べるコマンドではない**
（何を実行するかは [`scripts/lib/verify-targets.mjs`](../../scripts/lib/verify-targets.mjs) が唯一の基準）。

## Usage

```bash
pnpm verify                      # 既定。typecheck → lint → test の全 target
pnpm verify:db                   # 上記 + DB を要する検査 (local DB か Docker が要る)
node scripts/verify.mjs --only lint:web --only test:web   # 対象を絞る
```

## 出力の読み方

- **stdout は厳密に 1 個の JSON**。これを parse する。
- **stderr は人間向けサマリ**。JSON を汚さないよう分けてある。
- **exit code は `ok` に一致**する。

```jsonc
{
  "ok": false,
  "scope": "full",           // "partial" は --only 実行
  "steps": [
    {
      "id": "lint:web",
      "ok": false,
      "durationMs": 12345,
      "errors": [{ "file": "apps/web/src/x.tsx", "line": 12, "rule": "no-console", "message": "..." }]
    }
  ]
}
```

## 判断のルール

1. **`scope: "partial"` の緑で「終わった」と判断しない。** `--only` は対象を絞っただけで、
   絞った外が緑である保証は無い。最後に必ず引数無しで回して `scope: "full"` の緑で終える。
2. **`ok: false` は「赤」であって「判定不能」ではない。** spawn 失敗 / timeout /
   JSON 構築失敗も `ok: false` に倒してある（fail-closed）。`errors[].message` に理由が入る。
3. **最初の赤で止まらない。** 1 周で全部の赤が見えるので、まとめて直してから次を回す。
4. `errors` の `rule` は eslint の rule ID / tsc の診断コード。テストでは取れないことがあり
   `null` になる（そのときは `message` が同一性の手掛かり）。

## キャッシュ由来の偽緑は起きない

runner は package script の直接実行 1 本で、`turbo run` を経由しない
（`pnpm --filter <pkg> typecheck` は各 package の `tsc --noEmit` を直接起動する）。
したがって全周が常に実行され、キャッシュのスキップによる偽緑が原理的に発生しない。
速いほうが良いときは `--only` で**対象を絞る**（実行そのものは毎回行う）。

## CI との関係

CI は入口を一本化していない（Gitea 上でどの検査が落ちたか見えるよう step を分けている）。
**入口は別だが、実行する対象集合は一致している**。CI の各 step には
`env.VERIFY_TARGET` に manifest の id が書いてあり、
[`scripts/__tests__/ci-parity.test.mjs`](../../scripts/__tests__/ci-parity.test.mjs) が
両方向の差分が空であることを固定している。**target を足すときは manifest と CI の両方**を
更新すること（片方だけだとこのテストが落ちる）。
