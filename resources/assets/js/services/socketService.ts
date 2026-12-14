import { userStore } from '@/stores/userStore'
import { authService } from '@/services/authService'
import { makeReverbConnectionOptions } from '@/utils/reverbServer'
import { eventStream } from '@/services/eventStream'
import { http } from '@/services/http'

export const socketService = {
  pusher: null as any,
  channel: null as any,

  reachesBrowsers() {
    const { server_sent_events, pusher, reverb } = window.KOEL

    return server_sent_events || Boolean(reverb?.app_key || pusher.app_key)
  },

  async init() {
    if (window.KOEL.server_sent_events) {
      eventStream.start()
      return true
    }

    const { pusher, reverb } = window.KOEL
    const key = reverb?.app_key || pusher.app_key

    if (!key) {
      return false
    }

    const { default: PusherLib } = await import('pusher-js')

    const connectionOptions = reverb
      ? { cluster: '', ...makeReverbConnectionOptions(reverb) }
      : { cluster: pusher.app_cluster, forceTLS: true }

    this.pusher = new PusherLib(key, {
      channelAuthorization: {
        endpoint: `${window.KOEL.base_url}api/broadcasting/auth`,
        transport: 'ajax',
        headers: {
          Authorization: `Bearer ${authService.getApiToken()}`,
        },
      },
      ...connectionOptions,
    })

    this.channel = this.pusher.subscribe(`private-koel.${userStore.current.id}`)

    return true
  },

  broadcast(eventName: string, data: any = {}) {
    if (window.KOEL.server_sent_events) {
      http.silently.post('remote-commands', { name: eventName, data, browser: eventStream.browserId }).catch(() => {})
      return this
    }

    this.channel?.trigger(`client-${eventName}`, data)
    return this
  },

  listen(eventName: string, cb: Closure) {
    if (window.KOEL.server_sent_events) {
      eventStream.on(eventName, cb)
      return this
    }

    this.channel?.bind(`client-${eventName}`, data => cb(data))
    return this
  },
}
