import { debounce } from 'lodash-es'
import { nextTick, reactive, watch } from 'vue'
import type { WatchStopHandle } from 'vue'
import { http, isHttpError } from '@/services/http'
import { playback } from '@/services/playbackManager'
import { playbackService as queuePlayback } from '@/services/QueuePlaybackService'
import { playbackSpeedService } from '@/services/playbackSpeedService'
import { commonStore } from '@/stores/commonStore'
import { queueStore } from '@/stores/queueStore'
import { playableStore } from '@/stores/playableStore'
import { userStore } from '@/stores/userStore'
import { clientUrl } from '@/utils/clientUrl'
import { uuid } from '@/utils/crypto'
import { eventBus } from '@/utils/eventBus'
import { logger } from '@/utils/logger'
import { useLocalStorage } from '@/composables/useLocalStorage'

/** How far a member's player may run from the session's clock before it jumps back in step. */
const DRIFT_TOLERANCE_SECONDS = 1
const DRIFT_CHECK_INTERVAL_MS = 5_000
/** Reading the session while it plays also keeps it from going idle on the server. */
const REFRESH_INTERVAL_MS = 60_000
const SEEK_REPORT_DELAY_MS = 300
const OWN_SEEK_MATCH_SECONDS = 0.25
const MILLIS_PER_SECOND = 1000
const HTTP_NOT_FOUND = 404
const SESSION_STORAGE_KEY = 'listen-together-session'
const ACTIVE_TAB_STORAGE_KEY = 'listen-together-tab'

export const expectedPosition = (session: ListeningSession, serverNow: number) => {
  if (!session.is_playing) {
    return session.anchor_position
  }

  return session.anchor_position + Math.max(0, serverNow - session.anchored_at) / MILLIS_PER_SECOND
}

/** The server's clock minus the browser's, assuming the response took as long to come back as the request to arrive. */
export const estimateClockOffset = (serverTime: number, sentAt: number, receivedAt: number) =>
  serverTime - (sentAt + receivedAt) / 2

const state = reactive({
  session: null as ListeningSession | null,
  clockOffset: 0,
})

const tabId = uuid()

let fastestRoundTrip = Number.POSITIVE_INFINITY
let appliedVersion = -1
let acknowledgedVersion = -1
let applying = false
let applyQueue = Promise.resolve()
let sessionToApply: ListeningSession | null = null
let changeQueue = Promise.resolve()
let unsettledChanges = 0
let seekReportPending = false
let ownSeekTarget: number | null = null
let buffering = false
let reanchorWhenPlaying = false
let syncedSongIds: Playable['id'][] = []
let stopWatchers: WatchStopHandle[] = []
let timers: ReturnType<typeof setInterval>[] = []

const serverNow = () => Date.now() + state.clockOffset

const media = () => queuePlayback.media

const endpoint = (path = '') => `listening-sessions/${state.session!.token}${path}`

const storage = () => useLocalStorage()

const isGone = (error: unknown) => isHttpError(error) && error.response.status === HTTP_NOT_FOUND

const onRequestFailed = async (error: unknown) => {
  if (isGone(error)) {
    await listenTogetherService.exit()
    return
  }

  logger.error(error)
}

const settleChange = () => {
  unsettledChanges = Math.max(0, unsettledChanges - 1)

  if (unsettledChanges === 0) {
    void listenTogetherService.refresh()
  }
}

/**
 * Changes go to the server one after another, in the order they were made. Once the last one is through, the session
 * is read back: what the server made of them is what everyone plays.
 */
const sendChange = (request: () => Promise<{ version: number }>) => {
  const token = state.session!.token
  unsettledChanges++

  changeQueue = changeQueue.then(async () => {
    if (state.session?.token !== token) {
      return
    }

    try {
      const { version } = await request()
      acknowledgedVersion = Math.max(acknowledgedVersion, version)
    } catch (error: unknown) {
      await onRequestFailed(error)
    } finally {
      settleChange()
    }
  })

  return changeQueue
}

const reportPlayback = (song: Playable['id'], position: number, isPlaying: boolean) => {
  const session = state.session!
  const fromSong = session.current_song_id
  const changesSong = song !== fromSong
  const anchorPosition = changesSong ? 0 : position

  Object.assign(session, {
    current_song_id: song,
    anchor_position: anchorPosition,
    anchored_at: serverNow(),
    is_playing: isPlaying,
  })

  if (changesSong) {
    reanchorWhenPlaying = isPlaying
  }

  return sendChange(() =>
    http.silently.put<{ version: number }>(endpoint('/playback'), {
      song,
      position: anchorPosition,
      is_playing: isPlaying,
      from_song: fromSong,
    }),
  )
}

const reportPosition = () => {
  const session = state.session

  if (session?.current_song_id) {
    void reportPlayback(session.current_song_id, media().currentTime, session.is_playing)
  }
}

const reportSeekSoon = debounce(() => {
  reportPosition()
  seekReportPending = false
  settleChange()
}, SEEK_REPORT_DELAY_MS)

const onQueueChanged = (songs: Playable['id'][]) => {
  if (applying || !state.session || songs.join() === syncedSongIds.join()) {
    return
  }

  syncedSongIds = songs

  void sendChange(() => http.silently.put<{ version: number }>(endpoint('/songs'), { songs }))
}

const onPlaybackChanged = () => {
  const session = state.session
  const current = queueStore.current

  if (applying || !session || !current) {
    return
  }

  const isPlaying = current.playback_state === 'Playing'

  if (current.id === session.current_song_id && isPlaying === session.is_playing) {
    return
  }

  if (!syncedSongIds.includes(current.id)) {
    onQueueChanged(queueStore.all.map(({ id }) => id))
  }

  void reportPlayback(current.id, media().currentTime, isPlaying)
}

const isOwnSeek = () => {
  if (ownSeekTarget === null || Math.abs(media().currentTime - ownSeekTarget) > OWN_SEEK_MATCH_SECONDS) {
    return false
  }

  ownSeekTarget = null

  return true
}

const onSeeking = () => {
  const session = state.session

  if (applying || !session || isOwnSeek() || queueStore.current?.id !== session.current_song_id) {
    return
  }

  session.anchor_position = media().currentTime
  session.anchored_at = serverNow()

  if (!seekReportPending) {
    seekReportPending = true
    unsettledChanges++
  }

  reportSeekSoon()
}

/** Only the server moves the session on: this player just tells it the song is over. */
const onEnded = () => {
  const song = state.session?.current_song_id

  if (applying || !song) {
    return
  }

  reportSeekSoon.flush()

  void sendChange(() =>
    http.silently.post<{ version: number }>(endpoint('/song-ends'), { song, played_length: media().duration }),
  )
}

const onWaiting = () => {
  buffering = true
}

/** Whoever moved the session to another song starts its clock once the song actually plays. */
const onPlaying = () => {
  buffering = false

  if (!reanchorWhenPlaying || applying) {
    return
  }

  reanchorWhenPlaying = false
  reportPosition()
}

const seekTo = (position: number) => {
  ownSeekTarget = position
  playback().seekTo(position)
}

const seekIfOutOfStep = (position: number) => {
  if (Math.abs(media().currentTime - position) > DRIFT_TOLERANCE_SECONDS) {
    seekTo(position)
  }
}

const isPlayingSmoothly = () => !buffering && media().readyState >= HTMLMediaElement.HAVE_FUTURE_DATA

const correctDrift = () => {
  const session = state.session

  if (
    !session ||
    applying ||
    unsettledChanges > 0 ||
    !session.is_playing ||
    queueStore.current?.id !== session.current_song_id ||
    !isPlayingSmoothly()
  ) {
    return
  }

  seekIfOutOfStep(expectedPosition(session, serverNow()))
}

/** One tab per user plays the session: a tab that enters it takes over from the user's other tabs. */
const onStorage = (event: StorageEvent) => {
  if (!event.key?.endsWith(ACTIVE_TAB_STORAGE_KEY) || !event.newValue || JSON.parse(event.newValue) === tabId) {
    return
  }

  void listenTogetherService.exit({ forget: false })
}

const mediaListeners: [string, () => unknown][] = [
  ['seeking', onSeeking],
  ['ended', onEnded],
  ['waiting', onWaiting],
  ['playing', onPlaying],
]

const watchLocalChanges = () => {
  stopWatchers = [
    watch(() => queueStore.all.map(({ id }) => id), onQueueChanged),
    watch(() => [queueStore.current?.id, queueStore.current?.playback_state], onPlaybackChanged),
  ]

  mediaListeners.forEach(([event, listener]) => media().addEventListener(event, listener))
  window.addEventListener('storage', onStorage)

  timers = [
    setInterval(correctDrift, DRIFT_CHECK_INTERVAL_MS),
    setInterval(() => state.session?.is_playing && listenTogetherService.refresh(), REFRESH_INTERVAL_MS),
  ]
}

const stopWatchingLocalChanges = () => {
  stopWatchers.forEach(stop => stop())
  stopWatchers = []

  timers.forEach(timer => clearInterval(timer))
  timers = []

  reportSeekSoon.cancel()
  mediaListeners.forEach(([event, listener]) => media()?.removeEventListener(event, listener))
  window.removeEventListener('storage', onStorage)
}

/** Of all reads, the one with the quickest round trip tells the clock offset best. */
const fetchSession = async (request: () => Promise<ListeningSession>) => {
  const sentAt = Date.now()
  const session = await request()
  const receivedAt = Date.now()

  if (receivedAt - sentAt <= fastestRoundTrip) {
    fastestRoundTrip = receivedAt - sentAt
    state.clockOffset = estimateClockOffset(session.server_time, sentAt, receivedAt)
  }

  return session
}

const forgetSessionState = () => {
  fastestRoundTrip = Number.POSITIVE_INFINITY
  appliedVersion = -1
  acknowledgedVersion = -1
  unsettledChanges = 0
  seekReportPending = false
  ownSeekTarget = null
  buffering = false
  reanchorWhenPlaying = false
  syncedSongIds = []
  sessionToApply = null
}

const unloadMedia = () => {
  media().removeAttribute('src')
  media().load()
}

const apply = async (session: ListeningSession) => {
  applying = true

  try {
    state.session = session
    appliedVersion = session.version
    syncedSongIds = session.songs.map(({ id }) => id)
    queueStore.replacePlayables(playableStore.syncWithVault(session.songs))

    const target = queueStore.all.find(({ id }) => id === session.current_song_id)

    if (!target) {
      await playback().stop()
      return
    }

    const position = expectedPosition(session, serverNow())
    const isLoaded = queueStore.current?.id === target.id && Boolean(media().getAttribute('src'))

    if (!isLoaded) {
      ownSeekTarget = position
      await playback().play(target, position)

      if (!session.is_playing) {
        await playback().pause()
      } else if (queueStore.current?.id === target.id) {
        seekIfOutOfStep(expectedPosition(session, serverNow()))
      }

      return
    }

    seekIfOutOfStep(position)

    if (session.is_playing && target.playback_state !== 'Playing') {
      await playback().resume()
    } else if (!session.is_playing && target.playback_state === 'Playing') {
      await playback().pause()
    }
  } finally {
    await nextTick()
    applying = false
  }
}

/** Applies run one at a time, and of the reads that piled up meanwhile, only the newest. */
const scheduleApply = (session: ListeningSession) => {
  sessionToApply = session

  applyQueue = applyQueue.then(async () => {
    const latest = sessionToApply
    sessionToApply = null

    if (latest && state.session?.token === latest.token && latest.version >= appliedVersion) {
      await apply(latest)
    }
  })

  return applyQueue
}

export const listenTogetherService = {
  state,

  inviteLink: () => clientUrl(`/listen-together/${state.session!.token}`),

  isHost: () => state.session?.members.some(member => member.is_host && member.id === userStore.current.id) ?? false,

  async start() {
    const current = queueStore.current ?? queueStore.first
    const isLoaded = Boolean(queueStore.current && media()?.getAttribute('src'))

    const session = await fetchSession(() =>
      http.post<ListeningSession>('listening-sessions', {
        songs: queueStore.all.map(({ id }) => id),
        current_song: current.id,
        position: isLoaded ? media().currentTime : 0,
        is_playing: current.playback_state === 'Playing',
      }),
    )

    await this.enter(session)

    return this.inviteLink()
  },

  async join(token: string) {
    await this.enter(await fetchSession(() => http.post<ListeningSession>(`listening-sessions/${token}/members`)))
  },

  async joinWithCode(code: string) {
    await this.enter(await fetchSession(() => http.post<ListeningSession>('listening-sessions/join', { code })))
  },

  /** After a reload, the tab takes its place again in the session it was in. */
  async rejoin() {
    const token = storage().get<string>(SESSION_STORAGE_KEY)

    if (!token) {
      return
    }

    try {
      await http.withRetries.post(`listening-sessions/${token}/members`)
      await this.enter(await fetchSession(() => http.get<ListeningSession>(`listening-sessions/${token}`)))
    } catch (error: unknown) {
      if (isGone(error)) {
        storage().remove(SESSION_STORAGE_KEY)
        return
      }

      logger.error(error)
    }
  },

  async leave() {
    const token = state.session!.token
    await this.exit()
    await http.delete(`listening-sessions/${token}/members`)
  },

  async endForEveryone() {
    const token = state.session?.token

    if (!token) {
      return
    }

    try {
      await http.delete(`listening-sessions/${token}`)
    } catch (error: unknown) {
      if (!isGone(error)) {
        throw error
      }
    }

    await this.onEnded(token)
  },

  async refresh() {
    const token = state.session?.token

    if (!token || unsettledChanges > 0) {
      return
    }

    let session: ListeningSession

    try {
      session = await fetchSession(() => http.silently.get<ListeningSession>(`listening-sessions/${token}`))
    } catch (error: unknown) {
      await onRequestFailed(error)
      return
    }

    if (unsettledChanges > 0 || session.version < Math.max(appliedVersion, acknowledgedVersion)) {
      return
    }

    await scheduleApply(session)
  },

  /** The session the server announced an update for, if it's the one this browser is in. */
  async onUpdated(token: string) {
    token === state.session?.token && (await this.refresh())
  },

  async onEnded(token: string, { byHost = false } = {}) {
    if (token !== state.session?.token) {
      return
    }

    if (byHost && !this.isHost()) {
      eventBus.emit('LISTENING_SESSION_ENDED_BY_HOST')
    }

    await this.exit()
  },

  async enter(session: ListeningSession) {
    if (state.session) {
      await this.exit()
    }

    storage().set(SESSION_STORAGE_KEY, session.token)
    storage().set(ACTIVE_TAB_STORAGE_KEY, tabId)

    queueStore.state.isShared = true
    queueStore.state.currentOutsideQueue = null
    playbackSpeedService.applyToMedia(playback().media, 1)
    state.session = session
    await scheduleApply(session)
    watchLocalChanges()
    onPlaybackChanged()
  },

  /** The user's own queue comes back as they left it, with nothing of the session's left in the player. */
  async exit({ forget = true } = {}) {
    if (!state.session) {
      return
    }

    stopWatchingLocalChanges()
    forgetSessionState()
    state.session = null

    if (forget) {
      storage().remove(SESSION_STORAGE_KEY)
    }

    await playback().stop()
    unloadMedia()
    queueStore.state.isShared = false

    const queueState = await http.get<QueueState>('queue/state')
    commonStore.state.queue_state = queueState
    queueStore.init(queueState)
  },
}
