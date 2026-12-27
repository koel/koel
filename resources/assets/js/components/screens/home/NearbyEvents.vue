<template>
  <ShelfSection>
    <template #header>Nearby Upcoming Events</template>
    <ul v-if="events.length" class="-mx-6 grid grid-cols-1 md:grid-cols-2">
      <NearbyEventItem v-for="event in events" :key="event.id" :event />
    </ul>
    <PlayableCardGridSkeleton v-else-if="checking" class="-mx-6" role="status" aria-busy="true" aria-label="Loading" />
    <p v-else>No upcoming events nearby.</p>
  </ShelfSection>
</template>

<script lang="ts" setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { overviewStore } from '@/stores/overviewStore'
import { useErrorHandler } from '@/composables/useErrorHandler'

import ShelfSection from '@/components/ui/ShelfSection.vue'
import NearbyEventItem from '@/components/screens/home/NearbyEventItem.vue'
import PlayableCardGridSkeleton from '@/components/screens/home/PlayableCardGridSkeleton.vue'

const POLL_INTERVAL_MS = 3_000

const checking = ref(true)
const events = ref<ArtistLiveEvent[]>([])

let unmounted = false
let pollTimer: ReturnType<typeof setTimeout> | undefined

const fetchEvents = async () => {
  try {
    const result = await overviewStore.fetchNearbyEvents()
    events.value = result.events
    checking.value = result.checking
  } catch (error: unknown) {
    checking.value = false
    useErrorHandler('toast').handleHttpError(error)
  }

  if (checking.value && !unmounted) {
    pollTimer = setTimeout(fetchEvents, POLL_INTERVAL_MS)
  }
}

onMounted(fetchEvents)

onBeforeUnmount(() => {
  unmounted = true
  clearTimeout(pollTimer)
})
</script>

<style scoped>
@reference '@css/app.css';
ul > :deep(:nth-child(n + 2)) {
  @apply border-t border-k-fg-5;
}

@media (min-width: 768px) {
  ul > :deep(:nth-child(n + 2)) {
    @apply border-t-0;
  }

  ul > :deep(:nth-child(odd):nth-child(n + 3)) {
    @apply relative;

    &::before {
      @apply content-[''] absolute top-0 left-0 h-px bg-k-fg-5;
      width: 200%;
    }
  }
}
</style>
