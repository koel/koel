import { authService } from '@/services/authService'
import { http } from '@/services/http'
import { uuid } from '@/utils/crypto'
import type { ServerSentEvent } from '@/utils/serverSentEvents'
import { readServerSentEvents } from '@/utils/serverSentEvents'

type Listener = (data: any) => void

const RECONNECT_DELAY_MS = 3000

/**
 * Koel's own live events, read with fetch rather than EventSource so the API token goes in a header,
 * not in the URL.
 */
export const eventStream = {
  browserId: uuid(),
  listeners: new Map<string, Listener[]>(),
  lastEventId: null as string | null,
  started: false,

  on(name: string, listener: Listener) {
    this.listeners.set(name, [...(this.listeners.get(name) ?? []), listener])

    return this
  },

  start() {
    if (this.started) {
      return
    }

    this.started = true
    this.keepReading()
  },

  async keepReading() {
    let hasConnectedBefore = false

    while (true) {
      try {
        const response = await this.connect()

        if (response.status === 401) {
          return
        }

        if (response.ok && response.body) {
          if (hasConnectedBefore) {
            http.silently.get('ping').catch(() => {})
          }

          hasConnectedBefore = true
          await this.readEvents(response.body)
        }
      } catch {}

      await new Promise(resolve => setTimeout(resolve, RECONNECT_DELAY_MS))
    }
  },

  connect() {
    const headers: Record<string, string> = {
      Accept: 'text/event-stream',
      Authorization: `Bearer ${authService.getApiToken()}`,
    }

    if (this.lastEventId) {
      headers['Last-Event-ID'] = this.lastEventId
    }

    return fetch(`${window.KOEL.base_url}api/events?browser=${this.browserId}`, { headers })
  },

  readEvents(body: ReadableStream<Uint8Array>) {
    return readServerSentEvents(body, event => this.dispatch(event))
  },

  dispatch(event: ServerSentEvent) {
    if (event.id) {
      this.lastEventId = event.id
    }

    const data = JSON.parse(event.data)

    this.listeners.get(event.name)?.forEach(listener => {
      try {
        listener(data)
      } catch (error) {
        console.error(error)
      }
    })
  },
}
