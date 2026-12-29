import { useEffect, useState, type FormEvent } from 'react'
import { Button } from './ui/button'
import { accountError, type AccessLink, type AccessResult } from '@/lib/account'
import { messages, type Locale } from '@/lib/locale'
import { MenuRequestError, request } from '@/lib/menu'

export function Account({
  locale,
  token,
  complete,
  back,
}: {
  locale: Locale
  token?: string
  complete: (result: AccessResult) => Promise<void>
  back: () => void
}) {
  const t = messages[locale]
  const [link, setLink] = useState<AccessLink>()
  const [error, setError] = useState<string>()
  const [differentAccount, setDifferentAccount] = useState(false)
  const [busy, setBusy] = useState(false)
  const [sent, setSent] = useState(false)

  useEffect(() => {
    if (!token) return
    const controller = new AbortController()
    request<AccessLink>('access/preview', 'POST', { token }, controller.signal)
      .then(setLink)
      .catch((error: unknown) => {
        if (controller.signal.aborted) return
        setError(accountError(error, locale))
        setDifferentAccount(error instanceof MenuRequestError && error.status === 409)
      })
    return () => controller.abort()
  }, [locale, token])

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    setBusy(true)
    setError(undefined)
    try {
      if (token) {
        const result = await request<AccessResult>('access/accept', 'POST', {
          token,
          name: String(fields.get('name') ?? ''),
        })
        await complete(result)
      } else {
        await request('sign-in', 'POST', { email: String(fields.get('email')) })
        setSent(true)
      }
    } catch (error) {
      setError(accountError(error, locale))
    } finally {
      setBusy(false)
    }
  }

  const action = !token
    ? t.sendSignInLink
    : link?.newUser
      ? link.kind === 'menu'
        ? t.createAndJoin
        : t.createAccount
      : link?.kind === 'menu'
        ? t.joinMenu
        : t.signIn
  const title = !token ? t.signIn : link?.kind === 'menu' ? t.joinSharedMenu : action

  return (
    <main className="account-screen">
      <img src="/smiling-plate.webp" width="70" height="70" alt="" />
      <h1>{title}</h1>
      {link?.kind === 'menu' && <p className="access-menu-name">{link.menuName || t.myMenu}</p>}
      {(!token || link) && (
        <form className="account-form" onSubmit={(event) => void submit(event)}>
          <label>
            {t.email}
            <input
              name="email"
              type="email"
              autoComplete="email"
              maxLength={254}
              value={link?.email}
              readOnly={Boolean(link)}
              required
            />
          </label>
          {link?.newUser && (
            <label>
              {t.displayName}
              <input name="name" autoComplete="name" maxLength={80} required />
            </label>
          )}
          <Button type="submit" disabled={busy}>
            {busy ? t.working : action}
          </Button>
        </form>
      )}
      {token && !link && !error && <p role="status">{t.working}</p>}
      {sent && <p role="status">{t.checkEmail}</p>}
      {error && <p role="alert">{error}</p>}
      {differentAccount && (
        <Button
          disabled={busy}
          onClick={async () => {
            setBusy(true)
            try {
              await request('sign-out', 'POST')
              window.location.reload()
            } catch (error) {
              setError(accountError(error, locale))
              setBusy(false)
            }
          }}
        >
          {t.signOutToContinue}
        </Button>
      )}
      {token && (
        <Button variant="ghost" onClick={back}>
          {t.back}
        </Button>
      )}
    </main>
  )
}
