// Learned from Vite docs/guide/build.md:75-87 (@25517bc, MIT), Kestra ui/src/utils/preloadErrorReload.ts:1-50
// (@d009c05, Apache-2.0) and Appwrite apps/console/src/lib/stale-chunk-error.ts:334-351 (@56feeb0, BSD-3-Clause).

const RELOAD_KEY = "fasttrack:vite-preload-error-reloaded"
const RELOAD_WINDOW_MS = 10_000

function hasReloadedRecently(): boolean {
  try {
    const last = Number(window.sessionStorage.getItem(RELOAD_KEY) ?? 0)
    return last > 0 && Date.now() - last < RELOAD_WINDOW_MS
  } catch {
    return false
  }
}

function markReloaded(): boolean {
  try {
    window.sessionStorage.setItem(RELOAD_KEY, String(Date.now()))
    return true
  } catch {
    return false
  }
}

function clearReloadGuard() {
  try {
    window.sessionStorage.removeItem(RELOAD_KEY)
  } catch {
    // Storage may be unavailable when site data is blocked.
  }
}

export function installPreloadErrorReload() {
  window.addEventListener("vite:preloadError", (event) => {
    if (hasReloadedRecently()) {
      // Prevent Vite from rethrowing into TanStack Router's lazyRouteComponent fallback, which keeps its own
      // sessionStorage key and would otherwise reload a second time.
      event.preventDefault()
      return
    }
    if (!markReloaded()) return
    event.preventDefault()
    window.location.reload()
  })

  // Clear the guard only after the loaded page stays up past the window, so a chunk that is still missing right after
  // reload cannot loop (Appwrite stale-chunk-error.ts:334-351).
  const scheduleClear = () => {
    window.setTimeout(clearReloadGuard, RELOAD_WINDOW_MS)
  }
  if (document.readyState === "complete") {
    scheduleClear()
  } else {
    window.addEventListener("load", scheduleClear, { once: true })
  }
}
