import { describe, expect, it } from 'vite-plus/test'
import { defineComponent } from 'vue'
import { screen, waitFor } from '@testing-library/vue'
import { createHarness } from '@/__tests__/TestHarness'
import { playbackService } from '@/services/QueuePlaybackService'
import { tagStore } from '@/stores/tagStore'
import Component from './TagSongsScreen.vue'

describe('tagSongsScreen.vue', () => {
  const h = createHarness()

  it('pages in more songs and fetches them again when sorted', async () => {
    const tag = h.factory('tag').make()
    tagStore.state.tags = [tag]
    h.mock(tagStore, 'fetchOne').mockResolvedValue({ ...tag, song_count: 2, length: 300 })
    const paginateMock = h
      .mock(tagStore, 'paginateSongs')
      .mockResolvedValue({ items: h.factory('song').make(2), nextCursor: 'next-token' })

    h.visit(`tags/${tag.id}/songs`).render(Component, {
      global: {
        stubs: {
          SongListControls: h.stub('song-list-controls'),
          SongList: defineComponent({
            emits: ['sort', 'scrolled-to-end'],
            template: `<div data-testid="song-list">
              <button @click="$emit('scrolled-to-end')">more</button>
              <button @click="$emit('sort', 'album_name', 'desc')">sort</button>
            </div>`,
          }),
        },
      },
    })

    await waitFor(() => screen.getByTestId('song-list'))
    expect(paginateMock).toHaveBeenCalledWith(tag.id, { sort: 'title', order: 'asc', cursor: '' })

    await h.user.click(screen.getByRole('button', { name: 'more' }))
    expect(paginateMock).toHaveBeenCalledWith(tag.id, { sort: 'title', order: 'asc', cursor: 'next-token' })

    await h.user.click(screen.getByRole('button', { name: 'sort' }))
    expect(paginateMock).toHaveBeenCalledWith(tag.id, { sort: 'album_name', order: 'desc', cursor: '' })
  })

  it('plays all songs of the tag at random', async () => {
    h.createAudioPlayer()

    const tag = h.factory('tag').make()
    tagStore.state.tags = [tag]
    h.mock(tagStore, 'fetchOne').mockResolvedValue({ ...tag, song_count: 2, length: 300 })
    h.mock(tagStore, 'paginateSongs').mockResolvedValue({ items: h.factory('song').make(2), nextCursor: null })
    const songs = h.factory('song').make(2)
    const queueMock = h.mock(tagStore, 'fetchSongsToQueue').mockResolvedValue(songs)
    const playMock = h.mock(playbackService, 'queueAndPlay')

    h.visit(`tags/${tag.id}/songs`).render(Component, {
      global: {
        stubs: {
          SongList: h.stub('song-list'),
          SongListControls: defineComponent({
            emits: ['play-all'],
            template: `<button @click="$emit('play-all', true)">shuffle</button>`,
          }),
        },
      },
    })

    await h.user.click(await screen.findByRole('button', { name: 'shuffle' }))

    await waitFor(() => expect(playMock).toHaveBeenCalledWith(songs, false))
    expect(queueMock).toHaveBeenCalledWith(tag.id, true)
  })
})
