import assert from 'node:assert/strict'
import { test } from 'node:test'
import { isHeif } from '../src/lib/photo-format.ts'

function imageWithFileType(major: string, compatible: string) {
  return new File(
    [new Uint8Array([0, 0, 0, 20]), 'ftyp', major, '\0\0\0\0', compatible],
    'photo.jpg',
    {
      type: 'image/jpeg',
    },
  )
}

test('recognizes HEIC data even when the name and MIME type say JPEG', async () => {
  assert.equal(await isHeif(imageWithFileType('heic', 'mif1')), true)
  assert.equal(await isHeif(imageWithFileType('mif1', 'heix')), true)
})

test('recognizes HEIF picker metadata and distinguishes AVIF and corrupt inputs', async () => {
  assert.equal(await isHeif(new File([], 'photo', { type: 'image/heif' })), true)
  assert.equal(await isHeif(new File([], 'photo.HEIC')), true)
  assert.equal(await isHeif(imageWithFileType('avif', 'mif1')), false)
  assert.equal(await isHeif(new File([new Uint8Array([0xff, 0xd8, 0xff])], 'photo.jpg')), false)
})
