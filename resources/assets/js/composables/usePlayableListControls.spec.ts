import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { usePlayableListControls } from './usePlayableListControls'

describe('usePlayableListControls', () => {
  createHarness()

  it('enables clearQueue only for Queue screen', () => {
    expect(usePlayableListControls('Queue').config.clearQueue).toBe(true)
    expect(usePlayableListControls('Album').config.clearQueue).toBe(false)
  })

  it('enables refresh only for Playlist and Songs screens', () => {
    expect(usePlayableListControls('Playlist').config.refresh).toBe(true)
    expect(usePlayableListControls('Songs').config.refresh).toBe(true)
    expect(usePlayableListControls('Album').config.refresh).toBe(false)
  })

  it('enables filter for supported screens', () => {
    expect(usePlayableListControls('Queue').config.filter).toBe(true)
    expect(usePlayableListControls('Artist').config.filter).toBe(true)
    expect(usePlayableListControls('Favorites').config.filter).toBe(true)
  })

  it('accepts config overrides as object', () => {
    const { config } = usePlayableListControls('Album', { clearQueue: true })
    expect(config.clearQueue).toBe(true)
  })

  it('accepts config overrides as function', () => {
    const { config } = usePlayableListControls('Album', () => ({ clearQueue: true }))
    expect(config.clearQueue).toBe(true)
  })
})
