// The "Saved" pill says the form is clean. Email and Team have no form, so it
// must not show there, even though hasChanges is false.
import { test } from 'vitest'
import assert from 'node:assert/strict'
import { savedPillShown } from '../src/lib/settingsTabs.ts'

test('Saved pill: no form to save on Email or Team', () => {
  assert.equal(savedPillShown('email', false, false), false)
  assert.equal(savedPillShown('team', false, false), false)
})

test('Saved pill: shown on a form tab with no changes, hidden while dirty or loading', () => {
  assert.equal(savedPillShown('general', false, false), true)
  assert.equal(savedPillShown('tax', true, false), false)
  assert.equal(savedPillShown('payments', false, true), false)
})
