// An invite page opened with no ?token= has no link to check, so it says the
// link is incomplete. "Used already or expired" is only true of a link that
// carried a code the server rejected.
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router-dom'
import { test, vi } from 'vitest'
import assert from 'node:assert/strict'

vi.mock('@/contexts/AuthContext', () => ({
  useAuth: () => ({ refresh: async () => {} }),
}))

test('accept-invite page without a code says the link is incomplete', async () => {
  const { default: AcceptInvitePage } = await import('../src/pages/AcceptInvite.tsx')
  const markup = renderToStaticMarkup(createElement(MemoryRouter, { initialEntries: ['/accept-invite'] },
    createElement(AcceptInvitePage)))
  assert.ok(markup.includes('This invitation link is incomplete.'), 'expected the incomplete wording')
  assert.ok(!markup.includes('used already or expired'), 'no-code page must not say used already or expired')
})
