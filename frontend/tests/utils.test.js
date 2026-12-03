import assert from 'node:assert/strict'
import test from 'node:test'
import { cn } from '../src/utils/cn.js'
import { formatTimestamp } from '../src/utils/formatters.js'
import { getOAuthErrorMessage } from '../src/utils/oauthErrors.js'

test('formatTimestamp handles valid, empty, and invalid ISO inputs', () => {
  assert.equal(formatTimestamp(''), '—')
  assert.equal(formatTimestamp(null), '—')
  assert.equal(formatTimestamp('not-a-date'), '—')

  const formatted = formatTimestamp('2026-12-03T10:15:30Z')
  assert.notEqual(formatted, '—')
  assert.ok(formatted.length > 0)
})

test('getOAuthErrorMessage maps known OAuth error codes and falls back safely', () => {
  assert.equal(getOAuthErrorMessage(''), '')
  assert.match(getOAuthErrorMessage('cancelled'), /cancelled/i)
  assert.match(getOAuthErrorMessage('database_unavailable'), /MongoDB/i)
  assert.match(getOAuthErrorMessage('invalid_state'), /Security verification failed/i)
  assert.match(getOAuthErrorMessage('unknown_custom_code'), /Google authentication could not be completed/i)
})

test('cn merges class names and omits falsy entries', () => {
  const hiddenFlag = Number('0') > 0
  assert.equal(cn('px-4', hiddenFlag && 'hidden', null, undefined, 'py-2'), 'px-4 py-2')
})
