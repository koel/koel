<template>
  <ScreenBase>
    <template #header>
      <ScreenHeader layout="collapsed">
        <template v-if="tag">
          <span class="font-thin">Tag:</span>
          {{ tag.name }}
        </template>
      </ScreenHeader>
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
import { onMounted } from 'vue'
import { tagStore } from '@/stores/tagStore'
import { useCursorPages } from '@/composables/useCursorPages'
import { usePersistedSort } from '@/composables/usePersistedSort'
import { usePlayableList } from '@/composables/usePlayableList'
import { useTagScreen } from '@/composables/useTagScreen'

import PlayableListSkeleton from '@/components/playable/playable-list/PlayableListSkeleton.vue'
import ScreenBase from '@/components/screens/ScreenBase.vue'
import ScreenEmptyState from '@/components/ui/ScreenEmptyState.vue'
import ScreenHeader from '@/components/ui/ScreenHeader.vue'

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
  onPressEnter,
  sort: composableSort,
} = usePlayableList(songs, {}, { sortable: true, filterable: false, sortedOnServer: true })

const fetchWithSort = async (field: MaybeArray<PlayableListSortField>, order: SortOrder) => {
  sortField = field
  sortOrder = order

  saveSort(field, order)

  await refetchFromStart()
}

onMounted(() => composableSort(sortField, sortOrder))

onTagShown(refetchFromStart)
</script>
