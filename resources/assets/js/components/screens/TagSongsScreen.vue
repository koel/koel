<template>
  <ScreenBase>
    <template #header>
      <ScreenHeader v-if="tag && summary">
        <span class="font-thin">Tag:</span>
        {{ tag.name }}

        <template #thumbnail>
          <ThumbnailStack :thumbnails />
        </template>

        <template #meta>
          <span>{{ pluralize(summary.song_count, 'song') }}</span>
          <span>{{ secondsToHumanReadable(summary.length) }}</span>
        </template>

        <template #controls>
          <SongListControls :config @play-all="playAll" @play-selected="playSelected" />
        </template>
      </ScreenHeader>
      <ScreenHeaderSkeleton v-else role="status" aria-busy="true" aria-label="Loading" />
    </template>

    <PlayableListSkeleton v-if="showSkeletons" class="-m-6" role="status" aria-busy="true" aria-label="Loading" />
    <SongList
      v-else
      ref="songList"
      class="-m-6"
      @sort="fetchWithSort"
      @press:enter="onPressEnter"
      @scrolled-to-end="fetchMore"
    />

    <ScreenEmptyState v-if="!songs.length && !loading">
      <template #icon>
        <Icon :icon="faTag" />
      </template>
      No songs with this tag.
    </ScreenEmptyState>
  </ScreenBase>
</template>

<script lang="ts" setup>
import { faTag } from '@fortawesome/free-solid-svg-icons'
import { onMounted, ref } from 'vue'
import { pluralize, secondsToHumanReadable } from '@/utils/formatters'
import { tagStore, type TagWithSongsSummary } from '@/stores/tagStore'
import { useCursorPages } from '@/composables/useCursorPages'
import { usePersistedSort } from '@/composables/usePersistedSort'
import { usePlayCollection } from '@/composables/usePlayCollection'
import { usePlayableList } from '@/composables/usePlayableList'
import { usePlayableListControls } from '@/composables/usePlayableListControls'
import { useTagScreen } from '@/composables/useTagScreen'

import PlayableListSkeleton from '@/components/playable/playable-list/PlayableListSkeleton.vue'
import ScreenBase from '@/components/screens/ScreenBase.vue'
import ScreenEmptyState from '@/components/ui/ScreenEmptyState.vue'
import ScreenHeader from '@/components/ui/ScreenHeader.vue'
import ScreenHeaderSkeleton from '@/components/ui/ScreenHeaderSkeleton.vue'

const { id, tag, handleFetchError, onTagShown } = useTagScreen('Tag.Songs')
const { getSavedSort, saveSort } = usePersistedSort('tag', 'title')

let { sortField, sortOrder } = getSavedSort()

const {
  items: songs,
  loading,
  showSkeletons,
  fetchMore,
  refetchFromStart,
} = useCursorPages<Song>(
  cursor => tagStore.paginateSongs(id.value, { sort: sortField, order: sortOrder, cursor }),
  handleFetchError,
)

const {
  PlayableList: SongList,
  ThumbnailStack,
  thumbnails,
  onPressEnter,
  playSelected,
  sort: composableSort,
} = usePlayableList(songs, {}, { sortable: true, filterable: false, sortedOnServer: true })

const { PlayableListControls: SongListControls, config } = usePlayableListControls('Tag.Songs')
const { playCollection } = usePlayCollection()

const summary = ref<TagWithSongsSummary | null>(null)

let summaryRequest = 0

const fetchSummary = async () => {
  const request = ++summaryRequest

  try {
    const fetched = await tagStore.fetchOne(id.value)

    if (request === summaryRequest) {
      summary.value = fetched
    }
  } catch (error: unknown) {
    if (request === summaryRequest) {
      handleFetchError(error)
    }
  }
}

const refresh = async () => {
  summary.value = null

  await Promise.all([fetchSummary(), refetchFromStart()])
}

const playAll = async (random = false) =>
  await playCollection(() => tagStore.fetchSongsToQueue(id.value, random), { emptyMessage: 'The tag has no songs.' })

const fetchWithSort = async (field: MaybeArray<PlayableListSortField>, order: SortOrder) => {
  sortField = field
  sortOrder = order

  saveSort(field, order)

  await refetchFromStart()
}

onMounted(() => composableSort(sortField, sortOrder))

onTagShown(refresh)
</script>
