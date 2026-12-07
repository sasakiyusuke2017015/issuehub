// テストの node:test の代わり。test の本体を、テスト名を覚えた非同期の文脈で流す (記録にテスト名を付けるため)。
import * as nodeTest from 'node:test'

import { withTestName } from './recorder.mjs'

export const { after, afterEach, before, beforeEach, describe, it, mock, suite } = nodeTest

export function test(name, ...rest) {
  const fn = rest.pop()
  return nodeTest.test(name, ...rest, (t, ...more) => withTestName(name, () => fn(t, ...more)))
}
export default test
