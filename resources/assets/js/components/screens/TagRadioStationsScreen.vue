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
    <div v-else-if="stations.length" class="-m-6 flex-1 flex flex-col min-h-0">
      <VirtualGridScroller
        :items="stations"
        :min-item-width="240"
        :loading-more
        class="p-6 gap-x-5 gap-y-5"
        data-testid="radio-station-grid"
        @scrolled-to-end="fetchMore"
      >
        <template #default="{ item }: { item: RadioStation }">
          <RadioStationCard :station="item" />
        </template>
        <template #placeholder>
          <CardSkeleton />
        </template>
      </VirtualGridScroller>
    </div>

    <ScreenEmptyState v-else>
      <template #icon>
        <Icon :icon="faTag" />
      </template>
      No radio stations with this tag.
    </ScreenEmptyState>
  </ScreenBase>
</template>

<script lang="ts" setup>
import { faTag } from '@fortawesome/free-solid-svg-icons'
import { tagStore } from '@/stores/tagStore'
import { useCursorPages } from '@/composables/useCursorPages'
import { useTagScreen } from '@/composables/useTagScreen'

import CardSkeleton from '@/components/radio/RadioStationCardSkeleton.vue'
import RadioStationCard from '@/components/radio/RadioStationCard.vue'
import ScreenBase from '@/components/screens/ScreenBase.vue'
import ScreenEmptyState from '@/components/ui/ScreenEmptyState.vue'
import ScreenHeader from '@/components/ui/ScreenHeader.vue'
import VirtualGridScroller from '@/components/ui/VirtualGridScroller.vue'

const { id, tag, handleFetchError, onTagShown } = useTagScreen('Tag.RadioStations')

const {
  items: stations,
  showSkeletons,
  loadingMore,
  fetchMore,
  refetchFromStart,
} = useCursorPages<RadioStation>(cursor => tagStore.paginateRadioStations(id.value, cursor), handleFetchError)

onTagShown(refetchFromStart)
</script>
