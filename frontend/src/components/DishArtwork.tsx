import { useId } from 'react'
import { cropFrame, type DishShape, type PhotoCrop, type Plate } from '@/lib/menu'

const outlines: Record<DishShape, string> = {
  circle: 'M50 2a48 48 0 1 1 0 96 48 48 0 1 1 0-96Z',
  flower:
    'M50 2c7 0 12 5 13 12 6-4 13-4 18 1 5 5 5 12 1 18 8 1 16 7 16 17s-8 16-16 17c4 6 4 13-1 18-5 5-12 5-18 1-1 7-6 12-13 12s-12-5-13-12c-6 4-13 4-18-1-5-5-5-12-1-18C10 66 2 60 2 50s8-16 16-17c-4-6-4-13 1-18 5-5 12-5 18-1C38 7 43 2 50 2Z',
  diamond:
    'M50 3c13 0 20 14 29 22 9 8 18 15 18 25s-9 17-18 25c-9 8-16 22-29 22S30 83 21 75C12 67 3 60 3 50s9-17 18-25C30 17 37 3 50 3Z',
  scallop:
    'M50 3c6 0 9 7 14 8s12-2 16 1c5 3 4 10 8 14 4 4 11 4 12 10 1 5-4 10-4 14s5 9 4 14c-1 6-8 6-12 10-4 4-3 11-8 14-4 3-11 0-16 1s-8 8-14 8-9-7-14-8-12 2-16-1c-5-3-4-10-8-14C8 70 1 70 0 64c-1-5 4-10 4-14s-5-9-4-14c1-6 8-6 12-10 4-4 3-11 8-14 4-3 11 0 16-1s8-8 14-8Z',
  hexagon: 'M43 5q7-4 14 0l32 19q5 3 5 9v34q0 6-5 9L57 95q-7 4-14 0L11 76q-5-3-5-9V33q0-6 5-9Z',
  rounded: 'M50 2C87 2 98 13 98 50S87 98 50 98 2 87 2 50 13 2 50 2Z',
}

export function ShapeIcon({ shape }: { shape: DishShape }) {
  return (
    <svg viewBox="-3 -3 106 106" aria-hidden="true">
      <path d={outlines[shape]} fill="var(--theme-surface)" stroke="currentColor" strokeWidth="4" />
    </svg>
  )
}

export function plateUrl(plate: Plate) {
  return `/plates/${plate}.webp`
}

export function DishArtwork({
  cover,
  shape = 'circle',
  plate = 'terracotta',
  crop,
}: {
  cover?: string
  shape?: DishShape
  plate?: Plate
  crop?: PhotoCrop
}) {
  return (
    <div className="dish-artwork" data-plate={plate}>
      <img src={plateUrl(plate)} alt="" draggable={false} />
      {cover && <PhotoFrame url={cover} shape={shape} crop={crop} className="dish-food" />}
    </div>
  )
}

export function PhotoFrame({
  url,
  shape,
  crop,
  className,
}: {
  url: string
  shape?: DishShape
  crop?: PhotoCrop
  className?: string
}) {
  const clip = useId()
  const frame = crop ? cropFrame(crop) : { width: 1, height: 1, x: 0, y: 0 }
  return (
    <svg className={className} viewBox="0 0 100 100" aria-hidden="true">
      <defs>
        <clipPath id={clip}>
          {shape ? <path d={outlines[shape]} /> : <rect width="100" height="100" />}
        </clipPath>
      </defs>
      <image
        href={url}
        width={frame.width * 100}
        height={frame.height * 100}
        x={frame.x * 100}
        y={frame.y * 100}
        preserveAspectRatio="xMidYMid slice"
        clipPath={`url(#${clip})`}
      />
    </svg>
  )
}
