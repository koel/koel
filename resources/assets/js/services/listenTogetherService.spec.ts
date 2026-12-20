import { afterEach, describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { HTTPError, http } from '@/services/http'
import { commonStore } from '@/stores/commonStore'
import { queueStore } from '@/stores/queueStore'
import { eventBus } from '@/utils/eventBus'
import { logger } from '@/utils/logger'

const media = Object.assign(new EventTarget(), {
  currentTime: 0,
  duration: 200,
  readyState: 4,
  playbackRate: 1,
  defaultPlaybackRate: 1,
  preservesPitch: true,
  source: null as string | null,
  getAttribute: (name: string) => (name === 'src' ? media.source : null),
  removeAttribute: (name: string) => name === 'src' && (media.source = null),
  load: vi.fn(),
})

const MILLIS_IN_A_MINUTE = 60_000

const playMock = vi.fn()
const pauseMock = vi.fn()
const resumeMock = vi.fn()
const seekToMock = vi.fn()
const stopMock = vi.fn()

vi.mock('@/services/playbackManager', () => ({
  playback: () => ({
    media,
    play: playMock,
    pause: pauseMock,
    resume: resumeMock,
    seekTo: seekToMock,
    stop: stopMock,
  }),
}))

vi.mock('@/services/QueuePlaybackService', () => ({
  playbackService: {
    get media() {
      return media
    },
  },
}))

import { estimateClockOffset, expectedPosition, listenTogetherService as service } from './listenTogetherService'

const settle = async () => {
  for (let i = 0; i < 10; i++) {
    await new Promise(resolve => setTimeout(resolve, 0))
  }
}

const notFound = () => Object.assign(Object.create(HTTPError.prototype), { response: { status: 404 } })

describe('listenTogetherService', () => {
  const h = createHarness({
    beforeEach: () => {
      Object.assign(media, { currentTime: 0, duration: 200, readyState: 4, source: 'https://koel.test/play/song' })
      ;[playMock, pauseMock, resumeMock, seekToMock, stopMock, media.load].forEach(mock => mock.mockReset())
      localStorage.clear()
    },
  })

  afterEach(async () => {
    vi.useRealTimers()
    await settle()

    if (service.state.session) {
      h.mock(http, 'get').mockResolvedValue({ songs: [], current_song: null, playback_position: 0 })
      await service.exit()
    }

    queueStore.state.playables = []
    queueStore.state.currentOutsideQueue = null
  })

  const makeSession = (overrides: Partial<ListeningSession> = {}): ListeningSession => {
    const songs = h
      .factory('song')
      .make(3)
      .map(song => Object.assign(song, { playback_state: 'Stopped' as const }))

    return {
      type: 'listening-sessions',
      token: crypto.randomUUID(),
      code: 'K7QF3M',
      current_song_id: songs[0].id,
      anchor_position: 10,
      anchored_at: Date.now(),
      is_playing: true,
      version: 1,
      server_time: Date.now(),
      songs,
      members: [],
      ...overrides,
    }
  }

  const joinSession = async (overrides: Partial<ListeningSession> = {}) => {
    const session = makeSession(overrides)
    h.mock(http, 'post').mockResolvedValue(session)
    await service.join(session.token)
    queueStore.all[0].playback_state = session.is_playing ? 'Playing' : 'Paused'
    await settle()
    ;[playMock, pauseMock, resumeMock, seekToMock].forEach(mock => mock.mockClear())

    return session
  }

  const mockChanges = (version = 2) => h.mock(http.silently, 'put').mockResolvedValue({ version })

  it('holds the anchor position while paused', () => {
    const session = makeSession({ is_playing: false, anchor_position: 42, anchored_at: 1_000 })

    expect(expectedPosition(session, 61_000)).toBe(42)
  })

  it('moves the anchor position on by the time elapsed while playing', () => {
    const session = makeSession({ anchor_position: 42, anchored_at: 1_000 })

    expect(expectedPosition(session, 4_500)).toBe(45.5)
  })

  it('estimates the clock offset from the middle of the round trip', () => {
    expect(estimateClockOffset(10_500, 1_000, 1_200)).toBe(9_400)
  })

  it('joins a session and plays its current song at the shared position', async () => {
    const session = makeSession()
    const postMock = h.mock(http, 'post').mockResolvedValue(session)

    await service.join(session.token)

    expect(postMock).toHaveBeenCalledWith(`listening-sessions/${session.token}/members`)
    expect(queueStore.state.isShared).toBe(true)
    expect(queueStore.all.map(({ id }) => id)).toEqual(session.songs.map(({ id }) => id))
    expect(playMock).toHaveBeenCalledWith(expect.objectContaining({ id: session.current_song_id }), expect.any(Number))
    expect(playMock.mock.calls[0][1]).toBeGreaterThanOrEqual(10)
    expect(pauseMock).not.toHaveBeenCalled()
  })

  it('joins a session with its code', async () => {
    const session = makeSession()
    const postMock = h.mock(http, 'post').mockResolvedValue(session)

    await service.joinWithCode('K7QF3M')

    expect(postMock).toHaveBeenCalledWith('listening-sessions/join', { code: 'K7QF3M' })
    expect(service.state.session?.token).toBe(session.token)
  })

  it('pauses after joining a paused session', async () => {
    const session = makeSession({ is_playing: false })
    h.mock(http, 'post').mockResolvedValue(session)

    await service.join(session.token)

    expect(playMock).toHaveBeenCalledWith(expect.objectContaining({ id: session.current_song_id }), 10)
    expect(pauseMock).toHaveBeenCalled()
  })

  it('loads the session song at the shared position rather than resuming the user’s own saved position', async () => {
    const session = await joinSession()
    queueStore.all[0].playback_state = 'Paused'
    await settle()
    media.source = null
    h.mock(http, 'get').mockResolvedValue({ ...session, version: 2, is_playing: true })

    await service.refresh()
    await settle()

    expect(resumeMock).not.toHaveBeenCalled()
    expect(playMock).toHaveBeenCalledWith(expect.objectContaining({ id: session.current_song_id }), expect.any(Number))
  })

  it('catches up with the session when the player could only start late', async () => {
    const session = makeSession()
    h.mock(http, 'post').mockResolvedValue(session)
    mockChanges()
    playMock.mockImplementation(async (song: Playable, position: number) => {
      song.playback_state = 'Playing'
      media.currentTime = position
      session.anchored_at -= 30_000
    })

    await service.join(session.token)

    expect(seekToMock.mock.calls[0][0]).toBeGreaterThanOrEqual(40)
  })

  it('reports another song picked while the player was waiting to start', async () => {
    const session = makeSession()
    h.mock(http, 'post').mockResolvedValue(session)
    h.mock(http.silently, 'get').mockResolvedValue(session)
    const putMock = mockChanges()
    playMock.mockImplementation(async () => {
      queueStore.all[1].playback_state = 'Playing'
    })

    await service.join(session.token)
    await settle()

    expect(seekToMock).not.toHaveBeenCalled()
    expect(putMock).toHaveBeenCalledWith(
      `listening-sessions/${session.token}/playback`,
      expect.objectContaining({ song: session.songs[1].id, from_song: session.songs[0].id }),
    )
  })

  it('refreshes only for the session this browser is in', async () => {
    const session = await joinSession()
    const getMock = h.mock(http.silently, 'get').mockResolvedValue(session)

    await service.onUpdated(crypto.randomUUID())
    expect(getMock).not.toHaveBeenCalled()

    await service.onUpdated(session.token)
    expect(getMock).toHaveBeenCalledWith(`listening-sessions/${session.token}`)
  })

  it('reports a local skip from the start of the new song, with the song it skipped from', async () => {
    const session = await joinSession()
    const putMock = mockChanges()
    h.mock(http.silently, 'get').mockResolvedValue(session)
    media.currentTime = 37

    queueStore.all[0].playback_state = 'Stopped'
    queueStore.all[1].playback_state = 'Playing'
    await settle()

    expect(putMock).toHaveBeenCalledWith(`listening-sessions/${session.token}/playback`, {
      song: session.songs[1].id,
      position: 0,
      is_playing: true,
      from_song: session.songs[0].id,
    })
  })

  it('starts the clock of a song it skipped to once the song actually plays', async () => {
    const session = await joinSession()
    const putMock = mockChanges()
    h.mock(http.silently, 'get').mockResolvedValue(session)

    queueStore.all[0].playback_state = 'Stopped'
    queueStore.all[1].playback_state = 'Playing'
    await settle()
    media.currentTime = 0.3
    media.dispatchEvent(new Event('playing'))
    await settle()

    expect(putMock).toHaveBeenLastCalledWith(`listening-sessions/${session.token}/playback`, {
      song: session.songs[1].id,
      position: 0.3,
      is_playing: true,
      from_song: session.songs[1].id,
    })
  })

  it('sets its clock by the read that came back quickest', async () => {
    const session = makeSession()
    const nowMock = vi.spyOn(Date, 'now')
    h.mock(http, 'post').mockResolvedValue({ ...session, server_time: 10_050 })
    nowMock.mockReturnValueOnce(1_000).mockReturnValueOnce(1_100)
    await service.join(session.token)
    expect(service.state.clockOffset).toBe(9_000)

    h.mock(http, 'get').mockResolvedValue({ ...session, server_time: 20_000 })
    nowMock.mockReturnValueOnce(2_000).mockReturnValueOnce(3_000)
    await service.refresh()
    nowMock.mockRestore()

    expect(service.state.clockOffset).toBe(9_000)
  })

  it('reports nothing while no song is current, as while a new queue replaces the old one', async () => {
    await joinSession()
    const putMock = mockChanges()

    queueStore.all[0].playback_state = 'Stopped'
    await settle()

    expect(putMock).not.toHaveBeenCalled()
  })

  it('adds a song to the session before playing it', async () => {
    const session = await joinSession()
    const putMock = mockChanges()
    h.mock(http.silently, 'get').mockResolvedValue(session)
    const newSong = h.factory('song').make()

    queueStore.all[0].playback_state = 'Stopped'
    queueStore.state.playables = [...queueStore.all, newSong]
    newSong.playback_state = 'Playing'
    await settle()

    expect(putMock.mock.calls.map(([url]) => url)).toEqual([
      `listening-sessions/${session.token}/songs`,
      `listening-sessions/${session.token}/playback`,
    ])
  })

  it('tells the server a song ended and leaves moving on to it', async () => {
    const session = await joinSession()
    const postMock = h.mock(http.silently, 'post').mockResolvedValue({ version: 2 })
    const getMock = h.mock(http.silently, 'get').mockResolvedValue({ ...session, version: 2 })
    media.duration = 187

    media.dispatchEvent(new Event('ended'))
    await settle()

    expect(postMock).toHaveBeenCalledWith(`listening-sessions/${session.token}/song-ends`, {
      song: session.songs[0].id,
      played_length: 187,
    })
    expect(getMock).toHaveBeenCalledWith(`listening-sessions/${session.token}`)
    expect(playMock).not.toHaveBeenCalledWith(expect.objectContaining({ id: session.songs[1].id }), expect.anything())
  })

  it('sends a seek before the end of the song it led to', async () => {
    const session = await joinSession()
    const putMock = mockChanges()
    const postMock = h.mock(http.silently, 'post').mockResolvedValue({ version: 3 })
    h.mock(http.silently, 'get').mockResolvedValue(session)

    media.currentTime = 198
    media.dispatchEvent(new Event('seeking'))
    media.dispatchEvent(new Event('ended'))
    await settle()

    expect(putMock).toHaveBeenCalledWith(
      `listening-sessions/${session.token}/playback`,
      expect.objectContaining({ position: 198 }),
    )
    expect(putMock.mock.invocationCallOrder[0]).toBeLessThan(postMock.mock.invocationCallOrder.at(-1)!)
  })

  it('moves the shared position at once on a seek, and keeps it while the seek is on its way', async () => {
    const session = await joinSession()
    vi.useFakeTimers({ toFake: ['setTimeout', 'setInterval', 'Date'] })
    const putMock = mockChanges()
    const getMock = h.mock(http.silently, 'get').mockResolvedValue({ ...session, anchor_position: 10 })

    media.currentTime = 120
    media.dispatchEvent(new Event('seeking'))

    expect(service.state.session!.anchor_position).toBe(120)

    await service.refresh()
    expect(getMock).not.toHaveBeenCalled()

    await vi.advanceTimersByTimeAsync(300)

    expect(putMock).toHaveBeenCalledWith(
      `listening-sessions/${session.token}/playback`,
      expect.objectContaining({ position: 120 }),
    )
  })

  it('reports the user’s seek even right where the session last seeked to', async () => {
    const session = await joinSession({ anchor_position: 50, anchored_at: Date.now() })
    h.mock(http.silently, 'get').mockResolvedValue({ ...session, version: 2, anchor_position: 90 })
    await service.refresh()
    media.currentTime = 90
    media.dispatchEvent(new Event('seeking'))
    const putMock = mockChanges(3)

    media.currentTime = 90.4
    media.dispatchEvent(new Event('seeking'))
    await new Promise(resolve => setTimeout(resolve, 350))
    await settle()

    expect(putMock).toHaveBeenCalledWith(
      `listening-sessions/${session.token}/playback`,
      expect.objectContaining({ position: 90.4 }),
    )
  })

  it('ignores a read of the session older than a change it already made', async () => {
    const session = await joinSession()
    let answerEarlierRead: (session: ListeningSession) => void = () => {}
    let answerLaterRead: (session: ListeningSession) => void = () => {}
    h.mock(http, 'get')
      .mockReturnValueOnce(new Promise(resolve => (answerEarlierRead = resolve)))
      .mockReturnValueOnce(new Promise(resolve => (answerLaterRead = resolve)))
    const earlierRead = service.refresh()

    mockChanges(5)
    queueStore.all[0].playback_state = 'Paused'
    await settle()
    resumeMock.mockClear()

    answerEarlierRead({ ...session, version: 4, is_playing: true })
    await earlierRead
    await settle()

    expect(resumeMock).not.toHaveBeenCalled()
    expect(service.state.session!.is_playing).toBe(false)

    answerLaterRead({ ...session, version: 5, is_playing: false })
  })

  it('does not pull the player back in step while it is still buffering', async () => {
    vi.useFakeTimers({ toFake: ['setInterval'] })
    await joinSession({ anchor_position: 100, anchored_at: Date.now() })
    media.currentTime = 20
    media.readyState = 2

    await vi.advanceTimersByTimeAsync(5_000)
    expect(seekToMock).not.toHaveBeenCalled()

    media.readyState = 4
    await vi.advanceTimersByTimeAsync(5_000)
    expect(seekToMock).toHaveBeenCalled()
  })

  it('leaves a session the server no longer has', async () => {
    await joinSession()
    h.mock(http, 'get')
      .mockRejectedValueOnce(notFound())
      .mockResolvedValue({ songs: [], current_song: null, playback_position: 0 })

    await service.refresh()

    expect(service.state.session).toBeNull()
  })

  it('takes this tab out when another tab of the user enters the session', async () => {
    await joinSession()
    h.mock(http, 'get').mockResolvedValue({ songs: [], current_song: null, playback_position: 0 })

    window.dispatchEvent(
      new StorageEvent('storage', { key: 'user::listen-together-tab', newValue: JSON.stringify('another-tab') }),
    )
    await settle()

    expect(service.state.session).toBeNull()
  })

  it('rejoins the session it was in after a reload', async () => {
    const session = await joinSession()
    h.mock(http, 'get').mockResolvedValue({ songs: [], current_song: null, playback_position: 0 })
    await service.exit({ forget: false })
    h.mock(http, 'get').mockResolvedValue(session)
    const postMock = h.mock(http, 'post').mockResolvedValue({ ...session, server_time: 0 })
    const retriesMock = vi.spyOn(http, 'withRetries', 'get')

    await service.rejoin()

    expect(postMock).toHaveBeenCalledWith(`listening-sessions/${session.token}/members`)
    expect(service.state.session?.token).toBe(session.token)
    expect(retriesMock).toHaveBeenCalled()
    expect(Math.abs(service.state.clockOffset)).toBeLessThan(MILLIS_IN_A_MINUTE)
  })

  it.each([
    ['tries again later when the server could not be reached', () => new TypeError('Failed to fetch'), 2],
    ['forgets a session the server no longer has', notFound, 1],
  ])('%s after a reload', async (_, makeError, expectedAttempts) => {
    const session = await joinSession()
    h.mock(http, 'get').mockResolvedValue({ songs: [], current_song: null, playback_position: 0 })
    await service.exit({ forget: false })
    h.mock(logger, 'error')
    const postMock = h.mock(http, 'post').mockRejectedValue(makeError())
    postMock.mockClear()

    await service.rejoin()
    await service.rejoin()

    expect(postMock).toHaveBeenCalledTimes(expectedAttempts)
    expect(postMock).toHaveBeenCalledWith(`listening-sessions/${session.token}/members`)
  })

  it('restores the user’s own queue on leave, with nothing of the session left in the player', async () => {
    const session = await joinSession()
    const ownSongs = h.factory('song').make(3)
    const ownQueue = { songs: ownSongs, current_song: null, playback_position: 25 }
    h.mock(http, 'get').mockResolvedValue(ownQueue)
    const deleteMock = h.mock(http, 'delete').mockResolvedValue(undefined)

    await service.leave()

    expect(deleteMock).toHaveBeenCalledWith(`listening-sessions/${session.token}/members`)
    expect(stopMock).toHaveBeenCalled()
    expect(media.source).toBeNull()
    expect(media.load).toHaveBeenCalled()
    expect(commonStore.state.queue_state).toEqual(ownQueue)
    expect(service.state.session).toBeNull()
    expect(queueStore.state.isShared).toBe(false)
    expect(queueStore.all.map(({ id }) => id)).toEqual(ownSongs.map(({ id }) => id))
  })

  it.each([
    ['ends the session for everyone', () => Promise.resolve()],
    ['leaves a session that has already ended when ending it', () => Promise.reject(notFound())],
  ])('%s', async (_, answer) => {
    const session = await joinSession()
    h.mock(http, 'get').mockResolvedValue({ songs: [], current_song: null, playback_position: 0 })
    const deleteMock = h.mock(http, 'delete').mockImplementation(answer)

    await service.endForEveryone()
    await service.endForEveryone()

    expect(deleteMock).toHaveBeenCalledExactlyOnceWith(`listening-sessions/${session.token}`)
    expect(service.state.session).toBeNull()
  })

  it('stays in a session it could not end', async () => {
    const session = await joinSession()
    const error = new TypeError('Failed to fetch')
    h.mock(http, 'delete').mockRejectedValue(error)

    await expect(service.endForEveryone()).rejects.toBe(error)

    expect(service.state.session?.token).toBe(session.token)
  })

  it.each([
    ['tells a guest that the host ended the session', { byHost: true, isHost: false }, 1],
    ['stays silent in the host’s other browsers', { byHost: true, isHost: true }, 0],
    ['stays silent when the session ended by itself', { byHost: false, isHost: false }, 0],
  ])('%s', async (_, { byHost, isHost }, expectedCalls) => {
    const user = h.factory('user').make() as CurrentUser
    h.actingAsUser(user)
    const { token } = await joinSession({
      members: [{ id: user.id, name: user.name, avatar: user.avatar, is_host: isHost, is_connected: true }],
    })
    h.mock(http, 'get').mockResolvedValue({ songs: [], current_song: null, playback_position: 0 })
    const emitMock = h.mock(eventBus, 'emit')

    await service.onEnded(token, { byHost })

    expect(emitMock.mock.calls.filter(([name]) => name === 'LISTENING_SESSION_ENDED_BY_HOST')).toHaveLength(
      expectedCalls,
    )
    expect(service.state.session).toBeNull()
  })
})
