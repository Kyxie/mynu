import { useEffect, useRef, useState } from 'react'
import { requestLoginCode } from './client'

const resendCooldown = 60_000

export type UsedLoginCode = { email: string; resendAt: number }

export function useLoginCode(email: string, usedCode?: UsedLoginCode) {
  const [resendTimes, setResendTimes] = useState(() => new Map<string, number>())
  const [now, setNow] = useState(Date.now)
  const codeInput = useRef<HTMLInputElement>(null)
  const normalizedEmail = email.trim().toLowerCase()
  const requestedAt = resendTimes.get(normalizedEmail)
  const sent = requestedAt !== undefined
  const needsNewCode = !sent && usedCode?.email === normalizedEmail
  const resendAt = requestedAt ?? (needsNewCode ? usedCode.resendAt : undefined)
  const remainingSeconds = Math.max(0, Math.ceil(((resendAt ?? now) - now) / 1000))
  const coolingDown = remainingSeconds > 0

  useEffect(() => {
    if (resendTimes.size) codeInput.current?.focus()
  }, [resendTimes])

  useEffect(() => {
    if (!coolingDown) return
    const timer = window.setInterval(() => setNow(Date.now()), 1000)
    return () => window.clearInterval(timer)
  }, [coolingDown, resendAt])

  function refreshCooldown() {
    setNow(Date.now())
  }

  async function send(resend: boolean) {
    await requestLoginCode(email, resend)
    if (resend && codeInput.current) codeInput.current.value = ''
    const receivedAt = Date.now()
    setNow(receivedAt)
    setResendTimes((times) => new Map(times).set(normalizedEmail, receivedAt + resendCooldown))
  }

  return {
    codeInput,
    normalizedEmail,
    sent,
    needsNewCode,
    remainingSeconds,
    coolingDown,
    refreshCooldown,
    send,
  }
}
