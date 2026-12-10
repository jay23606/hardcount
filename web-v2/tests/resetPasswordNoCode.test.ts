// A reset page opened with no ?token= has no link to check, so it says the
// link is incomplete. "Used already or expired" is only true of a link that
// carried a code the server rejected.
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router-dom'
import { test } from 'vitest'
import assert from 'node:assert/strict'

test('reset page without a code says the link is incomplete', async () => {
  const { default: ResetPasswordPage } = await import('../src/pages/ResetPassword.tsx')
  const markup = renderToStaticMarkup(createElement(MemoryRouter, { initialEntries: ['/reset-password'] },
    createElement(ResetPasswordPage)))
  assert.ok(markup.includes('This reset link is incomplete.'), 'expected the incomplete wording')
  assert.ok(!markup.includes('used already or expired'), 'no-code page must not say used already or expired')
})
