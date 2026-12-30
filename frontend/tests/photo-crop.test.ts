import assert from 'node:assert/strict'
import { test } from 'node:test'
import { cropFrame, transformCrop } from '../src/lib/menu.ts'

test('pan uses the full landscape image without showing space outside it', () => {
  const start = { x: 0, y: 0, aspect: 2, zoom: 1 }
  const crop = transformCrop(start, 1, { x: 0, y: 0 }, { x: 0.9, y: -0.9 })
  assert.deepEqual(crop, { x: 0.5, y: 0, aspect: 2, zoom: 1 })
  assert.deepEqual(cropFrame(crop), { x: 0, y: 0, width: 2, height: 1 })
})

test('pinch anchors the image under the pinch midpoint and clamps zoom', () => {
  const start = { x: 0, y: 0, aspect: 1, zoom: 1 }
  const anchor = { x: 0.25, y: -0.2 }
  const crop = transformCrop(start, 2, anchor)
  assert.deepEqual(crop, { x: -0.25, y: 0.2, aspect: 1, zoom: 2 })
  assert.deepEqual(transformCrop(crop, 0.1), start)
  assert.equal(transformCrop(start, 50).zoom, 8)
})
