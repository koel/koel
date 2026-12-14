import { preferenceStore as preferences } from '@/stores/preferenceStore'
import { queueStore } from '@/stores/queueStore'
import { isEpisode } from '@/utils/typeGuards'

export const playbackSpeeds = [0.75, 1, 1.25, 1.5, 1.75, 2]

const speedPreferenceKey = (playable: Playable) =>
  isEpisode(playable) ? 'podcast_playback_speed' : 'music_playback_speed'

export const playbackSpeedService = {
  /** A Listen Together session keeps one clock for everyone, so its songs play at normal speed. */
  getSpeed(playable: Playable) {
    return queueStore.state.isShared ? 1 : preferences[speedPreferenceKey(playable)]
  },

  saveSpeed(playable: Playable, speed: number) {
    preferences[speedPreferenceKey(playable)] = speed
  },

  applyToMedia(media: HTMLMediaElement, speed: number) {
    media.preservesPitch = true
    media.defaultPlaybackRate = speed
    media.playbackRate = speed
  },

  applyForPlayable(media: HTMLMediaElement, playable: Playable) {
    this.applyToMedia(media, this.getSpeed(playable))
  },
}
