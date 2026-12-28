import { describe, expect, it, vi } from 'vite-plus/test'
import { ref, shallowRef } from 'vue'
import { createHarness } from '@/__tests__/TestHarness'
import { assertOpenModal } from '@/__tests__/assertions'
import factory from '@/__tests__/factory'
import { ContextMenuKey } from '@/config/symbols'
import { arrayify } from '@/utils/helpers'
import { eventBus } from '@/utils/eventBus'
import { screen, waitFor } from '@testing-library/vue'
import { downloadService } from '@/services/downloadService'
import { playbackService } from '@/services/QueuePlaybackService'
import { commonStore } from '@/stores/commonStore'
import { playlistStore } from '@/stores/playlistStore'
import { queueStore } from '@/stores/queueStore'
import { playableStore } from '@/stores/playableStore'
import { DialogBoxStub, MessageToasterStub } from '@/__tests__/stubs'
import Router from '@/router'
import EditSongForm from '@/components/playable/EditSongForm.vue'
import CreateEmbedForm from '@/components/embed/CreateEmbedForm.vue'
import CreatePlaylistForm from '@/components/playlist/CreatePlaylistForm.vue'

const openModalMock = vi.fn()

vi.mock('@/composables/useModal', () => ({
  useModal: () => ({
    openModal: openModalMock,
  }),
}))

const togglePlayablesOfflineMock = vi.fn()
const isCachedMock = vi.fn().mockReturnValue(false)

vi.mock('@/composables/useOfflinePlayback', () => ({
  useOfflinePlayback: () => ({
    swReady: ref(true),
    togglePlayablesOffline: togglePlayablesOfflineMock,
    isCached: isCachedMock,
  }),
}))

import Component from './PlayableContextMenu.vue'

// Mock service worker controller so offline menu items show up
Object.defineProperty(navigator, 'serviceWorker', {
  value: { controller: { postMessage: vi.fn() }, addEventListener: vi.fn() },
  writable: true,
  configurable: true,
})

describe('playableContextMenu.vue', () => {
  const h = createHarness({
    beforeEach: () => {
      queueStore.state.playables = []
      openModalMock.mockClear()
      togglePlayablesOfflineMock.mockClear()
      isCachedMock.mockReturnValue(false)
    },
  })

  const renderComponent = async (playables?: MaybeArray<Playable>) => {
    playables = playables ? arrayify(playables) : h.factory('song').make(5)

    const rendered = h.render(Component, {
      props: {
        playables,
      },
    })

    await h.tick(2)

    return {
      ...rendered,
      playables,
    }
  }

  const fillQueue = () => {
    queueStore.state.playables = h.factory('song').make(5)
    playableStore.syncWithVault(queueStore.state.playables)
    queueStore.state.playables[2].playback_state = 'Playing'
  }

  it('plays', async () => {
    h.createAudioPlayer()

    const playMock = h.mock(playbackService, 'play')
    const song = h.factory('song').make({ playback_state: 'Stopped' })
    await renderComponent(song)

    await h.user.click(screen.getByText('Play'))

    expect(playMock).toHaveBeenCalledWith(song)
  })

  it('offers only playing a song the user may play only through a Listen Together session', async () => {
    h.createAudioPlayer()

    const playMock = h.mock(playbackService, 'play')
    const song = h.factory('song').make({ playback_state: 'Stopped', only_through_session: true })
    await renderComponent(song)

    expect(screen.getAllByRole('menuitem')).toHaveLength(1)

    await h.user.click(screen.getByRole('menuitem'))

    expect(playMock).toHaveBeenCalledWith(song)
  })

  it('offers tags for songs only', async () => {
    const { unmount } = await renderComponent(h.factory('song').make(2))

    screen.getByText('Tags…')

    unmount()
    await renderComponent(h.factory('episode').make())

    expect(screen.queryByText('Tags…')).toBeNull()
  })

  it('plays multiple', async () => {
    h.createAudioPlayer()

    const queueAndPlayMock = h.mock(playbackService, 'queueAndPlay')
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('Play'))

    expect(queueAndPlayMock).toHaveBeenCalledWith(playables)
  })

  it('shuffles multiple', async () => {
    h.createAudioPlayer()

    const queueAndPlayMock = h.mock(playbackService, 'queueAndPlay')
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('Shuffle'))

    expect(queueAndPlayMock).toHaveBeenCalledWith(playables, true)
  })

  it('pauses playback', async () => {
    h.createAudioPlayer()

    const pauseMock = h.mock(playbackService, 'pause')
    await renderComponent(h.factory('song').make({ playback_state: 'Playing' }))

    await h.user.click(screen.getByText('Pause'))

    expect(pauseMock).toHaveBeenCalled()
  })

  it('resumes playback', async () => {
    h.createAudioPlayer()

    const resumeMock = h.mock(playbackService, 'resume')
    await renderComponent(h.factory('song').make({ playback_state: 'Paused' }))

    await h.user.click(screen.getByText('Play'))

    expect(resumeMock).toHaveBeenCalled()
  })

  it('goes to album details screen', async () => {
    const goMock = h.mock(Router, 'go')
    const song = h.factory('song').make()
    await renderComponent(song)

    await h.user.click(screen.getByText(song.album_name))

    expect(goMock).toHaveBeenCalledWith(`/#/albums/${song.album_id}`)
  })

  it('goes to artist details screen', async () => {
    const goMock = h.mock(Router, 'go')
    const song = h.factory('song').make()
    await renderComponent(song)

    await h.user.click(screen.getByText(song.artist_name))

    expect(goMock).toHaveBeenCalledWith(`/#/artists/${song.artist_id}`)
  })

  it('goes to podcast screen', async () => {
    const goMock = h.mock(Router, 'go')
    const episode = h.factory('episode').make()
    await renderComponent(episode)

    await h.user.click(screen.getByText('Podcast'))

    expect(goMock).toHaveBeenCalledWith(`/#/podcasts/${episode.podcast_id}`)
  })

  it('goes to episode description', async () => {
    const goMock = h.mock(Router, 'go')
    const episode = h.factory('episode').make()
    await renderComponent(episode)

    await h.user.click(screen.getByText('Episode'))

    expect(goMock).toHaveBeenCalledWith(`/#/episodes/${episode.id}`)
  })

  it('downloads', async () => {
    const downloadMock = h.mock(downloadService, 'fromPlayables')
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('Download'))

    expect(downloadMock).toHaveBeenCalledWith(playables)
  })

  it('queues', async () => {
    const queueMock = h.mock(queueStore, 'queue')
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('Queue'))

    expect(queueMock).toHaveBeenCalledWith(playables)
  })

  it('queues after current', async () => {
    fillQueue()
    const queueMock = h.mock(queueStore, 'queueAfterCurrent')
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('After Current'))

    expect(queueMock).toHaveBeenCalledWith(playables)
  })

  it('queues to bottom', async () => {
    fillQueue()
    const queueMock = h.mock(queueStore, 'queue')
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('Bottom of Queue'))

    expect(queueMock).toHaveBeenCalledWith(playables)
  })

  it('queues to top', async () => {
    fillQueue()
    const queueMock = h.mock(queueStore, 'queueToTop')
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('Top of Queue'))

    expect(queueMock).toHaveBeenCalledWith(playables)
  })

  it('removes from queue', async () => {
    fillQueue()
    const removeMock = h.mock(queueStore, 'unqueue')

    h.visit('/queue')
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('Remove from Queue'))

    expect(removeMock).toHaveBeenCalledWith(playables)
  })

  it('does not show "Remove from Queue" when not on Queue screen', async () => {
    fillQueue()

    h.visit('/songs')
    await renderComponent()

    expect(screen.queryByText('Remove from Queue')).toBeNull()
  })

  it('favorites', async () => {
    h.visit('/songs')
    const favoriteMock = h.mock(playableStore, 'favorite')
    const playables = h.factory('song').make({ favorite: false }, 3)
    playables[0].favorite = true
    await renderComponent(playables)

    await h.user.click(screen.getByText('Favorite'))

    expect(favoriteMock).toHaveBeenCalledWith(playables)
  })

  it('undoes favorite when all are favorites', async () => {
    h.visit('/songs')
    const undoFavoriteMock = h.mock(playableStore, 'undoFavorite')
    const playables = h.factory('song').make({ favorite: true }, 3)
    await renderComponent(playables)

    await h.user.click(screen.getByText('Undo Favorite'))

    expect(undoFavoriteMock).toHaveBeenCalledWith(playables)
  })

  it('does not have a favorite toggle on Favorites screen', async () => {
    h.visit('/favorites')
    await renderComponent()

    expect(screen.queryByText('Favorite')).toBeNull()
    expect(screen.queryByText('Undo Favorite')).toBeNull()
  })

  it('removes from favorites', async () => {
    const unlikeMock = h.mock(playableStore, 'undoFavorite')

    h.visit('/favorites')
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('Remove from Favorites'))

    expect(unlikeMock).toHaveBeenCalledWith(playables)
  })

  it('lists and adds to existing playlist', async () => {
    playlistStore.state.playlists = h.factory('playlist').make(3)
    const addMock = h.mock(playlistStore, 'addContent')
    h.mock(MessageToasterStub.value, 'success')
    const { playables } = await renderComponent()

    playlistStore.state.playlists.forEach(playlist => screen.getByText(playlist.name))

    await h.user.click(screen.getByText(playlistStore.state.playlists[0].name))

    expect(addMock).toHaveBeenCalledWith(playlistStore.state.playlists[0], playables)
  })

  it('does not list smart playlists', async () => {
    playlistStore.state.playlists = h.factory('playlist').make(3)
    playlistStore.state.playlists.push(factory('playlist').state('smart').make({ name: 'My Smart Playlist' }))

    await renderComponent()

    expect(screen.queryByText('My Smart Playlist')).toBeNull()
  })

  it('removes from playlist', async () => {
    const playlist = h.factory('playlist').make()
    playlistStore.state.playlists.push(playlist)

    h.visit(`/playlists/${playlist.id}`)
    const { playables } = await renderComponent()

    const removeContentMock = h.mock(playlistStore, 'removeContent')
    const emitMock = h.mock(eventBus, 'emit')

    await h.user.click(screen.getByText('Remove from Playlist'))

    await waitFor(() => {
      expect(removeContentMock).toHaveBeenCalledWith(playlist, playables)
      expect(emitMock).toHaveBeenCalledWith('PLAYLIST_CONTENT_REMOVED', playlist, playables)
    })
  })

  it('does not have an option to remove from playlist if not on Playlist screen', async () => {
    h.visit('/songs')
    await renderComponent()

    expect(screen.queryByText('Remove from Playlist')).toBeNull()
  })

  it('allows edit songs if current user is admin', async () => {
    h.actingAsAdmin()
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('Edit…'))

    await assertOpenModal(openModalMock, EditSongForm, { songs: playables as Song[], initialTab: 'details' })
  })

  it('does not allow edit songs if current user is not admin', async () => {
    h.actingAsUser()
    await renderComponent()
    expect(screen.queryByText('Edit…')).toBeNull()
  })

  it('has an option to copy shareable URL in Community edition', async () => {
    await renderComponent(h.factory('song').make())
    screen.getByText('Copy URL')
  })

  it('has an option to copy shareable URL if song is public in Plus edition', async () => {
    await h.withPlusEdition(async () => {
      await renderComponent(h.factory('song').make({ is_public: true }))
      screen.getByText('Copy URL')
    })
  })

  it('does not have an option to share if song is private in Plus edition', async () => {
    await h.withPlusEdition(async () => {
      await renderComponent(h.factory('song').make({ is_public: false }))
      expect(screen.queryByText('Copy URL')).toBeNull()
    })
  })

  it('hides songs in Plus edition', async () => {
    await h.withPlusEdition(async () => {
      const songs = h.factory('song').make(2)
      const hideMock = h.mock(playableStore, 'hideSongs').mockResolvedValue(undefined)
      await renderComponent(songs)

      await h.user.click(screen.getByText('Hide'))

      expect(hideMock).toHaveBeenCalledWith(songs)
    })
  })

  it('unhides songs that are all hidden in Plus edition', async () => {
    await h.withPlusEdition(async () => {
      const songs = h.factory('song').make({ hidden: true }, 2)
      const unhideMock = h.mock(playableStore, 'unhideSongs').mockResolvedValue(undefined)
      await renderComponent(songs)

      await h.user.click(screen.getByText('Unhide'))

      expect(unhideMock).toHaveBeenCalledWith(songs)
    })
  })

  it('deletes song', async () => {
    const confirmMock = h.mock(DialogBoxStub.value, 'confirm', true)
    const toastMock = h.mock(MessageToasterStub.value, 'promise')
    const deleting = Promise.resolve()
    const deleteMock = h.mock(playableStore, 'deleteSongsFromFilesystem').mockReturnValue(deleting)
    h.actingAsAdmin()
    const { playables } = await renderComponent()

    const emitMock = h.mock(eventBus, 'emit')

    await h.user.click(screen.getByText('Delete from Filesystem'))

    await waitFor(() => {
      expect(confirmMock).toHaveBeenCalled()
      expect(deleteMock).toHaveBeenCalledWith(playables)
      expect(toastMock).toHaveBeenCalledWith(deleting, expect.anything())
      expect(emitMock).toHaveBeenCalledWith('SONGS_DELETED', playables)
    })
  })

  it('does not have an option to delete songs if current user is not admin', async () => {
    h.actingAsUser()
    await renderComponent()
    expect(screen.queryByText('Delete from Filesystem')).toBeNull()
  })

  it('creates playlist from selected songs', async () => {
    h.actingAsUser()
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('New Playlist…'))

    await assertOpenModal(openModalMock, CreatePlaylistForm, { folder: null, playables })
  })

  it('makes songs private', async () =>
    await h.withPlusEdition(async () => {
      const user = h.factory('user').state('current').make() as CurrentUser
      const songs = h.factory('song').make(
        {
          is_public: true,
          owner_id: user.id,
        },
        5,
      )

      h.actingAsUser(user)

      const toastMock = h.mock(MessageToasterStub.value, 'promise')
      await renderComponent(songs)
      const privatizeMock = h.mock(playableStore, 'privatizeSongs').mockResolvedValue(songs.map(song => song.id))

      await h.user.click(screen.getByText('Mark as Private'))

      expect(privatizeMock).toHaveBeenCalledWith(songs)
      expect(toastMock).toHaveBeenCalledWith(privatizeMock.mock.results[0].value, expect.anything())
    }))

  it('makes songs public', async () =>
    await h.withPlusEdition(async () => {
      const user = h.factory('user').state('current').make() as CurrentUser
      const songs = h.factory('song').make(
        {
          is_public: false,
          owner_id: user.id,
        },
        5,
      )

      h.actingAsUser(user)

      const toastMock = h.mock(MessageToasterStub.value, 'promise')
      await renderComponent(songs)
      const publicizeMock = h.mock(playableStore, 'publicizeSongs').mockResolvedValue(songs.map(song => song.id))

      await h.user.click(screen.getByText('Unmark as Private'))

      expect(publicizeMock).toHaveBeenCalledWith(songs)
      expect(toastMock).toHaveBeenCalledWith(publicizeMock.mock.results[0].value, expect.anything())
    }))

  it('does not have an option to make songs public or private if current user is not owner', async () => {
    await h.withPlusEdition(async () => {
      const user = h.factory('user').state('current').make() as CurrentUser
      const owner = h.factory('user').make()
      const songs = h.factory('song').make(
        {
          is_public: false,
          owner_id: owner.id,
        },
        5,
      )

      h.actingAsUser(user)

      await renderComponent(songs)

      expect(screen.queryByText('Unmark as Private')).toBeNull()
      expect(screen.queryByText('Mark as Private')).toBeNull()
    })
  })

  it('has both options to make public and private if songs have mixed visibilities', async () => {
    await h.withPlusEdition(async () => {
      const owner = h.factory('user').state('current').make() as CurrentUser
      const songs = h
        .factory('song')
        .make(
          {
            is_public: false,
            owner_id: owner.id,
          },
          2,
        )
        .concat(
          ...h.factory('song').make(
            {
              is_public: true,
              owner_id: owner.id,
            },
            3,
          ),
        )

      h.actingAsUser(owner)
      await renderComponent(songs)

      screen.getByText('Unmark as Private')
      screen.getByText('Mark as Private')
    })
  })

  it('does not have an option to make songs public or private or Community edition', async () => {
    const owner = h.factory('user').state('current').make() as CurrentUser
    const songs = h.factory('song').make(
      {
        is_public: false,
        owner_id: owner.id,
      },
      5,
    )

    h.actingAsUser(owner)
    await renderComponent(songs)

    expect(screen.queryByText('Unmark as Private')).toBeNull()
    expect(screen.queryByText('Mark as Private')).toBeNull()
  })

  it('requests the embed form', async () => {
    const { playables } = await renderComponent(h.factory('song').make())
    await h.user.click(screen.getByText('Embed…'))

    await assertOpenModal(openModalMock, CreateEmbedForm, { embeddable: playables[0] })
  })

  it('does not have an option to embed when embedding is disabled', async () => {
    commonStore.state.allows_embedding = false
    await renderComponent(h.factory('song').make())

    expect(screen.queryByText('Embed…')).toBeNull()
  })

  it('makes songs available offline', async () => {
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('Make Available Offline'))

    expect(togglePlayablesOfflineMock).toHaveBeenCalledWith(playables)
  })

  it('does not show offline option for episodes', async () => {
    await renderComponent(h.factory('episode').make())
    expect(screen.queryByText('Make Available Offline')).toBeNull()
  })

  it('removes offline versions when all songs are cached', async () => {
    isCachedMock.mockReturnValue(true)
    const { playables } = await renderComponent()

    await h.user.click(screen.getByText('Remove Offline Versions'))

    expect(togglePlayablesOfflineMock).toHaveBeenCalledWith(playables)
  })

  it('links to MusicBrainz', async () => {
    commonStore.state.uses_musicbrainz = true
    const openMock = h.mock(window, 'open')
    const song = h.factory('song').make()

    await renderComponent(song)
    await h.user.click(screen.getByText('View on MusicBrainz'))

    expect(openMock).toHaveBeenCalledWith(`https://musicbrainz.org/recording/${song.mbid}`, '_blank')
  })

  it('does not link to MusicBrainz when MusicBrainz is disabled', async () => {
    commonStore.state.uses_musicbrainz = false
    await renderComponent(h.factory('song').make())

    expect(screen.queryByText('View on MusicBrainz')).toBeNull()
  })

  it('does not link to MusicBrainz when the song has no identifier', async () => {
    commonStore.state.uses_musicbrainz = true
    await renderComponent(h.factory('song').make({ mbid: null }))

    expect(screen.queryByText('View on MusicBrainz')).toBeNull()
  })

  it('does not link to MusicBrainz when multiple playables are selected', async () => {
    commonStore.state.uses_musicbrainz = true
    await renderComponent(h.factory('song').make(3))

    expect(screen.queryByText('View on MusicBrainz')).toBeNull()
  })

  it('closes the menu after rating', async () => {
    h.mock(playableStore, 'rate')
    const menu = shallowRef<any>({ component: Component, position: { top: 0, left: 0 } })
    const song = h.factory('song').make({ rating: 0 })

    h.render(Component, {
      props: { playables: [song] },
      global: { provide: { [ContextMenuKey as symbol]: menu } },
    })

    await h.tick(2)
    await h.user.click(screen.getByRole('radio', { name: 'Rate 4 of 5' }))

    expect(menu.value.component).toBeNull()
  })
})
