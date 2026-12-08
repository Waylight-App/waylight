/* Waylight service worker: app shell and last-known widget data offline.
 *
 * Security rules (see README "Progressive Web App"):
 * - only GET requests of the same origin are ever cached;
 * - authentication, settings, exports, backups, logs and anything else not on
 *   the allow-list below is never cached (they may carry tokens or secrets);
 * - the page asks the worker to delete the data cache on logout;
 * - cached data expires, and an answer "not signed in" deletes it, because a
 *   session can end without a logout on this device.
 */
const SHELL = 'waylight-shell-v1';
const DATA = 'waylight-data-v1';
/** How long widget data may be shown offline. */
const DATA_MAX_AGE_MS = 24 * 60 * 60 * 1000;
const CACHED_AT = 'x-waylight-cached-at';

/** Read-only widget data that may be shown offline. */
const DATA_ALLOW = [
  /^\/api\/modules$/,
  /^\/api\/appearance$/,
  /^\/api\/dashboard$/,
  /^\/api\/weather(\/warnings)?$/,
  /^\/api\/bookmarks$/,
  /^\/api\/notes$/,
  /^\/api\/todos$/,
  /^\/api\/services(\/history)?$/,
  /^\/api\/system(\/history)?$/,
  /^\/api\/rss\/items$/,
  /^\/api\/calendar\/events$/,
  /^\/api\/docker\/containers$/,
  /^\/api\/adguard\/stats$/,
  /^\/api\/waste\/upcoming$/,
  /^\/api\/transit\/departures$/,
  /^\/api\/nextcloud\/status$/,
  /^\/api\/fritzbox\/status$/,
  /^\/api\/wireguard\/peers$/,
  /^\/api\/parcels$/,
  /^\/api\/backup-status\/sources$/,
  /^\/api\/shopping\/items$/,
];

self.addEventListener('install', (event) => {
  event.waitUntil(caches.open(SHELL).then((c) => c.addAll(['/', '/favicon.svg', '/manifest.webmanifest'])));
  self.skipWaiting();
});

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) => Promise.all(keys.filter((k) => k !== SHELL && k !== DATA).map((k) => caches.delete(k))))
      .then(() => self.clients.claim()),
  );
});

self.addEventListener('message', (event) => {
  if (event.data === 'clear-data') event.waitUntil(caches.delete(DATA));
});

/** A copy of the response that remembers when it was cached. */
async function stamped(response) {
  const headers = new Headers(response.headers);
  headers.set(CACHED_AT, String(Date.now()));
  return new Response(await response.blob(), {
    status: response.status,
    statusText: response.statusText,
    headers,
  });
}

const expired = (response) => !(Date.now() - Number(response.headers.get(CACHED_AT)) < DATA_MAX_AGE_MS);

/** Network first; on failure the cached copy (if any). */
async function networkFirst(request, cacheName, cacheKey = request) {
  const cache = await caches.open(cacheName);
  try {
    const response = await fetch(request);
    if (cacheName === DATA && response.status === 401) await caches.delete(DATA);
    if (response.ok && !response.headers.get('Set-Cookie')) {
      const copy = response.clone();
      await cache.put(cacheKey, cacheName === DATA ? await stamped(copy) : copy);
    }
    return response;
  } catch (err) {
    const cached = await cache.match(cacheKey);
    if (cached && !(cacheName === DATA && expired(cached))) return cached;
    throw err;
  }
}

/** Cache first for immutable, hashed build assets. */
async function cacheFirst(request) {
  const cache = await caches.open(SHELL);
  const cached = await cache.match(request);
  if (cached) return cached;
  const response = await fetch(request);
  if (response.ok) await cache.put(request, response.clone());
  return response;
}

self.addEventListener('fetch', (event) => {
  const { request } = event;
  if (request.method !== 'GET') return;
  const url = new URL(request.url);
  if (url.origin !== self.location.origin) return;
  // The frame of the embed widget is a navigation as well; caching it as '/'
  // would replace the app shell.
  if (request.mode === 'navigate' && !url.pathname.startsWith('/api/')) {
    event.respondWith(networkFirst(request, SHELL, '/'));
  } else if (url.pathname.startsWith('/assets/') || url.pathname.startsWith('/icons/')) {
    event.respondWith(cacheFirst(request));
  } else if (DATA_ALLOW.some((re) => re.test(url.pathname))) {
    event.respondWith(networkFirst(request, DATA));
  }
  // Everything else (auth, settings, exports, …) goes to the network untouched.
});
