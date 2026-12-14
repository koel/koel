import { afterEach, describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { preferenceStore as preferences } from '@/stores/preferenceStore'
import { queueStore } from '@/stores/queueStore'
import { playbackSpeedService } from '@/services/playbackSpeedService'

describe('playbackSpeedService', () => {
  const h = createHarness()

  afterEach(() => {
    queueStore.state.isShared = false
    preferences.temporary.music_playback_speed = 1
  })

  it('plays songs at the user’s speed', () => {
    preferences.temporary.music_playback_speed = 1.5

    expect(playbackSpeedService.getSpeed(h.factory('song').make())).toBe(1.5)
  })

  it('plays songs at normal speed in a Listen Together session', () => {
    preferences.temporary.music_playback_speed = 1.5
    queueStore.state.isShared = true

    expect(playbackSpeedService.getSpeed(h.factory('song').make())).toBe(1)
  })
})
