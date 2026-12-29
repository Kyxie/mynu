export const slots = ['breakfast', 'lunch', 'dinner', 'snack'] as const
export type Slot = (typeof slots)[number]
export type Dish = { id: string; name: string }
export type Meal = { date: string; slot: Slot; dish: string }
export type Menu = { dishes: Dish[]; meals: Meal[] }

export function photoUrl(dish: Dish) {
  return '/api/photos/' + dish.id
}

const maxPhotoSize = 1600

function encodePhoto(canvas: HTMLCanvasElement) {
  return new Promise<Blob>((resolve, reject) =>
    canvas.toBlob(
      (blob) => (blob ? resolve(blob) : reject(new Error('Could not encode photo'))),
      'image/jpeg',
      0.87,
    ),
  )
}

// Re-encode locally to limit upload size and discard location metadata.
export async function preparePhoto(file: File, maxSize = maxPhotoSize): Promise<Blob> {
  const url = URL.createObjectURL(file)
  try {
    const image = new Image()
    image.src = url
    await image.decode()
    const canvas = document.createElement('canvas')
    const scale = Math.min(1, maxSize / Math.max(image.naturalWidth, image.naturalHeight))
    canvas.width = Math.max(1, Math.round(image.naturalWidth * scale))
    canvas.height = Math.max(1, Math.round(image.naturalHeight * scale))
    const ctx = canvas.getContext('2d')!
    ctx.fillStyle = '#fff'
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    ctx.drawImage(image, 0, 0, canvas.width, canvas.height)
    return await encodePhoto(canvas)
  } finally {
    URL.revokeObjectURL(url)
  }
}

export function capturePhoto(video: HTMLVideoElement, mirrored: boolean) {
  const { videoWidth, videoHeight } = video
  const crop = Math.min(videoWidth, videoHeight)
  const size = Math.min(crop, maxPhotoSize)
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = size
  const ctx = canvas.getContext('2d')
  if (!ctx || !crop) throw new Error('Camera frame unavailable')
  if (mirrored) ctx.setTransform(-1, 0, 0, 1, size, 0)
  ctx.drawImage(
    video,
    (videoWidth - crop) / 2,
    (videoHeight - crop) / 2,
    crop,
    crop,
    0,
    0,
    size,
    size,
  )
  return encodePhoto(canvas)
}
