import { createHash } from 'node:crypto'
import { readdirSync, readFileSync, writeFileSync } from 'node:fs'

const dist = 'frontend/dist'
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
self.addEventListener('install', event => {
  event.waitUntil(caches.open(cache).then(store => store.addAll(assets)))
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
  event.respondWith(caches.open(cache).then(store => store.match(key)).then(hit => hit || fetch(event.request)))
})
`,
)
