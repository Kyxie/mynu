import { createHash } from 'node:crypto'
import { readdirSync, readFileSync, writeFileSync } from 'node:fs'

const dist = 'frontend/dist'
const indexPath = `${dist}/index.html`
const index = readFileSync(indexPath, 'utf8')
const touchIcon = readFileSync(`${dist}/apple-touch-icon.png`).toString('base64')

// Safari on iOS 27 can fall back to a monogram when the install sheet fetches the icon separately.
writeFileSync(
  indexPath,
  index.replace('href="/apple-touch-icon.png"', `href="data:image/png;base64,${touchIcon}"`),
)

const files = readdirSync(dist, { recursive: true, withFileTypes: true }).filter(
  (file) => file.isFile() && file.name !== 'sw.js',
)
const revision = createHash('sha256')
const urls = files.map((file) => {
  const path = file.parentPath + '/' + file.name
  revision.update(path).update(readFileSync(path))
  return file.name === 'index.html' ? '/' : path.slice(dist.length)
})
writeFileSync(
  dist + '/sw.js',
  `
const cache = 'mynu-${revision.digest('hex').slice(0, 16)}'
const assets = ${JSON.stringify(urls)}
const onDemandAssets = new Set(assets.filter(asset => /^\\/assets\\/(?:hanchanhuoheiti-|heic(?:_dec)?-)/.test(asset)))
self.addEventListener('install', event => {
  event.waitUntil((async () => {
    const store = await caches.open(cache)
    await store.addAll(assets.filter(asset => !onDemandAssets.has(asset)).map(asset =>
      asset === '/' ? new Request(asset, { cache: 'reload' }) : asset
    ))
    for (const asset of onDemandAssets) {
      const previous = await caches.match(asset)
      if (previous) await store.put(asset, previous).catch(() => {})
    }
  })())
})
self.addEventListener('activate', event => {
  event.waitUntil(caches.keys().then(keys => Promise.all(
    keys.filter(key => key.startsWith('mynu-') && key !== cache).map(key => caches.delete(key))
  )).then(() => self.clients.claim()))
})
self.addEventListener('fetch', event => {
  const url = new URL(event.request.url)
  const key = url.pathname
  if (url.origin !== self.location.origin || event.request.method !== 'GET' || !assets.includes(key)) return
  event.respondWith((async () => {
    if (event.request.mode === 'navigate' && key === '/') {
      const response = await fetch(event.request).catch(() => undefined)
      if (response && response.status < 500) return response
      const store = await caches.open(cache)
      return await store.match(key) ?? response ?? Response.error()
    }
    const store = await caches.open(cache)
    const hit = await store.match(key)
    if (hit) return hit
    const response = await fetch(event.request)
    if (onDemandAssets.has(key) && response.ok) {
      event.waitUntil(store.put(key, response.clone()).catch(() => {}))
    }
    return response
  })())
})
self.addEventListener('push', event => {
  if (!event.data) return
  const { title, body, url } = event.data.json()
  event.waitUntil(self.registration.showNotification(title, {
    body,
    icon: '/icon-192.png',
    data: { url },
  }))
})
self.addEventListener('notificationclick', event => {
  event.notification.close()
  const url = new URL(event.notification.data?.url ?? '/', self.location.origin)
  if (url.origin !== self.location.origin || url.pathname !== '/') return
  event.waitUntil((async () => {
    const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
    for (const window of windows) {
      if (new URL(window.url).pathname !== '/') continue
      const client = await window.navigate(url.href).catch(() => null)
      if (client) return client.focus()
    }
    return self.clients.openWindow(url.href)
  })())
})
`,
)
