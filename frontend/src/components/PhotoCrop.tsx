import { useEffect, useRef, useState, type PointerEvent } from 'react'
import { Check, RotateCcw, X } from 'lucide-react'
import { PhotoFrame } from './DishArtwork'
import { Alert } from './ui/alert'
import { Button } from './ui/button'
import { DrawerTitle } from './ui/drawer'
import { messages, type Locale } from '@/lib/locale'
import { transformCrop, type DishShape, type PhotoCrop } from '@/lib/menu'

type Point = { x: number; y: number }
const center = { x: 0, y: 0 }

function measure(points: Map<number, Point>) {
  const [first, second] = points.values()
  if (!second) return { midpoint: first ?? center, distance: 0 }
  return {
    midpoint: { x: (first.x + second.x) / 2, y: (first.y + second.y) / 2 },
    distance: Math.hypot(first.x - second.x, first.y - second.y),
  }
}

function pointerLocation(event: PointerEvent<HTMLDivElement>) {
  const box = event.currentTarget.getBoundingClientRect()
  return {
    x: (event.clientX - box.left) / box.width - 0.5,
    y: (event.clientY - box.top) / box.height - 0.5,
  }
}

export function PhotoCropEditor({
  url,
  initial,
  shape,
  locale,
  busy,
  confirmLabel,
  close,
  save,
}: {
  url: string
  initial?: PhotoCrop
  shape?: DishShape
  locale: Locale
  busy: boolean
  confirmLabel?: string
  close: () => void
  save: (crop: PhotoCrop) => void
}) {
  const t = messages[locale]
  const [crop, setCrop] = useState(initial)
  const [failed, setFailed] = useState(false)
  const points = useRef(new Map<number, Point>())

  useEffect(() => {
    if (initial) return
    const image = new Image()
    let active = true
    image.src = url
    void image.decode().then(
      () => {
        if (active)
          setCrop({ ...center, zoom: 1, aspect: image.naturalWidth / image.naturalHeight })
      },
      () => {
        if (active) setFailed(true)
      },
    )
    return () => {
      active = false
    }
  }, [initial, url])

  function start(event: PointerEvent<HTMLDivElement>) {
    if (!crop || busy || points.current.size >= 2 || event.button !== 0) return
    event.stopPropagation()
    if (event.pointerType === 'mouse') event.preventDefault()
    event.currentTarget.setPointerCapture(event.pointerId)
    points.current.set(event.pointerId, pointerLocation(event))
  }

  function move(event: PointerEvent<HTMLDivElement>) {
    if (!points.current.has(event.pointerId)) return
    event.stopPropagation()
    const previous = measure(points.current)
    points.current.set(event.pointerId, pointerLocation(event))
    const next = measure(points.current)
    const scale = previous.distance > 0.001 ? next.distance / previous.distance : 1
    setCrop(
      (value) =>
        value && transformCrop(value, value.zoom * scale, previous.midpoint, next.midpoint),
    )
  }

  function end(event: PointerEvent<HTMLDivElement>) {
    points.current.delete(event.pointerId)
  }

  return (
    <div className="crop-editor">
      <div className="dish-heading">
        <Button size="icon" variant="glass" aria-label={t.cancel} onClick={close} disabled={busy}>
          <X size={21} />
        </Button>
        <DrawerTitle>{t.adjustPhoto}</DrawerTitle>
        <Button
          size="icon"
          aria-label={confirmLabel ?? t.applyCrop}
          onClick={() => crop && save(crop)}
          disabled={!crop || busy}
        >
          <Check size={22} />
        </Button>
      </div>
      {failed ? (
        <Alert variant="error">{t.photoOpenFailed}</Alert>
      ) : (
        <>
          <div
            className="crop-surface"
            data-vaul-no-drag
            role="group"
            aria-label={t.adjustPhoto}
            tabIndex={0}
            onPointerDown={start}
            onPointerMove={move}
            onPointerUp={end}
            onPointerCancel={end}
            onLostPointerCapture={end}
            onKeyDown={(event) => {
              if (!crop || busy) return
              const offsets: Record<string, Point> = {
                ArrowLeft: { x: -0.04, y: 0 },
                ArrowRight: { x: 0.04, y: 0 },
                ArrowUp: { x: 0, y: -0.04 },
                ArrowDown: { x: 0, y: 0.04 },
              }
              const offset = offsets[event.key]
              if (offset && event.target === event.currentTarget) {
                event.preventDefault()
                setCrop(transformCrop(crop, crop.zoom, center, offset))
              }
            }}
          >
            <PhotoFrame url={url} shape={shape} crop={crop} className="crop-image" />
          </div>
          <div className="crop-controls" data-vaul-no-drag>
            <input
              type="range"
              min={1}
              max={8}
              step={0.01}
              aria-label={t.photoZoom}
              value={crop?.zoom ?? 1}
              disabled={!crop || busy}
              onChange={(event) => crop && setCrop(transformCrop(crop, Number(event.target.value)))}
            />
            <Button
              size="icon"
              variant="glass"
              aria-label={t.resetCrop}
              disabled={!crop || busy}
              onClick={() => crop && setCrop({ ...center, aspect: crop.aspect, zoom: 1 })}
            >
              <RotateCcw size={20} />
            </Button>
          </div>
        </>
      )}
    </div>
  )
}
