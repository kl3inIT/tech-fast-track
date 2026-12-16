// Learned from Vite docs/guide/build.md:75-87 (@25517bc, MIT), Kestra ui/src/utils/preloadErrorReload.ts:1-50
// (@d009c05, Apache-2.0), Libredesk frontend/apps/main/src/router/index.js:699-714 (@04ddd57, AGPL-3.0),
// and Frappe Gameplan frontend/src/router.ts:819-844 (@f4548f7, AGPL-3.0).

import type { AnyRouter } from "@tanstack/react-router"

const RELOAD_KEY = "fasttrack:vite-preload-error-reloaded"

function readReloadGuard(): string | null {
  try {
    return window.sessionStorage.getItem(RELOAD_KEY)
  } catch {
    return null
  }
}

function markReloaded(href: string): boolean {
  try {
    window.sessionStorage.setItem(RELOAD_KEY, href)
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

export function installPreloadErrorReload(router: AnyRouter) {
  let preloadFailed = false

  router.subscribe("onBeforeLoad", () => {
    preloadFailed = false
  })

  window.addEventListener("vite:preloadError", (event) => {
    // Ignore hover/intent preload failures while idle; reload only when an actual navigation fails to load
    // its target route (Libredesk router/index.js:705-710, Frappe Gameplan router.ts:836-844).
    if (router.state.status !== "pending") return
    preloadFailed = true
    const target = router.state.location.href
    if (readReloadGuard() === target) {
      // Prevent Vite from rethrowing into TanStack Router's lazyRouteComponent fallback, which keeps its own
      // sessionStorage key and would otherwise reload a second time.
      event.preventDefault()
      return
    }
    if (!markReloaded(target)) return
    event.preventDefault()
    window.location.reload()
  })

  // Clear the guard only after the target route resolves cleanly with no preload failure, so a slow 404 after
  // reload cannot expire the guard and loop (Libredesk router/index.js:712-714, Frappe Gameplan router.ts:836-839).
  router.subscribe("onResolved", ({ toLocation }) => {
    if (preloadFailed) return
    if (router.state.matches.length === 0) return
    if (!router.state.matches.every((match) => match.status === "success")) return
    if (toLocation.href === readReloadGuard()) {
      clearReloadGuard()
    }
  })
}
