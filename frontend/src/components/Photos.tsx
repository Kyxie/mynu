import { Camera, ImagePlus } from 'lucide-react'
import { Button } from './ui/button'
import { DrawerTitle } from './ui/drawer'
import { messages, type Locale } from '@/lib/locale'

export function EmptyMenu({ locale, add }: { locale: Locale; add: () => void }) {
  const t = messages[locale]
  return (
    <div className="empty-menu">
      <img className="artwork" src="/steaming-pot.webp" width="160" height="160" alt="" />
      <Button onClick={add}>{t.addDish}</Button>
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
