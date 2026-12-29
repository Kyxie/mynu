export const slots = ['breakfast', 'lunch', 'dinner', 'snack'] as const
export type Slot = (typeof slots)[number]
export type Dish = { id: string; name: string }
export type Meal = { date: string; slot: Slot; dish: string }
export type Menu = { dishes: Dish[]; meals: Meal[] }

export function photoUrl(dish: Dish) {
  return '/api/photos/' + dish.id
}

export class MenuRequestError extends Error {
  readonly status: number

  constructor(status: number, code: string) {
    super(code)
    this.status = status
  }
}

export async function request<T = Menu>(
  path: string,
  method = 'GET',
  body?: FormData | Record<string, string>,
  signal?: AbortSignal,
): Promise<T> {
  const json = body && !(body instanceof FormData)
  const result = await fetch('/api/' + path, {
    method,
    body: json ? JSON.stringify(body) : (body as FormData | undefined),
    headers: json ? { 'Content-Type': 'application/json' } : undefined,
    signal,
  })
  if (!result.ok) throw new MenuRequestError(result.status, (await result.text()).trim())
  return result.status === 204 || result.status === 202 ? (undefined as T) : result.json()
}

// Re-encode locally to limit upload size and discard location metadata.
export async function preparePhoto(file: File, maxSize = 1600): Promise<Blob> {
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
    return await new Promise<Blob>((resolve, reject) =>
      canvas.toBlob((blob) => (blob ? resolve(blob) : reject()), 'image/jpeg', 0.87),
    )
  } finally {
    URL.revokeObjectURL(url)
  }
}
