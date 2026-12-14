import { describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { assertOpenModal } from '@/__tests__/assertions'
import factory from '@/__tests__/factory'
import { MessageToasterStub } from '@/__tests__/stubs'
import { screen, waitFor } from '@testing-library/vue'
import { commonStore } from '@/stores/commonStore'
import { queueStore } from '@/stores/queueStore'
import { playableStore } from '@/stores/playableStore'
import { userStore } from '@/stores/userStore'
import { playbackService } from '@/services/QueuePlaybackService'
import Router from '@/router'
import { playlistStore } from '@/stores/playlistStore'
import EditPlaylistForm from '@/components/playlist/EditPlaylistForm.vue'
import EditSmartPlaylistForm from '@/components/playlist/smart-playlist/EditSmartPlaylistForm.vue'
import PlaylistCollaborationModal from '@/components/playlist/PlaylistCollaborationModal.vue'
import CreateEmbedForm from '@/components/embed/CreateEmbedForm.vue'
import { playlistRadioService } from '@/services/playlistRadioService'
import { copyText } from '@/utils/helpers'

const openModalMock = vi.fn()

vi.mock('@/utils/helpers', async original => {
  const mod = await original<typeof import('@/utils/helpers')>()
  return { ...mod, copyText: vi.fn() }
})

vi.mock('@/composables/useModal', () => ({
  useModal: () => ({
    openModal: openModalMock,
  }),
}))

import Component from './PlaylistContextMenu.vue'

describe('playlistContextMenu.vue', () => {
  const h = createHarness({
    beforeEach: () => {
      queueStore.state.playables = []
      openModalMock.mockClear()
    },
  })

  const renderComponent = async (playlist: Playlist, user: CurrentUser | null = null) => {
    if (!vi.isMockFunction(playableStore.fetchForPlaylist)) {
      h.mock(playableStore, 'fetchForPlaylist').mockResolvedValue([])
    }

    user = user || (h.factory('user').state('current').make() as CurrentUser)

    userStore.state.current = user

    const rendered = h.render(Component, {
      props: {
        playlist,
      },
    })

    await h.tick(2)

    return {
      ...rendered,
      playlist,
      user,
    }
  }

  const makeEditablePlaylist = (overrides: Partial<Playlist> = {}) =>
    h.factory('playlist').make({ permissions: { edit: true, delete: false }, ...overrides })

  const makeDeletablePlaylist = (overrides: Partial<Playlist> = {}) =>
    h.factory('playlist').make({ permissions: { edit: false, delete: true }, ...overrides })

  it('edits a standard playlist', async () => {
    const { playlist } = await renderComponent(makeEditablePlaylist())

    await h.user.click(screen.getByText('Edit…'))

    await assertOpenModal(openModalMock, EditPlaylistForm, { playlist })
  })

  it('edits a smart playlist', async () => {
    const { playlist } = await renderComponent(
      factory('playlist')
        .state('smart')
        .make({ permissions: { edit: true, delete: false } }),
    )

    await h.user.click(screen.getByText('Edit…'))

    await assertOpenModal(openModalMock, EditSmartPlaylistForm, { playlist })
  })

  it('deletes a playlist', async () => {
    const deleteMock = h.mock(playlistStore, 'delete')
    const { playlist } = await renderComponent(makeDeletablePlaylist())

    await h.user.click(screen.getByText('Delete'))

    expect(deleteMock).toHaveBeenCalledWith(playlist)
  })

  it('hides Edit when only delete is permitted', async () => {
    await renderComponent(makeDeletablePlaylist())

    expect(screen.queryByText('Edit…')).toBeNull()
  })

  it('hides Delete when only edit is permitted', async () => {
    await renderComponent(makeEditablePlaylist())

    expect(screen.queryByText('Delete')).toBeNull()
  })

  it('plays', async () => {
    h.createAudioPlayer()

    const songs = h.factory('song').make(3)
    const fetchMock = h.mock(playableStore, 'fetchForPlaylist').mockResolvedValue(songs)
    const queueMock = h.mock(playbackService, 'queueAndPlay')
    const goMock = h.mock(Router, 'go')
    const { playlist } = await renderComponent(h.factory('playlist').make())

    await h.user.click(screen.getByText('Play'))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(playlist)
      expect(queueMock).toHaveBeenCalledWith(songs, false)
      expect(goMock).toHaveBeenCalledWith('/#/queue')
    })
  })

  it('warns if attempting to play an empty playlist', async () => {
    h.createAudioPlayer()

    const fetchMock = h.mock(playableStore, 'fetchForPlaylist').mockResolvedValue([])
    const queueMock = h.mock(playbackService, 'queueAndPlay')
    const goMock = h.mock(Router, 'go')
    const warnMock = h.mock(MessageToasterStub.value, 'warning')

    const { playlist } = await renderComponent(h.factory('playlist').make())

    await h.user.click(screen.getByText('Play'))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(playlist)
      expect(queueMock).not.toHaveBeenCalled()
      expect(goMock).not.toHaveBeenCalled()
      expect(warnMock).toHaveBeenCalledWith('The playlist is empty.')
    })
  })

  it('shuffles', async () => {
    h.createAudioPlayer()

    const songs = h.factory('song').make(3)
    const fetchMock = h.mock(playableStore, 'fetchForPlaylist').mockResolvedValue(songs)
    const queueMock = h.mock(playbackService, 'queueAndPlay')
    const goMock = h.mock(Router, 'go')
    const { playlist } = await renderComponent(h.factory('playlist').make())

    await h.user.click(screen.getByText('Shuffle'))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(playlist)
      expect(queueMock).toHaveBeenCalledWith(songs, true)
      expect(goMock).toHaveBeenCalledWith('/#/queue')
    })
  })

  it('warns if attempting to shuffle an empty playlist', async () => {
    h.createAudioPlayer()

    const fetchMock = h.mock(playableStore, 'fetchForPlaylist').mockResolvedValue([])
    const queueMock = h.mock(playbackService, 'queueAndPlay')
    const goMock = h.mock(Router, 'go')
    const warnMock = h.mock(MessageToasterStub.value, 'warning')

    const { playlist } = await renderComponent(h.factory('playlist').make())

    await h.user.click(screen.getByText('Shuffle'))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(playlist)
      expect(queueMock).not.toHaveBeenCalled()
      expect(goMock).not.toHaveBeenCalled()
      expect(warnMock).toHaveBeenCalledWith('The playlist is empty.')
    })
  })

  it('queues', async () => {
    h.createAudioPlayer()

    const songs = h.factory('song').make(3)
    const fetchMock = h.mock(playableStore, 'fetchForPlaylist').mockResolvedValue(songs)
    const queueMock = h.mock(queueStore, 'queueAfterCurrent')
    const toastMock = h.mock(MessageToasterStub.value, 'success')
    const { playlist } = await renderComponent(h.factory('playlist').make())

    await h.user.click(screen.getByText('Add to Queue'))

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(playlist)
      expect(queueMock).toHaveBeenCalledWith(songs)
      expect(toastMock).toHaveBeenCalledWith('Playlist added to queue.')
    })
  })

  it('does not have an option to edit or delete if the playlist is not owned by the current user', async () => {
    const playlist = h.factory('playlist').make({ permissions: { edit: false, delete: false } })
    await renderComponent(playlist, h.factory('user').state('current').make() as CurrentUser)

    expect(screen.queryByText('Edit…')).toBeNull()
    expect(screen.queryByText('Delete')).toBeNull()
  })

  it('opens collaboration form', async () =>
    await h.withPlusEdition(async () => {
      const { playlist } = await renderComponent(h.factory('playlist').make())

      await h.user.click(screen.getByText('Collaborate…'))

      await assertOpenModal(openModalMock, PlaylistCollaborationModal, { playlist })
    }))

  it('requests the embed form', async () => {
    const { playlist } = await renderComponent(h.factory('playlist').make())
    await h.user.click(screen.getByText('Embed…'))

    await assertOpenModal(openModalMock, CreateEmbedForm, { embeddable: playlist })
  })

  it('does not have an option to embed when embedding is disabled', async () => {
    commonStore.state.allows_embedding = false
    await renderComponent(h.factory('playlist').make())

    expect(screen.queryByText('Embed…')).toBeNull()
  })

  const renderForOwner = async (playlist: Playlist, link: string | null) => {
    playlistRadioService.state.links = {}
    const fetchLinkMock = h.mock(playlistRadioService, 'fetchLink').mockImplementation(async () => {
      playlistRadioService.state.links[playlist.id] = link
      return link
    })

    await renderComponent(playlist, h.factory('user').state('current').make({ id: playlist.owner_id }) as CurrentUser)

    return { fetchLinkMock }
  }

  it('lets the owner broadcast the playlist as radio and copies the link', async () => {
    const playlist = h.factory('playlist').make()
    const { fetchLinkMock } = await renderForOwner(playlist, null)
    const startMock = h.mock(playlistRadioService, 'start').mockResolvedValue('https://koel.test/radio/abc')

    await h.user.click(screen.getByText('Broadcast as Radio'))

    expect(fetchLinkMock).toHaveBeenCalledWith(playlist)
    await waitFor(() => {
      expect(startMock).toHaveBeenCalledWith(playlist)
      expect(copyText).toHaveBeenCalledWith('https://koel.test/radio/abc')
    })
  })

  it('does not offer broadcasting a playlist already on air', async () => {
    await renderForOwner(h.factory('playlist').make(), 'https://koel.test/radio/abc')

    expect(screen.queryByText('Broadcast as Radio')).toBeNull()
  })

  it('lets the owner copy the link of a playlist on air', async () => {
    const startMock = h.mock(playlistRadioService, 'start')
    await renderForOwner(h.factory('playlist').make(), 'https://koel.test/radio/abc')

    await h.user.click(screen.getByText('Copy Radio Link'))

    await waitFor(() => expect(copyText).toHaveBeenCalledWith('https://koel.test/radio/abc'))
    expect(startMock).not.toHaveBeenCalled()
  })

  it('does not offer copying the radio link of a playlist off air', async () => {
    await renderForOwner(h.factory('playlist').make(), null)

    expect(screen.queryByText('Copy Radio Link')).toBeNull()
  })

  it('does not let others broadcast the playlist as radio', async () => {
    const fetchLinkMock = h.mock(playlistRadioService, 'fetchLink')
    await renderComponent(h.factory('playlist').make())

    expect(screen.queryByText('Broadcast as Radio')).toBeNull()
    expect(screen.queryByText('Copy Radio Link')).toBeNull()
    expect(fetchLinkMock).not.toHaveBeenCalled()
  })
})
