import { useEffect, useRef, useState } from 'react'
import { Camera, Pencil, Save } from 'lucide-react'
import { ActionSheet } from './ManageMenu'
import { Alert } from './ui/alert'
import { Button } from './ui/button'
import { accountError, avatarUrl, type User } from '@/lib/account'
import { messages, type Locale } from '@/lib/locale'
import { RequestError, request } from '@/lib/api'
import { preparePhoto } from '@/lib/menu'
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
  const preview = useRef<HTMLImageElement>(null)
  const [photo, setPhoto] = useState<Blob>()
  const [busy, setBusy] = useState(false)
  const [sheet, setSheet] = useState<'rename' | 'delete'>()
  const [error, setError] = useState<string>()

  useEffect(() => {
    const image = preview.current
    if (!photo || !image) return
    const url = URL.createObjectURL(photo)
    image.src = url
    return () => URL.revokeObjectURL(url)
  }, [photo])

  function handleError(error: unknown) {
    if (error instanceof RequestError && error.status === 401) expired()
    else setError(accountError(error, locale))
  }

  async function choosePhoto(file?: File) {
    if (!file) return
    setError(undefined)
    setBusy(true)
    try {
      setPhoto(await preparePhoto(file, 512))
    } catch {
      setError(t.photoOpenFailed)
    } finally {
      setBusy(false)
    }
  }

  async function saveProfile(form: FormData) {
    try {
      updateUser(await request<User>('account', 'PATCH', form))
    } catch (error) {
      if (error instanceof RequestError && error.status === 401) expired()
      else throw error
    }
  }

  async function saveAvatar() {
    if (!photo || busy) return
    const form = new FormData()
    form.set('photo', photo, 'avatar.jpg')
    setBusy(true)
    setError(undefined)
    try {
      await saveProfile(form)
      setPhoto(undefined)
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
          <img
            ref={preview}
            className="settings-avatar"
            src={photo ? undefined : avatarUrl(user)}
            width="84"
            height="84"
            alt=""
          />
          <input
            ref={input}
            type="file"
            accept={photoPickerAccept}
            hidden
            onChange={(event) => {
              void choosePhoto(event.target.files?.[0])
              event.target.value = ''
            }}
          />
          <Button
            size="icon"
            variant="ghost"
            className="account-camera-button"
            aria-label={t.changeAvatar}
            disabled={busy}
            onClick={() => input.current?.click()}
          >
            <span className="glass account-camera-badge">
              <Camera size={16} aria-hidden />
            </span>
          </Button>
          {photo && (
            <Button
              size="icon"
              variant="glass"
              className="account-avatar-save"
              aria-label={t.save}
              disabled={busy}
              onClick={() => void saveAvatar()}
            >
              <Save size={17} aria-hidden />
            </Button>
          )}
        </div>
        <div className="account-name">
          <span>{t.username}</span>
          <span className="account-name-value">{user.name}</span>
          <Button
            size="icon"
            variant="ghost"
            aria-label={t.editUsername}
            disabled={busy}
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
          disabled={busy}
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
          disabled={busy}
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
        {error && <Alert variant="error">{error}</Alert>}
      </div>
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
