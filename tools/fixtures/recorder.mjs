// テストが直接呼んだ関数の入力と結果を記録し、プロセスの終わりに JSON (fixture) に書き出す。
// 書き出し先は環境変数 FIXTURE_OUT。値の書き方:
//   Map → {"$map": [[鍵, 値], …]} / Set → {"$set": […]} / undefined → {"$undef": true} / 関数 → {"$fn": "名前"}
//   一時ディレクトリの絶対パスは "<tmp>" に置き換える (流すたびに変わるので)。
//   記録の集まり (build・lineCore などの input) は inputs の表に 1 回だけ書き、{"$input": 番号} で指す。
import { AsyncLocalStorage } from 'node:async_hooks'
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'

const names = new AsyncLocalStorage()
export const withTestName = (name, fn) => names.run(name, fn)

const calls = []
const inputs = []
const inputKeys = new Map() // 記録の集まりの JSON → inputs の番号
const inputOf = new WeakMap() // lineCore などが返した文脈・棚のフローの配列 → inputs の番号
let depth = 0

const tmpRoot = fs.realpathSync(os.tmpdir())
const tmpPattern = new RegExp(`(?:${[os.tmpdir(), tmpRoot].map((p) => p.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|')})/[^/\\s'"\`)]+`, 'g')
const scrub = (s) => s.replace(tmpPattern, '<tmp>')

function encode(value, seen = new Set()) {
  if (value === undefined) return { $undef: true }
  if (value === null || typeof value === 'number' || typeof value === 'boolean') return value
  if (typeof value === 'string') return scrub(value)
  if (typeof value === 'function') return { $fn: value.name || 'anonymous' }
  if (typeof value === 'bigint') return { $bigint: String(value) }
  if (inputOf.has(value)) return { $input: inputOf.get(value) }
  if (seen.has(value)) return { $cycle: true }
  seen.add(value)
  try {
    if (value instanceof Map) {
      const out = { $map: [...value].map(([k, v]) => [encode(k, seen), encode(v, seen)]) }
      // Map に足した項目 (台帳の duplicateIds・text など)
      const props = Object.entries(value)
      if (props.length) out.$props = Object.fromEntries(props.map(([k, v]) => [k, encode(v, seen)]))
      return out
    }
    if (value instanceof Set) return { $set: [...value].map((v) => encode(v, seen)) }
    if (value instanceof RegExp) return { $regexp: String(value) }
    if (Array.isArray(value)) return value.map((v) => encode(v, seen))
    const out = {}
    for (const [k, v] of Object.entries(value)) out[k] = encode(v, seen)
    return out
  } finally {
    seen.delete(value)
  }
}

// ── 記録の集まり ─────────────────────────────────────────────

const baseName = (file) => path.basename(String(file ?? ''), '.md')

/** 記録の置き場 (outputs) の下のファイルの様子 (画像の検査に使う)。 */
function treeFiles(outputs) {
  const files = {}
  const walk = (dir, rel) => {
    for (const name of fs.readdirSync(dir)) {
      const abs = path.join(dir, name)
      const r = rel ? `${rel}/${name}` : name
      const st = fs.lstatSync(abs)
      files[r] = { exists: true, symlink: st.isSymbolicLink(), regular: st.isFile(), size: st.isFile() ? st.size : 0 }
      if (st.isDirectory()) walk(abs, r)
    }
  }
  if (outputs && fs.existsSync(outputs)) walk(outputs, '')
  return files
}

/** loadAll の形の input → 記録の集まり ({ id, name, kind, text })。本文の無い記録があれば null (手で組んだ input)。 */
function recordsOf(input) {
  if (!input || typeof input !== 'object') return null
  const records = []
  let outputs = null
  const push = (kind, id, name, text, file) => {
    if (typeof text !== 'string' || !id) throw new Error('no text')
    records.push({ id, name, kind, text })
    if (file && !outputs) outputs = path.dirname(path.dirname(file))
  }
  try {
    for (const p of input.plans ?? []) push('plan', p.plan?.id, p.plan?.name, p.text, p.file)
    for (const r of input.reviews ?? []) push('review', r.id, r.name, r.text, r.path)
    for (const a of input.audits ?? []) push('audit', a.id, a.name, a.text, a.path)
    for (const i of (input.issues ?? new Map()).values()) push('issue', i.id, i.file ? baseName(i.file) : i.id, i.text, i.file)
    for (const c of (input.flows ?? new Map()).values()) push('flow', c.id, c.name, c.text, c.file)
    const ledger = input.ledger
    if (ledger instanceof Map && ledger.size > 0 && typeof ledger.text !== 'string') throw new Error('no ledger text')
    if (ledger && typeof ledger.text === 'string') {
      records.push({ id: 'ledger', name: 'verification-ledger', kind: 'ledger', text: ledger.text })
      if (ledger.file && !outputs) outputs = path.dirname(ledger.file)
    }
  } catch {
    return null
  }
  return { records: records.map((r) => ({ ...r, text: r.text })), outputsName: outputs ? path.basename(outputs) : 'outputs', files: treeFiles(outputs) }
}

function inputIndex(input) {
  const records = recordsOf(input)
  if (!records) return null
  const key = JSON.stringify(records)
  if (!inputKeys.has(key)) {
    inputKeys.set(key, inputs.length)
    inputs.push(records)
  }
  return inputKeys.get(key)
}

/** 記録の集まりを受ける関数: 1 つ目の引数を {"$input": 番号} にする (組めなければそのまま書く)。 */
const INPUT_FIRST = new Set(['build', 'lineCore', 'lineContext', 'lifelinePullNumbers'])
/** 文脈 (lineCore・lineContext の戻り値) を受ける関数。 */
const CONTEXT_ARG = { resolveLines: 1, flowBoard: 0, issueLifelines: 0 }

export function barrier(_file, _name, fn, args) {
  depth++
  try {
    return fn(...args)
  } finally {
    depth--
  }
}

export function record(file, name, fn, args) {
  if (depth > 0) return fn(...args)
  const test = names.getStore() ?? null
  let encodedArgs
  let input = null
  if (INPUT_FIRST.has(name)) {
    input = inputIndex(args[0])
    encodedArgs = [input === null ? encode(args[0]) : { $input: input }, ...args.slice(1).map((a) => encode(a))]
  } else {
    encodedArgs = args.map((a) => encode(a))
  }
  depth++
  let result
  let error = null
  try {
    result = fn(...args)
  } catch (e) {
    error = e
  } finally {
    depth--
  }
  const entry = { test, file, fn: name, args: encodedArgs }
  // 画像の検査は記録の置き場のファイルを読むので、置き場の様子も残す
  if (name === 'validatePlanAssets' || name === 'validateLedgerAssets') {
    const f = args[0]?.file
    const outputs = f ? (name === 'validatePlanAssets' ? path.dirname(path.dirname(f)) : path.dirname(f)) : null
    entry.outputsName = outputs ? path.basename(outputs) : 'outputs'
    entry.files = treeFiles(outputs)
  }
  if (error) entry.throws = scrub(String(error.message ?? error))
  else if (name === 'lineCore' || name === 'lineContext') {
    if (input !== null && result && typeof result === 'object') inputOf.set(result, input)
    entry.result = input === null ? null : { $input: input }
  } else {
    if (name === 'flowBoard' && result && CONTEXT_ARG.flowBoard === 0 && inputOf.has(args[0])) {
      entry.result = encode(result)
      inputOf.set(result.flows, inputOf.get(args[0]))
    } else entry.result = encode(result)
  }
  calls.push(entry)
  if (error) throw error
  return result
}

process.on('exit', () => {
  const out = process.env.FIXTURE_OUT
  if (!out) return
  fs.writeFileSync(out, JSON.stringify({ inputs, calls }))
})
