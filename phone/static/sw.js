// The pages' service worker (kvit-ui's phone/static/sw.js, after a line
// naming the app, appName): it shows the notifications the app sends
// (phone/notify.go) and opens the page one names when it is pressed. It
// keeps nothing offline: the pages need the PC to answer.
'use strict';

self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));

self.addEventListener('push', (event) => {
  let data = {};
  try {
    data = event.data ? event.data.json() : {};
  } catch (e) {
    data = {};
  }
  const options = {body: data.body || '', data: {url: data.url || '/'}};
  if (data.tag) options.tag = data.tag;
  event.waitUntil(self.registration.showNotification(data.title || appName, options));
});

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
