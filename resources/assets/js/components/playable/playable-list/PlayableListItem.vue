<template>
  <div>
    <h4 v-if="isSong(playable) && showDisc && playable.disc" class="title text-k-fg flex! gap-2 p-2 uppercase pl-5">
      Disc {{ playable.disc }}
    </h4>

    <article
      :class="{ playing, selected: item.selected, muted: hiddenByUser, 'h-auto! py-2': $slots['below-artist'] }"
      class="song-item group pl-2 playable-list-item"
      data-testid="song-item"
      tabindex="0"
      @dblclick.prevent.stop="play"
    >
      <span v-if="shouldShowColumn('track')" class="track-number">
        <SoundBars v-if="playable.playback_state === 'Playing'" />
        <span v-else>
          <template v-if="isSong(playable)">{{ playable.track_label || playable.track || '' }}</template>
          <Icon v-else :icon="faPodcast" />
        </span>
      </span>
      <span class="thumbnail leading-none">
        <PlayableThumbnail :playable @clicked="play" />
      </span>
      <span class="title-artist flex flex-col gap-1 overflow-hidden">
        <span class="title text-k-fg flex! gap-2 items-center">
          <ExternalMark v-if="external" />
          <EyeOffIcon v-if="hiddenByUser" v-koel-tooltip="'Hidden'" :size="14" class="shrink-0" aria-label="Hidden" />
          <Icon
            v-if="cachingOffline"
            :icon="faSpinner"
            class="opacity-50!"
            spin
            aria-label="Caching for offline playback"
          />
          <span v-else-if="cachingFailed" v-koel-tooltip class="text-k-danger opacity-75!">
            <Icon :icon="faExclamationTriangle" />
            <span class="sr-only">Error: {{ cachingErrorMessage }}</span>
          </span>
          <OfflineMark v-else-if="cachedOffline" />
          <span class="flex-1">{{ playable.title }}</span>
        </span>
        <span class="artist text-[0.9rem] text-k-fg-50">{{ artist }}</span>
        <slot name="below-artist" />
      </span>
      <span v-if="shouldShowColumn('album')" class="album">{{ album }}</span>
      <template v-if="config.collaborative && isSong(playable) && playable.collaboration">
        <span v-if="shouldShowColumn('playlist_collaborator')" class="collaborator">
          <UserAvatar v-koel-tooltip="collaborator.name" :user="collaborator" width="24" />
        </span>
        <span
          v-if="shouldShowColumn('playlist_added_at')"
          :title="String(playable.collaboration.added_at)"
          class="added-at"
        >
          {{ playable.collaboration.fmt_added_at }}
        </span>
      </template>
      <template v-if="isSong(playable)">
        <span v-if="shouldShowColumn('genre')" class="genre">{{ playable.genre || '—' }}</span>
        <span v-if="shouldShowColumn('year')" class="year">{{ playable.year || '—' }}</span>
      </template>
      <span v-if="shouldShowColumn('rating')" class="rating">
        <StarRating v-if="isSong(playable)" :rateable="playable" size="xs" />
      </span>
      <span v-if="shouldShowColumn('duration')" class="time text-[0.9rem] text-k-fg-50 tabular-nums">
        {{ fmtLength }}
      </span>
      <span v-if="shouldShowColumn('favorite')" class="favorite">
        <FavoriteButton :favorite="playable.favorite" @toggle="toggleFavorite" />
      </span>
      <span class="extra">
        <button class="text-k-fg-50 hover:text-k-fg p-1" @click.stop="emit('request-context-menu', $event)">
          <Icon :icon="faEllipsis" />
          <span class="sr-only">More actions</span>
        </button>
      </span>
    </article>
  </div>
</template>

<script lang="ts" setup>
import { faEllipsis, faExclamationTriangle, faPodcast, faSpinner } from '@fortawesome/free-solid-svg-icons'
import { EyeOffIcon } from 'lucide-vue-next'
import { computed, toRefs } from 'vue'
import { getPlayableProp, requireInjection } from '@/utils/helpers'
import { isSong } from '@/utils/typeGuards'
import { secondsToHis } from '@/utils/formatters'
import { useTableColumnVisibility } from '@/composables/useTableColumnVisibility'
import { useOfflinePlayback } from '@/composables/useOfflinePlayback'
import { PlayableListConfigKey } from '@/config/symbols'
import { playableListColumnConfig } from '@/config/tables'
import { playableStore } from '@/stores/playableStore'

import SoundBars from '@/components/ui/SoundBars.vue'
import PlayableThumbnail from '@/components/playable/PlayableThumbnail.vue'
import UserAvatar from '@/components/user/UserAvatar.vue'
import ExternalMark from '@/components/ui/ExternalMark.vue'
import OfflineMark from '@/components/ui/OfflineMark.vue'
import FavoriteButton from '@/components/ui/FavoriteButton.vue'
import StarRating from '@/components/ui/StarRating.vue'

const props = withDefaults(defineProps<{ item: PlayableRow; showDisc?: boolean }>(), {
  showDisc: false,
})

const emit = defineEmits<{
  (e: 'play', playable: Playable): void
  (e: 'request-context-menu', event: MouseEvent): void
}>()

const [config] = requireInjection<[Partial<PlayableListConfig>]>(PlayableListConfigKey, [{}])

const { shouldShowColumn } = useTableColumnVisibility(playableListColumnConfig)

const { item } = toRefs(props)

const playable = computed<Playable>(() => item.value.playable)
const playing = computed(() => ['Playing', 'Paused'].includes(playable.value.playback_state!))
const external = computed(() => isSong(playable.value) && playable.value.is_external)
const hiddenByUser = computed(() => isSong(playable.value) && Boolean(playable.value.hidden))
const { isCached, isCaching, hasCachingError, getCachingError } = useOfflinePlayback()
const cachedOffline = computed(() => isSong(playable.value) && isCached(playable.value))
const cachingOffline = computed(() => isSong(playable.value) && isCaching(playable.value))
const cachingFailed = computed(() => isSong(playable.value) && hasCachingError(playable.value))
const cachingErrorMessage = computed(() => getCachingError(playable.value))

const fmtLength = secondsToHis(playable.value.length)
const artist = computed(() => getPlayableProp(playable.value, 'artist_name', 'podcast_author'))
const album = computed(() => getPlayableProp(playable.value, 'album_name', 'podcast_title'))

const collaborator = computed<Pick<User, 'name' | 'avatar'>>(() => (playable.value as Song).collaboration!.user)

const play = () => emit('play', playable.value)

const toggleFavorite = () => playableStore.toggleFavorite(playable.value)
</script>

<style lang="postcss" scoped>
@reference '@css/app.pcss';
article {
  &.droppable {
    @apply relative transition-none after:absolute after:inset-x-0 after:h-[3px] after:rounded-sm after:bg-k-success after:top-0;

    &.dragover-bottom {
      @apply after:top-auto after:bottom-0;
    }
  }

  &.muted:not(.selected) {
    @apply opacity-50;
  }

  &.playing:not(.selected) {
    .title,
    .track-number,
    .favorite {
      @apply text-k-highlight;
    }
  }

  .title-artist {
    span {
      @apply truncate block;
    }
  }

  button {
    @apply text-current;
  }
}
</style>
