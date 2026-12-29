import { useState, type RefObject } from 'react'
import { Camera, Check, ImagePlus, Trash2, X } from 'lucide-react'
import { Button } from './ui/button'
import { DrawerTitle } from './ui/drawer'
import { messages, type Locale } from '@/lib/locale'
import { photoUrl, type Dish } from '@/lib/menu'

export type Draft = { url: string; blob: Blob; name: string }
type Sources = {
  locale: Locale
  camera: RefObject<HTMLInputElement | null>
  library: RefObject<HTMLInputElement | null>
}

export function EmptyMenu({ locale, camera, library }: Sources) {
  const t = messages[locale]
  return (
    <div className="empty-menu">
      <img className="artwork" src="/steaming-pot.webp" width="160" height="160" alt="" />
      <h2>{t.firstDish}</h2>
      <Button onClick={() => camera.current?.click()}>{t.takePhoto}</Button>
      <Button variant="outline" onClick={() => library.current?.click()}>
        {t.importPhotos}
      </Button>
    </div>
  )
}

export function PhotoPicker({ locale, camera, library }: Sources) {
  const t = messages[locale]
  return (
    <>
      <div className="sheet-heading">
        <DrawerTitle>{t.addDishes}</DrawerTitle>
        <button className="text-primary" onClick={() => library.current?.click()}>
          {t.allPhotos}
        </button>
      </div>
      <div className="photo-grid">
        <button className="camera" aria-label={t.takePhoto} onClick={() => camera.current?.click()}>
          <Camera size={22} />
        </button>
        <button
          className="library"
          aria-label={t.choosePhotos}
          onClick={() => library.current?.click()}
        >
          <span />
          <span>
            <ImagePlus size={22} />
          </span>
          <span />
          <span />
          <span />
          <span />
        </button>
      </div>
    </>
  )
}

export function PhotoReview({
  locale,
  drafts,
  setDrafts,
  save,
  busy,
  close,
}: {
  locale: Locale
  drafts: Draft[]
  setDrafts: (value: Draft[]) => void
  save: () => void
  busy: boolean
  close: () => void
}) {
  const t = messages[locale]
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        save()
      }}
    >
      <div className="sheet-heading">
        <DrawerTitle>{drafts.length === 1 ? t.addDish : t.addDishes}</DrawerTitle>
        <Button
          type="submit"
          size="icon"
          disabled={busy || drafts.some((d) => !d.name.trim())}
          aria-label={t.saveDishes}
        >
          <Check />
        </Button>
      </div>
      {drafts.map((d, i) => (
        <div className="draft" key={d.url}>
          <img src={d.url} alt="" />
          <input
            aria-label={t.numberedDishName(i + 1)}
            placeholder={t.dishName}
            value={d.name}
            maxLength={80}
            disabled={busy}
            onChange={(e) =>
              setDrafts(drafts.map((item) => (item === d ? { ...d, name: e.target.value } : item)))
            }
          />
          <Button
            size="icon"
            variant="ghost"
            disabled={busy}
            aria-label={t.discardPhoto}
            onClick={() => {
              if (drafts.length === 1) return close()
              URL.revokeObjectURL(d.url)
              setDrafts(drafts.filter((item) => item !== d))
            }}
          >
            <X size={18} />
          </Button>
        </div>
      ))}
    </form>
  )
}

export function DishEditor({
  locale,
  dish,
  busy,
  save,
  remove,
}: {
  locale: Locale
  dish: Dish
  busy: boolean
  save: (name: string) => void
  remove: () => void
}) {
  const t = messages[locale]
  const [name, setName] = useState(dish.name)
  const [confirming, setConfirming] = useState(false)
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        if (!confirming) save(name)
      }}
    >
      <div className="sheet-heading">
        <DrawerTitle>{confirming ? t.deleteDishQuestion : t.editDish}</DrawerTitle>
        <div className="flex gap-2">
          {confirming ? (
            <>
              <Button
                variant="ghost"
                size="icon"
                aria-label={t.cancelDeletion}
                disabled={busy}
                onClick={() => setConfirming(false)}
              >
                <X />
              </Button>
              <Button
                className="bg-red-300 text-neutral-900"
                size="icon"
                aria-label={t.confirmDeletion}
                disabled={busy}
                onClick={remove}
              >
                <Trash2 size={20} />
              </Button>
            </>
          ) : (
            <>
              <Button
                variant="ghost"
                size="icon"
                aria-label={t.deleteDish}
                disabled={busy}
                onClick={() => setConfirming(true)}
              >
                <Trash2 size={19} />
              </Button>
              <Button
                type="submit"
                size="icon"
                aria-label={t.saveDish}
                disabled={busy || !name.trim()}
              >
                <Check />
              </Button>
            </>
          )}
        </div>
      </div>
      <img
        className="mx-auto max-h-[40dvh] rounded-3xl object-contain"
        alt={dish.name}
        src={photoUrl(dish)}
      />
      <input
        className="mt-4 w-full"
        value={name}
        aria-label={t.dishName}
        maxLength={80}
        disabled={busy || confirming}
        onChange={(e) => setName(e.target.value)}
      />
    </form>
  )
}
