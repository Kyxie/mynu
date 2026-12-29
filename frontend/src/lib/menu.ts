export const slots = ['breakfast', 'lunch', 'dinner', 'snack'] as const
export type Slot = (typeof slots)[number]
export const shapes = ['circle', 'flower', 'diamond', 'scallop', 'hexagon', 'rounded'] as const
export const plates = ['terracotta', 'midnight', 'vine', 'cherry', 'butter', 'cobalt'] as const
export type DishShape = (typeof shapes)[number]
export type Plate = (typeof plates)[number]
export type DishDetails = {
  shape: DishShape
  plate: Plate
  tags: string[]
  ingredients: string[]
  notes: string
  notePhotos: string[]
}
export type Dish = Partial<DishDetails> & { id: string; name: string; cover?: string }
export type Meal = { date: string; slot: Slot; dish: string; eaten?: boolean; photo?: string }
export type Menu = { dishes: Dish[]; meals: Meal[] }

export function photoUrl(id: string) {
  return '/api/photos/' + id
}

export function dishCover(dish: Dish) {
  const id = dish.cover ?? dish.id
  return id ? photoUrl(id) : undefined
}

export function mealEaten(meal: Meal, today: string) {
  return Boolean(meal.eaten || meal.date <= today)
}

export type PhotoDraft = { url: string; blob?: Blob; id?: string }
export type DishDraft = Omit<DishDetails, 'notePhotos'> & {
  name: string
  cover?: PhotoDraft
  attachments: PhotoDraft[]
}
export type MealDraft = Meal & { image?: PhotoDraft }

export function dishDraft(dish?: Dish): DishDraft {
  const cover = dish && dishCover(dish)
  return {
    name: dish?.name ?? '',
    shape: dish?.shape ?? 'circle',
    plate: dish?.plate ?? 'terracotta',
    tags: dish?.tags ?? [],
    ingredients: dish?.ingredients ?? [],
    notes: dish?.notes ?? '',
    cover: cover ? { url: cover } : undefined,
    attachments: (dish?.notePhotos ?? []).map((id) => ({ id, url: photoUrl(id) })),
  }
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
