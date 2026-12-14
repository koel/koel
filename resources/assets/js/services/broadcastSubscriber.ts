import type Echo from 'laravel-echo'
import { authService } from '@/services/authService'
import { http } from '@/services/http'
import type { UploadDuplication, UploadFailure, UploadResult } from '@/services/uploadService'
import { uploadService } from '@/services/uploadService'
import { makeReverbConnectionOptions } from '@/utils/reverbServer'
import { announceIfBuildChanged } from '@/utils/deployment'
import { eventStream } from '@/services/eventStream'
import { listenTogetherService } from '@/services/listenTogetherService'
import { cache } from '@/services/cache'
import { eventBus } from '@/utils/eventBus'
import { debounce } from 'lodash-es'

/** A folder copied into the library changes it file by file, so the changes are announced once they settle. */
const announceLibraryChange = debounce(() => eventBus.emit('LIBRARY_CHANGED'), 1000)

const forgetPlaylistContent = ({ playlist_id: playlistId }: { playlist_id: Playlist['id'] }) => {
  cache.remove(['playlist.songs', playlistId])
  eventBus.emit('PLAYLIST_CONTENT_CHANGED', playlistId)
}

const forgetPodcastEpisodes = ({ podcast_id: podcastId }: { podcast_id: Podcast['id'] }) => {
  cache.remove(['podcast.episodes', podcastId])
  eventBus.emit('PODCAST_EPISODES_ADDED', podcastId)
}

const announceScanProgress = ({ scanned, total }: { scanned: number; total: number }) =>
  eventBus.emit('LIBRARY_SCAN_PROGRESSED', scanned, total)

const refreshListeningSession = ({ token }: { token: string }) => listenTogetherService.onUpdated(token)

const endListeningSession = ({ token, by_host: byHost }: { token: string; by_host?: boolean }) =>
  listenTogetherService.onEnded(token, { byHost })

const announceScanCompletion = () => eventBus.emit('LIBRARY_SCAN_COMPLETED')

const announceScanFailure = () => eventBus.emit('LIBRARY_SCAN_FAILED')

type Broadcaster = 'reverb' | 'pusher' | 'null' // narrow down the supported broadcasters

export const broadcastSubscriber = {
  echo: null as Echo<Broadcaster> | null,

  async newEchoInstance(): Promise<Echo<Broadcaster>> {
    const { pusher, reverb } = window.KOEL
    const { app_key: key, app_cluster: cluster } = pusher

    const { default: EchoLib } = await import('laravel-echo')

    if (!reverb && (!key || !cluster)) {
      return new EchoLib({
        broadcaster: 'null',
      })
    }

    const { default: Pusher } = await import('pusher-js')
    window.Pusher = window.Pusher || Pusher

    if (reverb) {
      return new EchoLib({
        key: reverb.app_key,
        broadcaster: 'reverb',
        ...makeReverbConnectionOptions(reverb),
        authEndpoint: `${window.KOEL.base_url}api/broadcasting/auth`,
        bearerToken: authService.getApiToken(),
      })
    }

    return new EchoLib({
      key,
      cluster,
      broadcaster: 'pusher',
      forceTLS: true,
      authEndpoint: `${window.KOEL.base_url}api/broadcasting/auth`,
      bearerToken: authService.getApiToken(),
    })
  },

  async init(userId: User['id'], organizationId: CurrentUser['organization_id'], echo?: Echo<Broadcaster>) {
    if (window.KOEL.server_sent_events) {
      this.subscribeToServerSentEvents()
      return
    }

    echo ||= await this.newEchoInstance()

    this.checkBuildOnReconnect(echo)
    this.subscribeToEvents(echo, userId, organizationId)
  },

  /**
   * An app.updated broadcast sent while the tab was reconnecting is lost, so ask the server
   * for its build (in the X-Koel-Build header) whenever the connection comes back.
   */
  checkBuildOnReconnect: (echo: Echo<Broadcaster>) => {
    if (!('pusher' in echo.connector)) {
      return
    }

    let hasConnectedBefore = false

    echo.connector.pusher.connection.bind('state_change', ({ current }: { current: string }) => {
      if (current !== 'connected') {
        return
      }

      if (hasConnectedBefore) {
        http.silently.get('ping').catch(() => {})
      }

      hasConnectedBefore = true
    })
  },

  subscribeToServerSentEvents: () => {
    eventStream
      .on('app.updated', ({ build }: { build: string }) => announceIfBuildChanged(build))
      .on('library.changed', announceLibraryChange)
      .on('playlist.content_changed', forgetPlaylistContent)
      .on('podcast.episodes_added', forgetPodcastEpisodes)
      .on('library.scan_progressed', announceScanProgress)
      .on('library.scan_completed', announceScanCompletion)
      .on('library.scan_failed', announceScanFailure)
      .on('listening_session.updated', refreshListeningSession)
      .on('listening_session.ended', endListeningSession)
      .on('song.uploaded', (event: UploadResult) => uploadService.handleUploadResult(event))
      .on('song.upload_failed', (event: UploadFailure) => uploadService.handleUploadFailure(event))
      .on('song.upload_duplicated', (event: UploadDuplication) => uploadService.handleUploadDuplication(event))
      .start()
  },

  subscribeToEvents: (echo: Echo<Broadcaster>, userId: User['id'], organizationId: CurrentUser['organization_id']) => {
    echo.channel('koel').listen('.app.updated', ({ build }: { build: string }) => announceIfBuildChanged(build))

    echo.private(`organization.${organizationId}`).listen('.library.changed', announceLibraryChange)

    return echo
      .private(`user.${userId}`)
      .listen('.playlist.content_changed', forgetPlaylistContent)
      .listen('.podcast.episodes_added', forgetPodcastEpisodes)
      .listen('.library.scan_progressed', announceScanProgress)
      .listen('.library.scan_completed', announceScanCompletion)
      .listen('.library.scan_failed', announceScanFailure)
      .listen('.listening_session.updated', refreshListeningSession)
      .listen('.listening_session.ended', endListeningSession)
      .listen('.song.uploaded', (event: UploadResult) => uploadService.handleUploadResult(event))
      .listen('.song.upload_failed', (event: UploadFailure) => uploadService.handleUploadFailure(event))
      .listen('.song.upload_duplicated', (event: UploadDuplication) => uploadService.handleUploadDuplication(event))
  },
}
