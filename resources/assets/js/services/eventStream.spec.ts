import { afterEach, describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { authService } from '@/services/authService'
import { eventStream } from '@/services/eventStream'

const streamOf = (...chunks: string[]) =>
  new ReadableStream<Uint8Array>({
    start(controller) {
      chunks.forEach(chunk => controller.enqueue(new TextEncoder().encode(chunk)))
      controller.close()
    },
  })

describe('eventStream', () => {
  const h = createHarness()

  afterEach(() => {
    eventStream.listeners.clear()
    eventStream.lastEventId = null
    vi.unstubAllGlobals()
  })

  it('hands each complete event to its listeners, across chunk boundaries', async () => {
    const uploaded = vi.fn()
    const updated = vi.fn()
    eventStream.on('song.uploaded', uploaded).on('app.updated', updated)

    await eventStream.readEvents(
      streamOf(
        ':\n\n',
        'event: song.uploaded\ndata: {"upload_key":"a"}\nid: 7\n\nevent: app.up',
        'dated\ndata: {"build":"b"}\nid: 8\n\n',
      ),
    )

    expect(uploaded).toHaveBeenCalledExactlyOnceWith({ upload_key: 'a' })
    expect(updated).toHaveBeenCalledExactlyOnceWith({ build: 'b' })
    expect(eventStream.lastEventId).toBe('8')
  })

  it('keeps handing out events when a listener fails', async () => {
    const failing = vi.fn(() => {
      throw new Error('Oops')
    })
    const updated = vi.fn()
    h.mock(console, 'error')
    eventStream.on('song.uploaded', failing).on('app.updated', updated)

    await eventStream.readEvents(
      streamOf('event: song.uploaded\ndata: {}\nid: 1\n\n', 'event: app.updated\ndata: {}\nid: 2\n\n'),
    )

    expect(updated).toHaveBeenCalledOnce()
    expect(eventStream.lastEventId).toBe('2')
  })

  it('connects with the API token and resumes after the last event it saw', async () => {
    h.mock(authService, 'getApiToken').mockReturnValue('api-token')
    const fetchMock = vi.fn().mockResolvedValue(new Response(null, { status: 204 }))
    vi.stubGlobal('fetch', fetchMock)
    eventStream.lastEventId = '42'

    await eventStream.connect()

    expect(fetchMock).toHaveBeenCalledWith(`http://test/api/events?browser=${eventStream.browserId}`, {
      headers: {
        Accept: 'text/event-stream',
        Authorization: 'Bearer api-token',
        'Last-Event-ID': '42',
      },
    })
  })

  it('stops reading once the user is logged out', async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(null, { status: 401 }))
    vi.stubGlobal('fetch', fetchMock)

    await eventStream.keepReading()

    expect(fetchMock).toHaveBeenCalledOnce()
  })
})
