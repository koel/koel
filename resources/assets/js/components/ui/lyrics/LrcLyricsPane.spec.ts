import { afterEach, describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { crossfadeService } from '@/services/crossfadeService'
import Component from './LrcLyricsPane.vue'

describe('lrcLyricsPane.vue', () => {
  const h = createHarness()

  afterEach(() => {
    crossfadeService.state = null
    vi.useRealTimers()
  })

  it('follows the incoming song while crossfading into it', async () => {
    vi.useFakeTimers()
    Element.prototype.scrollTo = vi.fn()

    const incomingAudio = document.createElement('audio')
    Object.defineProperty(incomingAudio, 'currentTime', { value: 12 })

    crossfadeService.state = {
      incomingAudio,
      playable: h.factory('song').make(),
      fadesThroughAudioGraph: false,
      originalVolume: 7,
    }

    const { container } = h.render(Component, {
      props: {
        fontSize: '1rem',
        lyrics: [
          { time: 0, text: 'First line' },
          { time: 10, text: 'Second line' },
          { time: 200, text: 'Last line' },
        ],
      },
    })

    await vi.advanceTimersByTimeAsync(150)

    const lines = [...container.querySelectorAll('p')]
    expect(lines.map(line => line.classList.contains('active'))).toEqual([false, true, false])
  })
})
