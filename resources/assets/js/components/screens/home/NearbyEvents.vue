<template>
  <ShelfSection>
    <template #header>Nearby Upcoming Events</template>
    <ul v-if="events.length" class="grid grid-cols-1 md:grid-cols-2 gap-1">
      <NearbyEventItem v-for="event in events" :key="event.id" :event />
    </ul>
    <ul
      v-else-if="checking"
      class="skeleton grid grid-cols-1 md:grid-cols-2 gap-1"
      role="status"
      aria-busy="true"
      aria-label="Loading"
    >
      <li v-for="key in 6" :key class="flex items-center gap-3 p-2">
        <span class="w-11 h-9 rounded-sm pulse shrink-0" />
        <span class="size-11 rounded-md pulse shrink-0" />
        <span class="flex-1 space-y-2">
          <span class="block h-4 rounded-full w-3/5 pulse" />
          <span class="block h-3 rounded-full w-4/5 pulse" />
        </span>
      </li>
    </ul>
    <p v-else>No upcoming events nearby.</p>
  </ShelfSection>
</template>

<script lang="ts" setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { overviewStore } from '@/stores/overviewStore'
import { useErrorHandler } from '@/composables/useErrorHandler'

import ShelfSection from '@/components/ui/ShelfSection.vue'
import NearbyEventItem from '@/components/screens/home/NearbyEventItem.vue'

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
