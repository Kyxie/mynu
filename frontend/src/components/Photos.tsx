import { Camera, Check, ImagePlus, LoaderCircle, RefreshCw, X } from 'lucide-react'
import { DishArtwork } from './DishArtwork'
import { Alert } from './ui/alert'
import { Button } from './ui/button'
import { DrawerTitle } from './ui/drawer'
import { messages, type Locale } from '@/lib/locale'
import type { DishDraft, PhotoDraft } from '@/lib/menu'

export function EmptyMenu({ locale, add }: { locale: Locale; add: () => void }) {
  const t = messages[locale]
  return (
    <div className="empty-menu">
      <img className="artwork" src="/steaming-pot.webp" width="160" height="160" alt="" />
      <Button onClick={add}>{t.addDish}</Button>
    </div>
  )
}

export type CoverPreview = 'loading' | 'unconfigured' | 'quota-exhausted' | 'failed' | PhotoDraft

export function GeneratedCover({
  draft,
  preview,
  locale,
  close,
  retry,
  accept,
}: {
  draft: DishDraft
  preview: CoverPreview
  locale: Locale
  close: () => void
  retry: () => void
  accept: (image: PhotoDraft) => void
}) {
  const t = messages[locale]
  const errors = {
    unconfigured: t.coverNotConfigured,
    'quota-exhausted': t.coverQuotaExhausted,
    failed: t.coverGenerationFailed,
  }
  return (
    <div className="cover-preview">
      <div className="dish-heading">
        <Button size="icon" variant="glass" aria-label={t.cancel} onClick={close}>
          <X size={21} />
        </Button>
        <DrawerTitle>{t.generateCover}</DrawerTitle>
        {typeof preview === 'object' ? (
          <Button size="icon" aria-label={t.useGeneratedCover} onClick={() => accept(preview)}>
            <Check size={22} />
          </Button>
        ) : preview === 'failed' ? (
          <Button size="icon" variant="glass" aria-label={t.retry} onClick={retry}>
            <RefreshCw size={20} />
          </Button>
        ) : (
          <span className="size-11" />
        )}
      </div>
      {typeof preview === 'object' ? (
        <div className="dish-preview">
          <DishArtwork cover={preview.url} plate={draft.plate} shape={draft.shape} />
        </div>
      ) : preview === 'loading' ? (
        <Alert>
          <span className="inline-flex items-center gap-2">
            <LoaderCircle size={20} className="shrink-0 motion-safe:animate-spin" aria-hidden />
            {t.generatingCover}
          </span>
        </Alert>
      ) : (
        <Alert variant="error">{errors[preview]}</Alert>
      )}
    </div>
  )
}

export function PhotoPicker({
  locale,
  takePhoto,
  importPhotos,
}: {
  locale: Locale
  takePhoto: () => void
  importPhotos: () => void
}) {
  const t = messages[locale]
  return (
    <>
      <DrawerTitle className="sr-only">{t.choosePhotos}</DrawerTitle>
      <div className="photo-sources">
        <Button variant="glass" size="icon" aria-label={t.takePhoto} onClick={takePhoto}>
          <Camera size={23} />
        </Button>
        <Button variant="glass" size="icon" aria-label={t.importPhotos} onClick={importPhotos}>
          <ImagePlus size={23} />
        </Button>
      </div>
    </>
  )
}
