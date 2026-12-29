import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Button } from './ui/button'
import {
  accountError,
  type AccessLink,
  type AccessResult,
  type LoginResult,
  type UsedLoginCode,
} from '@/lib/account'
import { messages, type Locale } from '@/lib/locale'
import { MenuRequestError, request } from '@/lib/menu'

const resendCooldown = 60_000

export function Account({
  locale,
  token,
  signedIn,
  usedCode,
  registeredEmail,
  onRegistered,
  complete,
  back,
}: {
  locale: Locale
  token?: string
  signedIn: boolean
  usedCode?: UsedLoginCode
  registeredEmail: string
  onRegistered: (result: AccessResult) => void
  complete: (result: AccessResult, resendAt?: number) => Promise<void>
  back: () => void
}) {
  const t = messages[locale]
  const [link, setLink] = useState<AccessLink>()
  const [error, setError] = useState<string>()
  const [differentAccount, setDifferentAccount] = useState(false)
  const [busy, setBusy] = useState(false)
  const [resendTimes, setResendTimes] = useState(() => new Map<string, number>())
  const [now, setNow] = useState(Date.now)
  const [email, setEmail] = useState(registeredEmail)
  const codeInput = useRef<HTMLInputElement>(null)
  const login = !token || (link && !link.newUser && !signedIn)
  const loginEmail = link?.email ?? email
  const normalizedEmail = loginEmail.trim().toLowerCase()
  const requestResendAt = resendTimes.get(normalizedEmail)
  const sent = requestResendAt !== undefined
  const needsNewCode = login && !sent && usedCode?.email === normalizedEmail
  const resendAt = requestResendAt ?? (needsNewCode ? usedCode.resendAt : undefined)
  const remainingSeconds = Math.max(0, Math.ceil(((resendAt ?? now) - now) / 1000))
  const coolingDown = remainingSeconds > 0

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

  useEffect(() => {
    if (resendTimes.size) codeInput.current?.focus()
  }, [resendTimes])

  useEffect(() => {
    if (!coolingDown) return
    const timer = window.setInterval(() => setNow(Date.now()), 1000)
    return () => window.clearInterval(timer)
  }, [coolingDown, resendAt])

  async function sendCode(resend = false) {
    setBusy(true)
    setError(undefined)
    try {
      await request(resend ? 'sign-in/resend' : 'sign-in', 'POST', { email: loginEmail })
      if (resend && codeInput.current) codeInput.current.value = ''
      const receivedAt = Date.now()
      setNow(receivedAt)
      setResendTimes((times) => new Map(times).set(normalizedEmail, receivedAt + resendCooldown))
    } catch (error) {
      setError(accountError(error, locale))
    } finally {
      setBusy(false)
    }
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    if (login && !sent) {
      if (!coolingDown) await sendCode()
      return
    }
    setBusy(true)
    setError(undefined)
    try {
      if (login) {
        const result = await request<LoginResult>('sign-in/verify', 'POST', {
          email: loginEmail,
          code: String(fields.get('code') ?? '').trim(),
        })
        const nextCodeAt =
          result.resendAfterSeconds === undefined
            ? (resendAt ?? Date.now())
            : Date.now() + result.resendAfterSeconds * 1000
        await complete(result, nextCodeAt)
      } else {
        const result = await request<AccessResult>('access/accept', 'POST', {
          token: token ?? '',
          name: String(fields.get('name') ?? ''),
        })
        if (link?.newUser) onRegistered(result)
        else await complete(result)
      }
    } catch (error) {
      setError(accountError(error, locale))
    } finally {
      setBusy(false)
    }
  }

  const action = login
    ? t.login
    : link?.newUser
      ? link.kind === 'menu'
        ? t.createAndJoin
        : t.createAccount
      : link?.kind === 'menu'
        ? t.joinMenu
        : t.createAccount
  const title = login ? t.login : link?.kind === 'menu' ? t.joinSharedMenu : action

  return (
    <main className="account-screen">
      <img src="/smiling-plate.webp" width="70" height="70" alt="" />
      <h1>{title}</h1>
      {link?.kind === 'menu' && <p className="access-menu-name">{link.menuName || t.myMenu}</p>}
      {(!token || link) && (
        <form id="account-form" className="account-form" onSubmit={(event) => void submit(event)}>
          <label>
            {t.email}
            <input
              name="email"
              type="email"
              autoComplete="email"
              maxLength={254}
              value={loginEmail}
              onChange={(event) => {
                setEmail(event.target.value)
                setNow(Date.now())
                setError(undefined)
              }}
              readOnly={Boolean(link) || busy}
              required
            />
          </label>
          {login && sent && (
            <label>
              {t.loginCode}
              <input
                key={normalizedEmail}
                ref={codeInput}
                name="code"
                inputMode="numeric"
                autoComplete="one-time-code"
                pattern="[0-9]{6}"
                maxLength={6}
                required
              />
            </label>
          )}
          {link?.newUser && (
            <label>
              {t.displayName}
              <input name="name" autoComplete="name" maxLength={80} required />
            </label>
          )}
          {!needsNewCode && (
            <Button type="submit" disabled={busy}>
              {busy ? t.working : action}
            </Button>
          )}
        </form>
      )}
      {token && !link && !error && <p role="status">{t.working}</p>}
      {!token && registeredEmail && !sent && !error && <p role="status">{t.accountCreated}</p>}
      {needsNewCode && !error && <p role="status">{t.loginCodeUsed}</p>}
      {sent && !error && <p role="status">{t.checkEmail}</p>}
      {error && <p role="alert">{error}</p>}
      {login && (sent || needsNewCode) && (
        <Button
          variant="ghost"
          type={needsNewCode ? 'submit' : 'button'}
          form="account-form"
          disabled={busy || coolingDown}
          onClick={sent ? () => void sendCode(true) : undefined}
        >
          {coolingDown ? t.resendCodeIn(remainingSeconds) : t.resendCode}
        </Button>
      )}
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
