// issueflow の lib/__tests__ を流し、書き直した関数の呼び出しの入力と結果を fixture (JSON) に書き出す。
// 開発 PC で、仕様にした sha の ai_edu の packages/issueflow (依存を入れたもの) に向けて流す。出た fixture を commit する。
//
//   node tools/fixtures/export.mjs <packages/issueflow の絶対パス> <仕様の sha (40 桁)> [<書き出し先>]
//
// 書き出し先の既定は core/testdata/fixtures。テストのファイルごとに <テスト名>.json を書く。
import { spawnSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

import { TESTS } from './targets.mjs'

const here = path.dirname(fileURLToPath(import.meta.url))
const [pkg, sha, outArg] = process.argv.slice(2)
if (!pkg || !/^[0-9a-f]{40}$/.test(sha ?? '')) {
  console.error('使い方: node tools/fixtures/export.mjs <packages/issueflow の絶対パス> <仕様の sha (40 桁)> [<書き出し先>]')
  process.exit(2)
}
const libDir = path.join(path.resolve(pkg), 'lib')
const outDir = path.resolve(outArg ?? path.join(here, '..', '..', 'core', 'testdata', 'fixtures'))
fs.mkdirSync(outDir, { recursive: true })
const register = `data:text/javascript,${encodeURIComponent(
  `import { register } from 'node:module'; register(${JSON.stringify(pathToFileURL(path.join(here, 'hooks.mjs')).href)}, { data: { libDir: ${JSON.stringify(libDir)} } })`,
)}`

let failed = false
for (const name of TESTS) {
  const test = path.join(libDir, '__tests__', `${name}.test.mjs`)
  const raw = path.join(outDir, `${name}.raw.json`)
  const run = spawnSync(process.execPath, ['--import', register, '--test-reporter=dot', test], {
    cwd: path.resolve(pkg),
    env: { ...process.env, FIXTURE_OUT: raw },
    encoding: 'utf8',
  })
  if (run.status !== 0) {
    failed = true
    console.error(`${name}: テストが落ちた (終了コード ${run.status})\n${run.stdout}\n${run.stderr}`)
    continue
  }
  const { inputs, calls: all } = JSON.parse(fs.readFileSync(raw, 'utf8'))
  fs.rmSync(raw)
  // 同じ関数・同じ入力の呼び出しは 1 件にまとめる (最初のテストの名前を残す)
  const seen = new Set()
  const calls = all.filter((c) => {
    const key = JSON.stringify([c.fn, c.args])
    if (seen.has(key)) return false
    seen.add(key)
    return true
  })
  // 1 行に 1 件 (差分を読みやすく、大きさを抑える)
  const lines = (items) => items.map((x) => JSON.stringify(x)).join(',\n')
  fs.writeFileSync(
    path.join(outDir, `${name}.json`),
    `{"spec":${JSON.stringify(sha)},"test":${JSON.stringify(`lib/__tests__/${name}.test.mjs`)},\n"inputs":[\n${lines(inputs)}\n],\n"calls":[\n${lines(calls)}\n]}\n`,
  )
  const counts = {}
  for (const c of calls) counts[c.fn] = (counts[c.fn] ?? 0) + 1
  console.log(`${name}: ${calls.length} 件 (${Object.entries(counts).map(([k, v]) => `${k} ${v}`).join(' · ')})`)
}
process.exit(failed ? 1 : 0)
