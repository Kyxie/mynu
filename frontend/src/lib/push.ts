import { request } from './api'
import type { Preferences } from './preferences'

export function pushPermission() {
  return window.isSecureContext &&
    'Notification' in window &&
    'PushManager' in window &&
    'serviceWorker' in navigator
    ? Notification.permission
    : 'unavailable'
}

function applicationKey(publicKey: string) {
  return Uint8Array.from(atob(publicKey.replace(/-/g, '+').replace(/_/g, '/')), (c) =>
    c.charCodeAt(0),
  )
}

export function hasPushKey(subscription: PushSubscription | null, publicKey: string) {
  const existing = subscription?.options.applicationServerKey
  if (!existing) return false
  const bytes = applicationKey(publicKey)
  const current = new Uint8Array(existing)
  return bytes.length === current.length && bytes.every((byte, i) => byte === current[i])
}

export async function enableDevicePush(
  registration: ServiceWorkerRegistration,
  publicKey: string,
  existing: PushSubscription | null,
) {
  const matching = hasPushKey(existing, publicKey)
  if (existing && !matching) await existing.unsubscribe()
  const subscription =
    (matching && existing) ||
    (await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: applicationKey(publicKey),
    }))
  try {
    const { keys } = subscription.toJSON()
    if (!keys?.auth || !keys.p256dh) throw new Error('Push keys unavailable')
    const preferences = await request<Preferences>('account/push', 'PUT', {
      publicKey,
      endpoint: subscription.endpoint,
      auth: keys.auth,
      p256dh: keys.p256dh,
    })
    return { subscription, preferences }
  } catch (error) {
    if (!matching) await subscription.unsubscribe().catch(() => {})
    throw error
  }
}

export async function removeDevicePush(subscription: PushSubscription | null, disable: boolean) {
  const preferences = await request<Preferences>(
    'account/push',
    'DELETE',
    { endpoint: subscription?.endpoint ?? '', disable },
    AbortSignal.timeout(4000),
  )
  await subscription?.unsubscribe().catch(() => {})
  return preferences
}

export async function detachPush() {
  if (pushPermission() === 'unavailable') return
  const registration = await navigator.serviceWorker.getRegistration().catch(() => undefined)
  const subscription = await registration?.pushManager.getSubscription().catch(() => null)
  if (subscription) {
    await removeDevicePush(subscription, false).catch(() =>
      subscription.unsubscribe().catch(() => {}),
    )
  }
}
