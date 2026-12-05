// The customer page's top card shows the email in a flex row. An address has
// no spaces and no CSS line-break points, so `break-all` or `break-words`
// can still split it inside the domain (…@exam / ple.com at 1440px). The
// value is cut with `truncate` instead, with `min-w-0` so the flex item can
// shrink, and `title` carries the full address.
//
// This parses the page's JSX with the TypeScript compiler, so it finds the
// email <p> by its content rather than by line position. It checks the
// markup contract, not the rendered layout.
import { test } from 'vitest'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import ts from 'typescript'

const SRC = fileURLToPath(new URL('../src/pages/CustomerDetail.tsx', import.meta.url))

function findEmailParagraph(): ts.JsxElement | undefined {
  const sf = ts.createSourceFile(SRC, readFileSync(SRC, 'utf8'), ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX)
  let found: ts.JsxElement | undefined
  const visit = (node: ts.Node) => {
    if (found) return
    if (ts.isJsxElement(node) && ts.isIdentifier(node.openingElement.tagName) && node.openingElement.tagName.text === 'p'
      && node.children.some(c => ts.isJsxExpression(c) && c.expression?.getText(sf).startsWith('customer.email'))) {
      found = node
      return
    }
    ts.forEachChild(node, visit)
  }
  visit(sf)
  return found
}

test('the customer email value is cut with an ellipsis, not split inside a word', () => {
  const el = findEmailParagraph()
  assert.ok(el, 'email value <p> not found')
  const attrs = new Map<string, ts.JsxAttribute>()
  for (const a of el.openingElement.attributes.properties) {
    if (ts.isJsxAttribute(a)) attrs.set(a.name.getText(), a)
  }
  const classAttr = attrs.get('className')?.initializer
  const classes = classAttr && ts.isStringLiteral(classAttr) ? classAttr.text.split(/\s+/) : []
  assert.equal(classes.includes('break-all'), false, 'email value still uses break-all')
  assert.equal(classes.includes('truncate'), true, 'email value is not truncated (truncate)')
  assert.equal(classes.includes('min-w-0'), true, 'email value is not allowed to shrink (min-w-0)')
  const title = attrs.get('title')?.initializer
  assert.ok(title && ts.isJsxExpression(title) && title.expression?.getText().startsWith('customer.email'),
    'email value has no title with the full address')
})
