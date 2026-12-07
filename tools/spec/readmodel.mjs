// 仕様にした issueflow (lib のディレクトリを引数で渡す) で、記録の置き場 (outputs) から線・棚・ライフラインの読み取りモデルを JSON に出す。
// issuehub dev readmodel と同じ形で出し、2 つを比べて中核の線の導出が同じことを確かめる (開発 PC で Node を使って流す)。
//
//   node tools/spec/readmodel.mjs <issueflow の lib の絶対パス> <outputs の絶対パス>
import path from 'node:path'
import { pathToFileURL } from 'node:url'

const [libDir, outputs] = process.argv.slice(2)
if (!libDir || !outputs) {
  console.error('使い方: node tools/spec/readmodel.mjs <issueflow の lib> <outputs>')
  process.exit(2)
}
const lib = (name) => import(pathToFileURL(path.join(libDir, name)).href)
const { loadAll } = await lib('outputs-sync.mjs')
const { lineCore, flowBoard, issueLifelines, waitingSummary } = await lib('line.mjs')
const { lifelinePullNumbers } = await lib('lifeline.mjs')
const lineModule = await lib('line.mjs')

const input = loadAll(outputs)
const ctx = { ...lineCore(input), records: [] }
const board = flowBoard(ctx)
const numbers = lifelinePullNumbers(input)
// PR の状態は決まった作り物 (マージ済み・未マージ・分からない を番号で振り分ける)
const pulls = new Map()
for (const n of numbers) {
  if (n % 3 === 0) continue
  pulls.set(n, n % 3 === 1 ? { merged: true, mergedAt: `2026-10-${String((n % 28) + 1).padStart(2, '0')}T0${n % 10}:3${n % 6}:00Z` } : { merged: false, mergedAt: null })
}
const lifelines = issueLifelines(ctx, board.flows, pulls)
const ids = [
  ...input.plans.map(({ plan }) => plan.id),
  ...input.issues.keys(),
  ...input.flows.keys(),
  ...input.audits.map((a) => a.id),
  ...input.reviews.map((r) => r.id),
]
const lines = {}
for (const id of ids) lines[id] = lineModule.resolveLines(id, ctx)
process.stdout.write(
  JSON.stringify({
    flows: board.flows,
    mapping: board.mapping,
    waiting: waitingSummary(board.flows),
    pullNumbers: numbers,
    pulls: Object.fromEntries(pulls),
    lifelines: Object.fromEntries(lifelines),
    lines,
  }),
)
