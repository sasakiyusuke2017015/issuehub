// ローダーのフック: issueflow の lib の関数を、呼び出しを記録する包みに差し替え、テストの node:test をテスト名を覚える版に差し替える。
// 関数の本体は変えない (`export function f(` を内部の名前にして、同じ名前で包みを export する)。
import { readFileSync } from 'node:fs'
import { fileURLToPath, pathToFileURL } from 'node:url'
import path from 'node:path'

import { BARRIERS, TARGETS } from './targets.mjs'

const here = path.dirname(fileURLToPath(import.meta.url))
const recorderURL = pathToFileURL(path.join(here, 'recorder.mjs')).href
const testShimURL = pathToFileURL(path.join(here, 'test-shim.mjs')).href
let libDir = null

export function initialize(data) {
  libDir = data.libDir
}

export async function resolve(specifier, context, next) {
  if (specifier === 'node:test' && context.parentURL && context.parentURL !== testShimURL && context.parentURL.includes('/__tests__/')) {
    return { url: testShimURL, shortCircuit: true }
  }
  return next(specifier, context)
}

export async function load(url, context, next) {
  const result = await next(url, context)
  if (!url.startsWith('file:')) return result
  const file = fileURLToPath(url)
  if (path.dirname(file) !== libDir) return result
  const names = TARGETS[path.basename(file)] ?? []
  const barriers = BARRIERS[path.basename(file)] ?? []
  if (!names.length && !barriers.length) return result
  let source = String(result.source ?? readFileSync(file, 'utf8'))
  const wrappers = []
  for (const name of [...names, ...barriers]) {
    const kind = names.includes(name) ? '__fixtureRecord' : '__fixtureBarrier'
    const fn = new RegExp(`^export function ${name}\\(`, 'm')
    const arrow = new RegExp(`^export const ${name} = `, 'm')
    if (fn.test(source)) source = source.replace(fn, `function __orig_${name}(`)
    else if (arrow.test(source)) source = source.replace(arrow, `const __orig_${name} = `)
    else throw new Error(`${path.basename(file)} に ${name} が無い (targets.mjs を仕様に合わせる)`)
    wrappers.push(`export function ${name}(...args) { return ${kind}(${JSON.stringify(path.basename(file))}, ${JSON.stringify(name)}, __orig_${name}, args) }`)
  }
  source = `import { record as __fixtureRecord, barrier as __fixtureBarrier } from ${JSON.stringify(recorderURL)}\n${source}\n${wrappers.join('\n')}\n`
  return { format: 'module', source, shortCircuit: true }
}
