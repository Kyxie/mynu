import { isHeif } from './photo-format.ts'

export const slots = ['breakfast', 'lunch', 'dinner', 'snack'] as const
export type Slot = (typeof slots)[number]
export const shapes = ['circle', 'flower', 'diamond', 'scallop', 'hexagon', 'rounded'] as const
export const plates = [
  'terracotta',
  'blue-petal',
  'red-dot',
  'navy-stripe',
  'orange-flower',
  'midnight',
  'vine',
  'cherry',
  'butter',
  'cobalt',
  'indigo-splatter',
  'yellow-wildflowers',
  'amber-glaze',
  'gold-gingham',
  'red-loop-scallop',
  'pink-heart',
  'ivory-fluted',
  'wood-grain',
  'silver-beaded',
  'pink-blossom',
  'handled-stoneware',
  'blue-oval',
  'red-ribbon',
  'blue-olive',
  'blue-checker',
  'confetti-scallop',
] as const
export type DishShape = (typeof shapes)[number]
export type Plate = (typeof plates)[number]
export type PhotoCrop = { x: number; y: number; zoom: number; aspect: number }
type DishDetails = {
  shape: DishShape
  plate: Plate
  tags: string[]
  ingredients: string[]
  notes: string
  notePhotos: string[]
  crop?: PhotoCrop
  generated?: boolean
  sourcePhoto?: string
}
export type Dish = Partial<DishDetails> & {
  id: string
  name: string
  cover?: string
  createdAt?: number
}
export type Meal = { date: string; slot: Slot; dish: string; eaten?: boolean; photo?: string }
export type DishOrder = Pick<Meal, 'date' | 'slot' | 'dish'> & { userId: string; name: string }
export type Menu = { dishes: Dish[]; meals: Meal[]; orders: DishOrder[] }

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
export type DishDraft = Omit<DishDetails, 'notePhotos' | 'sourcePhoto'> & {
  name: string
  cover?: PhotoDraft
  source?: PhotoDraft
  attachments: PhotoDraft[]
}
export type MealDraft = Meal & { image?: PhotoDraft }

export function dishDraft(dish?: Dish): DishDraft {
  const coverUrl = dish && dishCover(dish)
  const cover = coverUrl ? { url: coverUrl } : undefined
  return {
    name: dish?.name ?? '',
    shape: dish?.shape ?? 'circle',
    plate: dish?.plate ?? 'terracotta',
    tags: dish?.tags ?? [],
    ingredients: dish?.ingredients ?? [],
    notes: dish?.notes ?? '',
    cover,
    source: dish?.generated
      ? dish.sourcePhoto
        ? { url: photoUrl(dish.sourcePhoto) }
        : undefined
      : cover,
    crop: dish?.crop,
    generated: dish?.generated,
    attachments: (dish?.notePhotos ?? []).map((id) => ({ id, url: photoUrl(id) })),
  }
}

export function dishDetails(draft: DishDraft): DishDetails {
  const { shape, plate, tags, ingredients, notes, crop, generated, attachments } = draft
  return {
    shape,
    plate,
    tags,
    ingredients,
    notes,
    crop,
    generated,
    notePhotos: attachments.flatMap(({ id }) => (id ? [id] : [])),
  }
}

export function cropFrame(crop: PhotoCrop) {
  const width = crop.zoom * Math.max(1, crop.aspect)
  const height = crop.zoom * Math.max(1, 1 / crop.aspect)
  return { width, height, x: (1 - width) / 2 + crop.x, y: (1 - height) / 2 + crop.y }
}

export function transformCrop(
  crop: PhotoCrop,
  zoom: number,
  from: { x: number; y: number } = { x: 0, y: 0 },
  to = from,
): PhotoCrop {
  const nextZoom = Math.max(1, Math.min(8, zoom))
  const ratio = nextZoom / crop.zoom
  const maxX = (nextZoom * Math.max(1, crop.aspect) - 1) / 2
  const maxY = (nextZoom * Math.max(1, 1 / crop.aspect) - 1) / 2
  return {
    aspect: crop.aspect,
    zoom: nextZoom,
    x: maxX ? Math.max(-maxX, Math.min(maxX, to.x - (from.x - crop.x) * ratio)) : 0,
    y: maxY ? Math.max(-maxY, Math.min(maxY, to.y - (from.y - crop.y) * ratio)) : 0,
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

export async function renderPhotoCrop(url: string, crop: PhotoCrop, maxSize = maxPhotoSize) {
  const image = new Image()
  image.src = url
  await image.decode()
  const size = Math.min(
    maxSize,
    Math.max(1, Math.floor(Math.min(image.naturalWidth, image.naturalHeight) / crop.zoom)),
  )
  const { width, height, x, y } = cropFrame(crop)
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = size
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('Photo canvas unavailable')
  ctx.drawImage(image, x * size, y * size, width * size, height * size)
  return encodePhoto(canvas)
}

function resizePhoto(source: CanvasImageSource, width: number, height: number, maxSize: number) {
  const canvas = document.createElement('canvas')
  const scale = Math.min(1, maxSize / Math.max(width, height))
  canvas.width = Math.max(1, Math.round(width * scale))
  canvas.height = Math.max(1, Math.round(height * scale))
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('Photo canvas unavailable')
  ctx.fillStyle = '#fff'
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  ctx.drawImage(source, 0, 0, canvas.width, canvas.height)
  return encodePhoto(canvas)
}

// Re-encode locally to limit upload size and discard location metadata.
export async function preparePhoto(file: File, maxSize = maxPhotoSize): Promise<Blob> {
  const url = URL.createObjectURL(file)
  try {
    const image = new Image()
    image.src = url
    try {
      await image.decode()
    } catch (error) {
      if (!(await isHeif(file))) throw error
      const { decode } = await import('@discourse/heic')
      const bitmap = await createImageBitmap(await decode(await file.arrayBuffer()))
      try {
        return await resizePhoto(bitmap, bitmap.width, bitmap.height, maxSize)
      } finally {
        bitmap.close()
      }
    }
    return await resizePhoto(image, image.naturalWidth, image.naturalHeight, maxSize)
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
