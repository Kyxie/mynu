import { useState, type RefObject } from 'react'
import { Camera, Check, ImagePlus, Trash2, X } from 'lucide-react'
import { Button } from './ui/button'
import { DrawerTitle } from './ui/drawer'
import { photoUrl, type Dish } from '@/lib/menu'

export type Draft = { url: string; blob: Blob; name: string }
type Sources = {
  camera: RefObject<HTMLInputElement | null>
  library: RefObject<HTMLInputElement | null>
}

export function EmptyMenu({ camera, library }: Sources) {
  return (
    <div className="empty-menu">
      <img className="artwork" src="/steaming-pot.webp" width="160" height="160" alt="" />
      <h2>Add your first dish</h2>
      <Button onClick={() => camera.current?.click()}>Take a Photo</Button>
      <Button variant="outline" onClick={() => library.current?.click()}>
        Import from Photos
      </Button>
    </div>
  )
}

export function PhotoPicker({ camera, library }: Sources) {
  return (
    <>
      <div className="sheet-heading">
        <DrawerTitle>Add dishes</DrawerTitle>
        <button className="text-primary" onClick={() => library.current?.click()}>
          All Photos
        </button>
      </div>
      <div className="photo-grid">
        <button
          className="camera"
          aria-label="Take a photo"
          onClick={() => camera.current?.click()}
        >
          <Camera size={22} />
        </button>
        <button
          className="library"
          aria-label="Choose photos"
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
  drafts,
  setDrafts,
  save,
  busy,
  close,
}: {
  drafts: Draft[]
  setDrafts: (value: Draft[]) => void
  save: () => void
  busy: boolean
  close: () => void
}) {
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        save()
      }}
    >
      <div className="sheet-heading">
        <DrawerTitle>{drafts.length === 1 ? 'Add dish' : 'Add dishes'}</DrawerTitle>
        <Button
          type="submit"
          size="icon"
          disabled={busy || drafts.some((d) => !d.name.trim())}
          aria-label="Save dishes"
        >
          <Check />
        </Button>
      </div>
      {drafts.map((d, i) => (
        <div className="draft" key={d.url}>
          <img src={d.url} alt="" />
          <input
            aria-label={'Dish name ' + (i + 1)}
            placeholder="Dish name"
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
            aria-label="Discard photo"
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
  dish,
  busy,
  save,
  remove,
}: {
  dish: Dish
  busy: boolean
  save: (name: string) => void
  remove: () => void
}) {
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
        <DrawerTitle>{confirming ? 'Delete dish?' : 'Edit dish'}</DrawerTitle>
        <div className="flex gap-2">
          {confirming ? (
            <>
              <Button
                variant="ghost"
                size="icon"
                aria-label="Cancel deletion"
                disabled={busy}
                onClick={() => setConfirming(false)}
              >
                <X />
              </Button>
              <Button
                className="bg-red-300"
                size="icon"
                aria-label="Confirm deletion"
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
                aria-label="Delete dish"
                disabled={busy}
                onClick={() => setConfirming(true)}
              >
                <Trash2 size={19} />
              </Button>
              <Button
                type="submit"
                size="icon"
                aria-label="Save dish"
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
        aria-label="Dish name"
        maxLength={80}
        disabled={busy || confirming}
        onChange={(e) => setName(e.target.value)}
      />
    </form>
  )
}
