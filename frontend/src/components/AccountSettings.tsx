import { useEffect, useRef, useState } from 'react'
import { Camera, Pencil } from 'lucide-react'
import { ActionSheet } from './ManageMenu'
import { PhotoCropEditor } from './PhotoCrop'
import { Alert } from './ui/alert'
import { Button } from './ui/button'
import { Drawer, DrawerContent } from './ui/drawer'
import { accountError, avatarUrl, type User } from '@/lib/account'
import { messages, type Locale } from '@/lib/locale'
import { RequestError, request } from '@/lib/api'
import { preparePhoto, renderPhotoCrop, type PhotoCrop } from '@/lib/menu'
import { photoPickerAccept } from '@/lib/photo-format'

export function AccountSettings({
  locale,
  user,
  updateUser,
  signOut,
  expired,
}: {
  locale: Locale
  user: User
  updateUser: (user: User) => void
  signOut: () => Promise<void>
  expired: () => void
}) {
  const t = messages[locale]
  const input = useRef<HTMLInputElement>(null)
  const camera = useRef<HTMLButtonElement>(null)
  const [file, setFile] = useState<File>()
  const [photo, setPhoto] = useState<string>()
  const [busy, setBusy] = useState(false)
  const [sheet, setSheet] = useState<'rename' | 'delete'>()
  const [error, setError] = useState<string>()
  const controlsDisabled = busy || (!!file && !photo)

  useEffect(() => {
    if (!file) return
    let active = true
    let url: string | undefined
    void preparePhoto(file)
      .then((blob) => {
        if (!active) return
        url = URL.createObjectURL(blob)
        setPhoto(url)
      })
      .catch(() => {
        if (!active) return
        setFile(undefined)
        setError(t.photoOpenFailed)
      })
    return () => {
      active = false
      if (url) URL.revokeObjectURL(url)
    }
  }, [file, t.photoOpenFailed])

  function handleError(error: unknown) {
    if (error instanceof RequestError && error.status === 401) expired()
    else setError(accountError(error, locale))
  }

  function closeCrop() {
    setFile(undefined)
    setPhoto(undefined)
    setError(undefined)
  }

  async function saveProfile(form: FormData) {
    try {
      updateUser(await request<User>('account', 'PATCH', form))
    } catch (error) {
      if (error instanceof RequestError && error.status === 401) expired()
      else throw error
    }
  }

  async function saveAvatar(crop: PhotoCrop) {
    if (!photo || busy) return
    setBusy(true)
    setError(undefined)
    try {
      const form = new FormData()
      form.set('photo', await renderPhotoCrop(photo, crop, 512), 'avatar.jpg')
      await saveProfile(form)
      closeCrop()
    } catch (error) {
      handleError(error)
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <div className="settings-group account-profile">
        <div className="account-avatar-control">
          <img className="settings-avatar" src={avatarUrl(user)} width="84" height="84" alt="" />
          <input
            ref={input}
            type="file"
            accept={photoPickerAccept}
            hidden
            onChange={(event) => {
              const selected = event.target.files?.[0]
              event.target.value = ''
              if (!selected) return
              setError(undefined)
              setFile(selected)
            }}
          />
          <Button
            ref={camera}
            size="icon"
            variant="ghost"
            className="account-camera-button"
            aria-label={t.changeAvatar}
            disabled={controlsDisabled}
            onClick={() => input.current?.click()}
          >
            <span className="glass account-camera-badge">
              <Camera size={16} aria-hidden />
            </span>
          </Button>
        </div>
        <div className="account-name">
          <span>{t.username}</span>
          <span className="account-name-value">{user.name}</span>
          <Button
            size="icon"
            variant="ghost"
            aria-label={t.editUsername}
            disabled={controlsDisabled}
            onClick={() => {
              setError(undefined)
              setSheet('rename')
            }}
          >
            <Pencil size={17} aria-hidden />
          </Button>
        </div>
      </div>
      <div className="account-settings-actions">
        <Button
          variant="outline"
          disabled={controlsDisabled}
          onClick={async () => {
            setBusy(true)
            setError(undefined)
            try {
              await signOut()
            } catch (error) {
              handleError(error)
            } finally {
              setBusy(false)
            }
          }}
        >
          {t.signOut}
        </Button>
        <Button
          variant="ghost"
          className="menu-delete"
          disabled={controlsDisabled}
          onClick={() => {
            if (user.admin) setError(t.adminAccountDeletionUnavailable)
            else {
              setError(undefined)
              setSheet('delete')
            }
          }}
        >
          {t.deleteAccount}
        </Button>
        {!photo && error && <Alert variant="error">{error}</Alert>}
      </div>
      <Drawer
        open={!!photo}
        onOpenChange={(open) => !open && !busy && closeCrop()}
        dismissible={!busy}
        autoFocus
      >
        <DrawerContent
          className="avatar-crop-sheet"
          onCloseAutoFocus={(event) => {
            event.preventDefault()
            camera.current?.focus({ preventScroll: true })
          }}
        >
          {photo && (
            <PhotoCropEditor
              key={photo}
              url={photo}
              locale={locale}
              busy={busy}
              confirmLabel={t.save}
              close={closeCrop}
              save={(crop) => void saveAvatar(crop)}
            />
          )}
          {error && <Alert variant="error">{error}</Alert>}
        </DrawerContent>
      </Drawer>
      {sheet && (
        <ActionSheet
          locale={locale}
          action={
            sheet === 'rename'
              ? {
                  title: t.editUsername,
                  submit: t.save,
                  field: { label: t.username, initial: user.name },
                  run: async (name) => {
                    const trimmed = name.trim()
                    if (trimmed === user.name) return
                    const form = new FormData()
                    form.set('name', trimmed)
                    await saveProfile(form)
                  },
                }
              : {
                  title: t.deleteAccountQuestion,
                  submit: t.deleteAccount,
                  destructive: true,
                  run: async () => {
                    try {
                      await request('account', 'DELETE')
                    } catch (error) {
                      if (!(error instanceof RequestError && error.status === 401)) throw error
                    }
                    expired()
                  },
                }
          }
          close={() => setSheet(undefined)}
        />
      )}
    </>
  )
}
