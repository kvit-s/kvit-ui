// The pages' service worker (kvit-ui's phone/static/sw.js, after lines naming
// the app, appName, and holding the page shown while the PC cannot be
// reached, awayPage, null for none): it shows the notifications the app sends
// (phone/notify.go) and opens the page one names when it is pressed. It
// keeps no page of the app's: the pages need the PC to answer.
'use strict';

self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));

// A page that cannot be asked for, or that Tailscale answers for while the
// app is not running, has awayPage in its place, which asks again. The app's
// own pages name themselves with the header Kvit-Phone (phone/gate.go), and
// are shown whatever they say.
if (awayPage) {
  self.addEventListener('fetch', (event) => {
    const request = event.request;
    if (request.mode !== 'navigate' || request.method !== 'GET') return;
    event.respondWith((async () => {
      try {
        const answer = await fetch(request);
        if (![502, 503, 504].includes(answer.status) || answer.headers.has('Kvit-Phone')) return answer;
      } catch (e) {
        // Not connected.
      }
      return new Response(awayPage, {status: 503,
        headers: {'Content-Type': 'text/html; charset=utf-8', 'Cache-Control': 'no-store'}});
    })());
  });
}

// What the app says of what waits (phone.Waiting) comes with each
// notification: the notifications of what no longer waits are taken down, and
// the number is put on the app's icon. An iPhone lets neither be done by a
// push that shows no notification, so they are done as one is shown.
self.addEventListener('push', (event) => {
  let data = {};
  try {
    data = event.data ? event.data.json() : {};
  } catch (e) {
    data = {};
  }
  const own = Date.now() + '-' + Math.random();
  const options = {body: data.body || '', data: {url: data.url || '/', key: data.key || '', sent: data.at || 0, own}};
  if (data.tag) options.tag = data.tag;
  event.waitUntil((async () => {
    await self.registration.showNotification(data.title || appName, options);
    await settle(data, own).catch(() => {});
  })());
});

// settle takes down the notifications the one just shown, own, replaces and
// those of what no longer waits. A browser replaces a notification by its tag
// itself, and Safari leaves it up beside the new one. One the app sent after
// it said what waits is left, since a later push may arrive first.
async function settle(data, own) {
  const said = data.waiting || {};
  if (typeof said.badge === 'number' && self.navigator.setAppBadge) {
    const put = said.badge > 0 ? self.navigator.setAppBadge(said.badge) : self.navigator.clearAppBadge();
    if (put) put.catch(() => {});
  }
  for (const n of await self.registration.getNotifications()) {
    const of = n.data || {};
    if (of.own === own) continue;
    const replaced = data.tag && n.tag === data.tag && !(of.sent > data.at);
    const over = Array.isArray(said.waiting) && of.key && of.sent < said.at && !said.waiting.includes(of.key);
    if (replaced || over) n.close();
  }
}

// A pressed notification's page is kept for a minute, where the pages look
// as they open (base.js), and each page already open is told to go there.
// The pages go there themselves: on an iPhone the app opened from a
// notification may show its first page or the page it last showed, and a
// window that is told to go elsewhere from here may not, without saying so.
self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  const url = new URL((event.notification.data && event.notification.data.url) || '/', self.location.origin).href;
  event.waitUntil((async () => {
    try {
      const cache = await caches.open('kvit-notification');
      await cache.put('/opened-from-notification', new Response(JSON.stringify({url, at: Date.now()}),
        {headers: {'Content-Type': 'application/json'}}));
    } catch (e) {
      // Without the cache, the pages open are still told.
    }
    const list = await self.clients.matchAll({type: 'window', includeUncontrolled: true});
    if (list.length === 0) {
      await self.clients.openWindow(url);
      return;
    }
    for (const client of list) client.postMessage({open: url});
    try {
      await list[0].focus();
    } catch (e) {
      // A window that may not be brought forward is still told.
    }
  })());
});
