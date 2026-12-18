// Service Worker mínimo para habilitar instalação PWA (Android/Desktop)
// Nunca faz cache de /api/ nem intercepta WebSockets de streaming.
self.addEventListener("install", () => {
  self.skipWaiting();
});

self.addEventListener("activate", (event) => {
  event.waitUntil(self.clients.claim());
});

self.addEventListener("fetch", (event) => {
  const url = new URL(event.request.url);
  if (url.pathname.startsWith("/api/")) {
    return;
  }
  event.respondWith(fetch(event.request));
});
