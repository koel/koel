import { afterEach, describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { http } from '@/services/http'
import { playlistStore } from '@/stores/playlistStore'
import { playableStore } from '@/stores/playableStore'
import { podcastStore } from '@/stores/podcastStore'
import { radioStationStore } from '@/stores/radioStationStore'
import { AiReplyError, aiService } from './aiService'

describe('aiService', () => {
  const h = createHarness()

  describe('prompt', () => {
    const streamedBody = (...events: string[]) =>
      new ReadableStream<Uint8Array>({
        start(controller) {
          events.forEach(event => controller.enqueue(new TextEncoder().encode(event)))
          controller.close()
        },
      })

    afterEach(() => {
      aiService.conversationId = null
    })

    it('streams the reply text as it comes and resolves with the whole reply', async () => {
      const reply: AiResponse = { message: 'Sure, jazz.', action: null, conversation_id: 'conv-1', data: {} }
      const postMock = h
        .mock(http, 'postForStream')
        .mockResolvedValue(
          streamedBody(
            'event: text\ndata: {"text":"Sure, "}\n\n',
            'event: text\ndata: {"text":"jazz."}\n\n',
            `event: reply\ndata: ${JSON.stringify(reply)}\n\n`,
          ),
        )
      aiService.conversationId = 'conv-existing'
      const onText = vi.fn()

      const result = await aiService.prompt('Play jazz', { songId: 'song-1' }, onText)

      expect(postMock).toHaveBeenCalledWith('ai/prompt', {
        prompt: 'Play jazz',
        current_song_id: 'song-1',
        current_radio_station_id: undefined,
        conversation_id: 'conv-existing',
      })
      expect(onText.mock.calls).toEqual([['Sure, '], ['jazz.']])
      expect(result).toEqual(reply)
    })

    it('fails with the reason the server streamed', async () => {
      h.mock(http, 'postForStream').mockResolvedValue(
        streamedBody('event: failure\ndata: {"message":"The key was rejected."}\n\n'),
      )

      await expect(aiService.prompt('Play jazz')).rejects.toStrictEqual(new AiReplyError('The key was rejected.'))
    })
  })

  describe('handleResponse', () => {
    it('handles play_songs action', () => {
      const songs = h.factory('song').make(3)
      const response: AiResponse = {
        message: 'Playing 3 songs.',
        action: 'play_songs',
        conversation_id: 'conv-1',
        data: { songs, queue: false },
      }

      const result = aiService.handleResponse(response)

      expect(result.action).toBe('play_songs')
      expect(result.message).toBe('Playing 3 songs.')

      if (result.action === 'play_songs') {
        expect(result.resource).toEqual(songs)
        expect(result.queue).toBe(false)
      }
    })

    it('handles play_songs with queue flag', () => {
      const songs = h.factory('song').make(2)
      const response: AiResponse = {
        message: 'Added to queue.',
        action: 'play_songs',
        conversation_id: null,
        data: { songs, queue: true },
      }

      const result = aiService.handleResponse(response)

      if (result.action === 'play_songs') {
        expect(result.queue).toBe(true)
      }
    })

    it('handles create_smart_playlist action', () => {
      const playlist = h.factory('playlist').make()
      h.mock(playlistStore, 'setupSmartPlaylist')

      const response: AiResponse = {
        message: 'Playlist created.',
        action: 'create_smart_playlist',
        conversation_id: null,
        data: { playlist },
      }

      const result = aiService.handleResponse(response)

      expect(result.action).toBe('create_smart_playlist')
      expect(playlistStore.setupSmartPlaylist).toHaveBeenCalled()
    })

    it('handles add_radio_station action', () => {
      const station = h.factory('radio-station').make()
      h.mock(radioStationStore, 'sync').mockReturnValue([station])

      const response: AiResponse = {
        message: 'Station added.',
        action: 'add_radio_station',
        conversation_id: null,
        data: { station },
      }

      const result = aiService.handleResponse(response)

      expect(result.action).toBe('add_radio_station')
      expect(radioStationStore.sync).toHaveBeenCalledWith(station)
    })

    it('handles add_podcast action', () => {
      const podcast = h.factory('podcast').make()
      podcastStore.state.podcasts = []

      const result = aiService.handleResponse({
        message: 'Subscribed.',
        action: 'add_podcast',
        conversation_id: null,
        data: { podcast },
      })

      expect(result).toMatchObject({ action: 'add_podcast', resource: podcast })
      expect(podcastStore.state.podcasts).toEqual([podcast])
    })

    it('handles play_episode action', () => {
      const episode = h.factory('episode').make()
      h.mock(playableStore, 'syncWithVault').mockReturnValue([episode])

      const result = aiService.handleResponse({
        message: 'Continuing.',
        action: 'play_episode',
        conversation_id: null,
        data: { episode, position: 600 },
      })

      expect(result).toMatchObject({ action: 'play_episode', resource: { episode, position: 600 } })
      expect(playableStore.syncWithVault).toHaveBeenCalledWith(episode)
    })

    it('handles add_to_favorites action', () => {
      const songs = h.factory('song').make(2)
      h.mock(playableStore, 'syncWithVault').mockReturnValue(songs)

      const response: AiResponse = {
        message: 'Added to favorites.',
        action: 'add_to_favorites',
        conversation_id: null,
        data: { type: 'playable', songs },
      }

      const result = aiService.handleResponse(response)

      expect(result.action).toBe('add_to_favorites')
    })

    it('handles show_lyrics action', () => {
      const response: AiResponse = {
        message: 'Here are the lyrics:',
        action: 'show_lyrics',
        conversation_id: null,
        data: { lyrics: 'Is this the real life\nIs this just fantasy' },
      }

      const result = aiService.handleResponse(response)

      expect(result.action).toBe('show_lyrics')
      expect(result.message).toContain('Is this the real life')
    })

    it('handles null action', () => {
      const response: AiResponse = {
        message: 'I cannot do that.',
        action: null,
        conversation_id: null,
        data: {},
      }

      const result = aiService.handleResponse(response)

      expect(result.action).toBeNull()
      expect(result.message).toBe('I cannot do that.')
    })

    it('updates conversation ID from response', () => {
      aiService.conversationId = null

      aiService.handleResponse({
        message: 'Done.',
        action: null,
        conversation_id: 'new-conv',
        data: {},
      })

      expect(aiService.conversationId).toBe('new-conv')
      aiService.conversationId = null
    })
  })
})
