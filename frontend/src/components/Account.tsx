import { useEffect, useEffectEvent, useState, type FormEvent } from 'react'
import { Alert } from './ui/alert'
import { Button } from './ui/button'
import { accountError, type AccessLink, type AccessResult, type User } from '@/lib/account'
import { messages, type Locale } from '@/lib/locale'
import { RequestError } from '@/lib/api'
import { acceptInvitation, previewInvitation, signOut, verifyLoginCode } from '@/auth/client'
import { useLoginCode, type UsedLoginCode } from '@/auth/useLoginCode'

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
  const [email, setEmail] = useState(registeredEmail)
  const login = !token || (link && !link.newUser && !signedIn)
  const autoJoin = signedIn && link?.kind === 'menu' && !link.newUser
  const loginEmail = link?.email ?? email
  const {
    codeInput,
    normalizedEmail,
    sent,
    needsNewCode,
    remainingSeconds,
    coolingDown,
    refreshCooldown,
    send,
  } = useLoginCode(loginEmail, login ? usedCode : undefined)

  const finishJoin = useEffectEvent(complete)
  useEffect(() => {
    if (!token) return
    const controller = new AbortController()
    previewInvitation<AccessLink>(token, controller.signal)
      .then(async (result) => {
        if (controller.signal.aborted) return
        setLink(result)
        if (signedIn && result.kind === 'menu' && !result.newUser) {
          const joined = await acceptInvitation<AccessResult>(token, '', controller.signal)
          if (!controller.signal.aborted) await finishJoin(joined)
        }
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) return
        setError(accountError(error, locale))
        setDifferentAccount(error instanceof RequestError && error.status === 409)
      })
    return () => controller.abort()
  }, [locale, signedIn, token])

  async function sendCode(resend = false) {
    setBusy(true)
    setError(undefined)
    try {
      await send(resend)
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
        const result = await verifyLoginCode<User>(
          loginEmail,
          String(fields.get('code') ?? '').trim(),
        )
        await complete(result, Date.now() + result.resendAfterSeconds * 1000)
      } else if (token && link) {
        const result = await acceptInvitation<AccessResult>(token, String(fields.get('name') ?? ''))
        if (link.newUser) onRegistered(result)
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
        ? t.join
        : t.createAccount
  const title = login ? t.login : link?.kind === 'menu' ? t.joinSharedMenu : action

  return (
    <main className="account-screen">
      <img src="/smiling-plate.webp" width="70" height="70" alt="" />
      <h1>{title}</h1>
      {link?.kind === 'menu' && <p className="access-menu-name">{link.menuName || t.myMenu}</p>}
      {error && <Alert variant="error">{error}</Alert>}
      {token && (!link || autoJoin) && !error && <Alert>{t.working}</Alert>}
      {!token && registeredEmail && !sent && !error && (
        <Alert variant="success">{t.accountCreated}</Alert>
      )}
      {needsNewCode && !error && <Alert>{t.loginCodeUsed}</Alert>}
      {sent && !error && <Alert>{t.checkEmail}</Alert>}
      {(!token || (link && (!autoJoin || error))) && (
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
                refreshCooldown()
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
              await signOut()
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
