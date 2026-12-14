const UPDATE_CHECK_INTERVAL_MS = 60 * 60 * 1000

export const registerServiceWorker = async () => {
  const registration = await navigator.serviceWorker?.register(`${window.KOEL.base_url}sw.js`)

  if (!registration) {
    return
  }

  setInterval(() => registration.update(), UPDATE_CHECK_INTERVAL_MS)
}
