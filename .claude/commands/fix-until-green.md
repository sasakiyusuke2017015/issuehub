# Fix Until Green

`pnpm verify` が緑になるまで、修正 → 再検証を自分で回す。

## Usage

`/fix-until-green [対象の説明]`

## 自動化してよい範囲（ここが境界）

| | |
|---|---|
| ✅ 対象 | ファイル編集 → `pnpm verify` → 赤なら修正 → 再 verify の反復（区切りで `git commit`） |
| ❌ 対象外 | `git push` / PR 作成 / `git restore` / `git clean` / branch 削除 / DB・volume の破壊操作 / Codex 起動 |

**対象外はループの中で一切実行しない。** ルール文だけでは守れないので、
[.claude/settings.json](../settings.json) の `permissions.ask` で設定側からも止めてある
（deny → ask → allow の順に評価されるため、`ask` は広い `allow` より優先される）。
`disableBypassPermissionsMode` も有効なので、bypass で迂回することもできない。

## 手順

```bash
# 1. 開始時の worktree を記録する (ここで保護対象が決まる)。
#    返ってきた runId を以降のすべてのコマンドに渡す
node scripts/loop-guard.mjs start
# → {"ok":true,"runId":"...","preExistingDirty":[...]}

# 2. 毎周、ファイルを編集する **前** に候補 path を検査する。
#    exit 1 (保護対象 / 許可範囲外) なら、そのファイルには触らず停止して報告する
node scripts/loop-guard.mjs preflight --run <runId> apps/web/src/xxx.ts

# 3. 毎周: verify の JSON をそのまま guard に食わせて判断を仰ぐ
node scripts/verify.mjs | node scripts/loop-guard.mjs round --run <runId>
```

`preflight` を飛ばして編集しない。事後の `round` でも逸脱は検出されるが、
その時点では**人の未コミット変更を上書きした後**になる。

`round` が返す `decision` に**必ず従う**:

| decision | 意味 | すること |
|---|---|---|
| `done` | `scope: "full"` で緑 | 終了。何を直したかを報告する |
| `continue` | まだ赤 | `reason` と verify の `errors` を読んで修正し、次の周へ |
| `stop` | 打ち切り条件に当たった | **即座に止めて人間に報告する**。勝手に続けない |

速さが要るときは中間周だけ `node scripts/verify.mjs --only <id> ...` で対象を絞ってよい。
ただし **`scope: "partial"` の緑では終われない**（絞った外が緑である保証が無い）。
guard がそれを判定するので、最後は必ず引数無しの verify を通す。
partial の結果は収束判定の履歴に入らない（full 同士だけを比較する）ので、
`--only` を挟んでも「件数が振れた」と誤検知されることは無い。

## 止まる条件（guard が機械的に判定する）

- `scope: "full"` の verify が緑（＝ `done`）
- 反復上限 **5 周** または総所要時間 **20 分** の、**先に達した方**
- エラー件数が **2 周連続で減らない**（`3 → 3 → 3` の 3 周目で停止）
- 件数が同じでも **error fingerprint の集合が変わらない**
  （別のエラーに振動しているのを進捗と誤認しないため）
- verify の JSON が parse 不能 / verify が判定不能を返した
- **開始前から変更されていたファイルに触れた**（人の作業を壊さない）
- **編集許可範囲の外に触れた**（`apps/` `packages/` `scripts/` の中だけ。
  `outputs/` / `.claude/settings.json` / migration / CI 定義は対象外）

**既知の制約**: guard は path の文字列と内容 hash で判定する。**symlink / junction は
解決しない**ため、許可範囲内に repo 外や denied 領域を指す link を作れば迂回できる
（現在 repo に tracked symlink は 0 件で、ソース修正ループに link 作成は含まれない）。
これは敵対的な迂回に対する sandbox ではなく、うっかりを止める運用ガードである。

## 報告

止まったら、次を 1 回で伝える。

- 何周回して、エラーが何件 → 何件になったか
- 直したファイルと、何を直したか
- **止まった理由**（`decision` と `reason` をそのまま）
- 残っている赤の内訳（`errors` の file:line:rule）

`stop` で終わったときに「もう一度回せば直るかもしれない」と自分で判断して再開しない。
再開するかどうかは人間が決める。
