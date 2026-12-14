import type { Broadcaster } from 'laravel-echo'
import Echo from 'laravel-echo'
import { describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { http } from '@/services/http'
import { uploadService } from '@/services/uploadService'
import { broadcastSubscriber } from '@/services/broadcastSubscriber'
import { eventBus } from '@/utils/eventBus'
import { eventStream } from '@/services/eventStream'
import { listenTogetherService } from '@/services/listenTogetherService'
import { cache } from '@/services/cache'

vi.mock('pusher-js', () => ({
  default: vi.fn().mockImplementation(function () {
    return {}
  }),
}))

/**
 * For testing purposes, we create a fake Echo instance that extends the Echo<'null'> class,
 * which allows us to simulate the behavior of a private channel without needing a real server.
 * The Echo class will take in fake channels, allowing testing the event listening functionality.
 */
class FakeEcho extends Echo<'null'> {
  public channels: Record<string, FakeChannel> = {}

  private(channelName: string) {
    const channel = new FakeChannel()
    this.channels[channelName] = channel
    return channel as unknown as Broadcaster['null']['private']
  }

  channel(channelName: string) {
    const channel = new FakeChannel()
    this.channels[channelName] = channel
    return channel as unknown as Broadcaster['null']['public']
  }
}

class FakeChannel {
  private listeners: Record<string, Closure> = {}

  listen(event: string, callback: Closure) {
    this.listeners[event] = callback
    return this
  }

  trigger(event: string, data: any) {
    this.listeners[event]?.(data)
  }
}

describe('broadcastSubscriber', () => {
  const h = createHarness()

  const echo = new FakeEcho({
    broadcaster: 'null',
  })

  broadcastSubscriber.init('foo-id', 'bar-organization-id', echo)
  const privateChannel = echo.channels['user.foo-id']
  expect(privateChannel).toBeInstanceOf(FakeChannel)

  it.each([
    ['build-b', true],
    ['build-a', false],
  ])('announces a new version when build %s is broadcast', (build, announced) => {
    window.KOEL.build = 'build-a'
    const emitMock = h.mock(eventBus, 'emit')

    echo.channels.koel.trigger('.app.updated', { build })

    expect(emitMock.mock.calls.some(([event]) => event === 'NEW_VERSION_DEPLOYED')).toBe(announced)
    window.KOEL.build = null
  })

  it("hears library changes on the organization's channel", () => {
    vi.useFakeTimers()
    const emitMock = h.mock(eventBus, 'emit')

    echo.channels['organization.bar-organization-id'].trigger('.library.changed', {})
    vi.runAllTimers()

    expect(emitMock).toHaveBeenCalledWith('LIBRARY_CHANGED')
    vi.useRealTimers()
  })

  it('listens to .song.uploaded event', () => {
    const handleMock = h.mock(uploadService, 'handleUploadResult')
    privateChannel.trigger('.song.uploaded', 'some data')
    expect(handleMock).toHaveBeenCalledWith('some data')
  })

  it('connects to Pusher with the credentials the server rendered', async () => {
    window.KOEL.pusher = { app_key: 'the-key', app_cluster: 'eu' }

    const instance = await broadcastSubscriber.newEchoInstance()

    expect(instance.options.broadcaster).toBe('pusher')
    expect(instance.options.key).toBe('the-key')
    expect(instance.options.cluster).toBe('eu')
    expect(instance.options.authEndpoint).toBe(`${window.KOEL.base_url}api/broadcasting/auth`)
  })

  it('connects to a self-hosted Reverb server', async () => {
    window.KOEL.reverb = { app_key: 'reverb-key', host: 'ws.example.com', port: 8080, tls: false }

    const instance = await broadcastSubscriber.newEchoInstance()

    expect(instance.options.broadcaster).toBe('reverb')
    expect(instance.options.key).toBe('reverb-key')
    expect(instance.options.wsHost).toBe('ws.example.com')
    expect(instance.options.wsPort).toBe(8080)
    expect(instance.options.forceTLS).toBe(false)

    window.KOEL.reverb = null
  })

  it('falls back to no broadcaster when the server rendered no credentials', async () => {
    window.KOEL.pusher = { app_key: '', app_cluster: '' }

    const instance = await broadcastSubscriber.newEchoInstance()

    expect(instance.options.broadcaster).toBe('null')
  })

  it('checks the build when the connection comes back, but not on the first connect', () => {
    let onStateChange: Closure = () => {}
    const pusherEcho = {
      connector: {
        pusher: { connection: { bind: (_event: string, callback: Closure) => (onStateChange = callback) } },
      },
    } as unknown as Echo<'pusher'>
    const getMock = h.mock(http, 'get').mockResolvedValue(null)

    broadcastSubscriber.checkBuildOnReconnect(pusherEcho)

    onStateChange({ previous: 'connecting', current: 'connected' })
    expect(getMock).not.toHaveBeenCalled()

    onStateChange({ previous: 'connected', current: 'connecting' })
    onStateChange({ previous: 'connecting', current: 'connected' })
    expect(getMock).toHaveBeenCalledOnce()
    expect(getMock).toHaveBeenCalledWith('ping')
  })

  it('listens on the event stream instead of Echo with server-sent events', async () => {
    window.KOEL.server_sent_events = true
    const startMock = h.mock(eventStream, 'start')
    const handleMock = h.mock(uploadService, 'handleUploadResult')

    await broadcastSubscriber.init('foo-id', 'bar-organization-id')
    eventStream.dispatch({ id: '1', name: 'song.uploaded', data: '{"upload_key":"a"}' })

    expect(startMock).toHaveBeenCalled()
    expect(handleMock).toHaveBeenCalledWith({ upload_key: 'a' })

    eventStream.listeners.clear()
    window.KOEL.server_sent_events = false
  })

  it('announces a library change once the changes settle', async () => {
    vi.useFakeTimers()
    window.KOEL.server_sent_events = true
    h.mock(eventStream, 'start')
    const emitMock = h.mock(eventBus, 'emit')

    await broadcastSubscriber.init('foo-id', 'bar-organization-id')
    eventStream.dispatch({ id: '1', name: 'library.changed', data: '{}' })
    eventStream.dispatch({ id: '2', name: 'library.changed', data: '{}' })
    vi.runAllTimers()

    expect(emitMock.mock.calls.filter(([event]) => event === 'LIBRARY_CHANGED')).toHaveLength(1)

    eventStream.listeners.clear()
    window.KOEL.server_sent_events = false
    vi.useRealTimers()
  })

  it("forgets a playlist's songs when another member changes them", async () => {
    window.KOEL.server_sent_events = true
    h.mock(eventStream, 'start')
    const removeMock = h.mock(cache, 'remove')
    const emitMock = h.mock(eventBus, 'emit')

    await broadcastSubscriber.init('foo-id', 'bar-organization-id')
    eventStream.dispatch({ id: '1', name: 'playlist.content_changed', data: '{"playlist_id":"bar-id"}' })

    expect(removeMock).toHaveBeenCalledWith(['playlist.songs', 'bar-id'])
    expect(emitMock).toHaveBeenCalledWith('PLAYLIST_CONTENT_CHANGED', 'bar-id')

    eventStream.listeners.clear()
    window.KOEL.server_sent_events = false
  })

  it('passes on that the host ended a listening session', async () => {
    window.KOEL.server_sent_events = true
    h.mock(eventStream, 'start')
    const onEndedMock = h.mock(listenTogetherService, 'onEnded').mockResolvedValue(undefined)

    await broadcastSubscriber.init('foo-id', 'bar-organization-id')
    eventStream.dispatch({ id: '1', name: 'listening_session.ended', data: '{"token":"foo-token","by_host":true}' })

    expect(onEndedMock).toHaveBeenCalledWith('foo-token', { byHost: true })

    eventStream.listeners.clear()
    window.KOEL.server_sent_events = false
  })

  it('announces the progress and outcome of a background scan', async () => {
    window.KOEL.server_sent_events = true
    h.mock(eventStream, 'start')
    const emitMock = h.mock(eventBus, 'emit')

    await broadcastSubscriber.init('foo-id', 'bar-organization-id')
    eventStream.dispatch({ id: '1', name: 'library.scan_progressed', data: '{"scanned":1,"total":2}' })
    eventStream.dispatch({ id: '2', name: 'library.scan_completed', data: '{}' })
    eventStream.dispatch({ id: '3', name: 'library.scan_failed', data: '{}' })

    expect(emitMock).toHaveBeenCalledWith('LIBRARY_SCAN_PROGRESSED', 1, 2)
    expect(emitMock).toHaveBeenCalledWith('LIBRARY_SCAN_COMPLETED')
    expect(emitMock).toHaveBeenCalledWith('LIBRARY_SCAN_FAILED')

    eventStream.listeners.clear()
    window.KOEL.server_sent_events = false
  })

  it("forgets a podcast's episodes when new ones are added", async () => {
    window.KOEL.server_sent_events = true
    h.mock(eventStream, 'start')
    const removeMock = h.mock(cache, 'remove')
    const emitMock = h.mock(eventBus, 'emit')

    await broadcastSubscriber.init('foo-id', 'bar-organization-id')
    eventStream.dispatch({ id: '1', name: 'podcast.episodes_added', data: '{"podcast_id":"bar-id"}' })

    expect(removeMock).toHaveBeenCalledWith(['podcast.episodes', 'bar-id'])
    expect(emitMock).toHaveBeenCalledWith('PODCAST_EPISODES_ADDED', 'bar-id')

    eventStream.listeners.clear()
    window.KOEL.server_sent_events = false
  })
})
