import { describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'

const { mockPusherInstance, mockChannel } = vi.hoisted(() => {
  const mockChannel = {
    trigger: vi.fn(),
    bind: vi.fn(),
  }

  const mockPusherInstance = {
    subscribe: vi.fn().mockReturnValue(mockChannel),
  }

  return { mockPusherInstance, mockChannel }
})

vi.mock('pusher-js', () => ({
  default: vi.fn().mockImplementation(function () {
    return mockPusherInstance
  }),
}))

vi.mock('@/services/authService', () => ({
  authService: {
    getApiToken: vi.fn().mockReturnValue('test-token'),
  },
}))

import PusherLib from 'pusher-js'
import { socketService } from './socketService'
import { userStore } from '@/stores/userStore'
import { eventStream } from '@/services/eventStream'
import { http } from '@/services/http'

describe('socketService', () => {
  const h = createHarness()

  it('does not init without a Pusher app key', async () => {
    window.KOEL.pusher = { app_key: '', app_cluster: '' }
    const result = await socketService.init()
    expect(result).toBe(false)
  })

  it('inits with a Pusher app key', async () => {
    window.KOEL.pusher = { app_key: 'test-key', app_cluster: 'mt1' }
    window.KOEL.base_url = 'http://localhost/'
    const user = h.factory('user').make() as CurrentUser
    userStore.state.current = user
    socketService.channel = null

    const result = await socketService.init()
    expect(result).toBe(true)
    expect(mockPusherInstance.subscribe).toHaveBeenCalledWith(`private-koel.${user.id}`)
    expect(socketService.channel).toBe(mockChannel)

    expect(PusherLib).toHaveBeenCalledWith('test-key', {
      cluster: 'mt1',
      forceTLS: true,
      channelAuthorization: {
        endpoint: 'http://localhost/api/broadcasting/auth',
        transport: 'ajax',
        headers: { Authorization: 'Bearer test-token' },
      },
    })
  })

  it('inits with a self-hosted Reverb server', async () => {
    window.KOEL.reverb = { app_key: 'reverb-key', host: 'ws.example.com', port: 443, tls: true }
    window.KOEL.base_url = 'http://localhost/'
    userStore.state.current = h.factory('user').make() as CurrentUser

    const result = await socketService.init()
    expect(result).toBe(true)

    expect(PusherLib).toHaveBeenCalledWith('reverb-key', {
      cluster: '',
      wsHost: 'ws.example.com',
      wsPort: 443,
      wssPort: 443,
      forceTLS: true,
      enabledTransports: ['ws', 'wss'],
      channelAuthorization: {
        endpoint: 'http://localhost/api/broadcasting/auth',
        transport: 'ajax',
        headers: { Authorization: 'Bearer test-token' },
      },
    })

    window.KOEL.reverb = null
  })

  it('broadcasts events', () => {
    const user = h.factory('user').make() as CurrentUser
    userStore.state.current = user
    socketService.channel = mockChannel

    socketService.broadcast('TEST_EVENT', { foo: 'bar' })
    expect(mockChannel.trigger).toHaveBeenCalledWith('client-TEST_EVENT', { foo: 'bar' })
  })

  it('listens to events', () => {
    const user = h.factory('user').make() as CurrentUser
    userStore.state.current = user
    socketService.channel = mockChannel

    const cb = vi.fn()
    socketService.listen('TEST_EVENT', cb)
    expect(mockChannel.bind).toHaveBeenCalledWith('client-TEST_EVENT', expect.any(Function))
  })

  it('returns itself for chaining', () => {
    expect(socketService.broadcast('E')).toBe(socketService)
    expect(socketService.listen('E', vi.fn())).toBe(socketService)
  })

  describe('with server-sent events', () => {
    it('starts the event stream without Pusher', async () => {
      window.KOEL.server_sent_events = true
      const startMock = h.mock(eventStream, 'start')

      expect(await socketService.init()).toBe(true)
      expect(startMock).toHaveBeenCalled()

      window.KOEL.server_sent_events = false
    })

    it("sends commands through the server for the user's other browsers", () => {
      window.KOEL.server_sent_events = true
      const postMock = h.mock(http, 'post').mockResolvedValue(undefined)

      socketService.broadcast('SOCKET_PLAY_NEXT', { foo: 'bar' })

      expect(postMock).toHaveBeenCalledWith('remote-commands', {
        name: 'SOCKET_PLAY_NEXT',
        data: { foo: 'bar' },
        browser: eventStream.browserId,
      })

      window.KOEL.server_sent_events = false
    })

    it('listens on the event stream', () => {
      window.KOEL.server_sent_events = true
      const onMock = h.mock(eventStream, 'on')
      const cb = vi.fn()

      socketService.listen('SOCKET_PLAY_NEXT', cb)

      expect(onMock).toHaveBeenCalledWith('SOCKET_PLAY_NEXT', cb)

      window.KOEL.server_sent_events = false
    })
  })
})
