---
paths:
  - "apps/**/*.ts"
  - "apps/**/*.tsx"
  - "packages/**/*.ts"
  - "packages/**/*.tsx"
  - "scripts/**/*.ts"
  - "scripts/**/*.tsx"
  - "scripts/**/*.mjs"
---

# コーディングスタイル

## イミュータビリティ (CRITICAL)

オブジェクトは **常に新しく作る**、絶対に **mutate しない**:

```javascript
// WRONG: mutation
function updateUser(user, name) {
  user.name = name  // ← 破壊的変更!
  return user
}

// CORRECT: イミュータブル
function updateUser(user, name) {
  return {
    ...user,
    name
  }
}
```

## ファイル構成

**小さいファイルを多く** > 大きいファイルを少なく:
- 高凝集・低結合
- 通常 200〜400 行、最大 1000 行（[`file-max-lines.test.mjs`](../../scripts/__tests__/file-max-lines.test.mjs) が検査する。例外は今超えているファイルだけで、足さない）
- 大きいコンポーネントからユーティリティを切り出す
- 種類別ではなく、機能・ドメイン単位で整理

## エラーハンドリング

エラーは **常に網羅的に** 処理する:

```typescript
try {
  const result = await riskyOperation()
  return result
} catch (error) {
  console.error('Operation failed:', error)
  throw new Error('ユーザー向けの具体的なメッセージ')
}
```

## 入力バリデーション

ユーザー入力は **必ず** バリデーションする:

```typescript
import { z } from 'zod'

const schema = z.object({
  email: z.string().email(),
  age: z.number().int().min(0).max(150)
})

const validated = schema.parse(input)
```

## コード品質チェックリスト

作業完了とする前に:
- [ ] 識別子が読みやすく適切に命名されている
- [ ] 関数が小さい (< 50 行)
- [ ] ファイルが焦点を絞っている (≤ 1000 行)
- [ ] ネストが深すぎない (> 4 階層 NG)
- [ ] 適切なエラーハンドリング
- [ ] `console.log` が残っていない
- [ ] ハードコード値がない
- [ ] mutation していない (イミュータブルパターンを使用)
