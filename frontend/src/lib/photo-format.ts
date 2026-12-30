export const photoPickerAccept = 'image/*,.heic,.heif'

const hevcBrands = new Set(['heic', 'heix', 'hevc', 'hevx', 'heim', 'heis', 'hevm', 'hevs'])

export async function isHeif(file: File) {
  if (/^image\/hei[cf](?:-sequence)?$/i.test(file.type) || /\.hei[cf]$/i.test(file.name))
    return true

  const bytes = await file.slice(0, 128).arrayBuffer()
  if (bytes.byteLength < 16) return false
  const end = Math.min(bytes.byteLength, new DataView(bytes).getUint32(0))
  const header = new TextDecoder('latin1').decode(bytes)
  if (end < 16 || header.slice(4, 8) !== 'ftyp') return false
  if (hevcBrands.has(header.slice(8, 12))) return true

  for (let offset = 16; offset + 4 <= end; offset += 4) {
    if (hevcBrands.has(header.slice(offset, offset + 4))) return true
  }
  return false
}
