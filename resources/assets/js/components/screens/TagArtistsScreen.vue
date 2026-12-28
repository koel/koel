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

    <div
      v-if="showSkeletons"
      class="grid gap-5 p-6"
      :style="{ gridTemplateColumns: 'repeat(auto-fit, minmax(240px, 1fr))' }"
      role="status"
      aria-busy="true"
      aria-label="Loading"
    >
      <CardSkeleton v-for="i in 10" :key="i" />
    </div>
    <div v-else-if="artists.length" class="-m-6 flex-1 flex flex-col min-h-0">
      <ArtistGrid :artists :loading-more @scrolled-to-end="fetchMore" />
    </div>

    <ScreenEmptyState v-else>
      <template #icon>
        <Icon :icon="faTag" />
      </template>
      No artists with this tag.
    </ScreenEmptyState>
  </ScreenBase>
</template>

<script lang="ts" setup>
import { faTag } from '@fortawesome/free-solid-svg-icons'
import { tagStore } from '@/stores/tagStore'
import { useCursorPages } from '@/composables/useCursorPages'
import { useTagScreen } from '@/composables/useTagScreen'

import ArtistGrid from '@/components/artist/ArtistGrid.vue'
import CardSkeleton from '@/components/ui/album-artist/ArtistAlbumCardSkeleton.vue'
import ScreenBase from '@/components/screens/ScreenBase.vue'
import ScreenEmptyState from '@/components/ui/ScreenEmptyState.vue'
import ScreenHeader from '@/components/ui/ScreenHeader.vue'

const { id, tag, handleFetchError, onTagShown } = useTagScreen('Tag.Artists')

const {
  items: artists,
  showSkeletons,
  loadingMore,
  fetchMore,
  refetchFromStart,
} = useCursorPages<Artist>(cursor => tagStore.paginateArtists(id.value, cursor), handleFetchError)

onTagShown(refetchFromStart)
</script>
