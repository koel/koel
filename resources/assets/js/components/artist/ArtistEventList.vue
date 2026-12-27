<template>
  <section>
    <PlayableCardGridSkeleton v-if="loading" class="-mx-6" role="status" aria-busy="true" aria-label="Loading" />

    <template v-else-if="events.length">
      <p v-if="!nearby" class="mb-4 text-k-fg-70" data-testid="events-elsewhere">
        No events near you. Showing events elsewhere.
      </p>
      <ul class="-mx-6 grid grid-cols-1 md:grid-cols-2">
        <ArtistEventItem v-for="event in events" :key="event.id" :event />
      </ul>
    </template>

    <p v-else data-testid="no-events">No upcoming events.</p>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { artistStore } from '@/stores/artistStore'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { defineAsyncComponent } from '@/utils/helpers'

import PlayableCardGridSkeleton from '@/components/screens/home/PlayableCardGridSkeleton.vue'

const props = defineProps<{ artist: Artist }>()

const ArtistEventItem = defineAsyncComponent(() => import('@/components/artist/ArtistEventItem.vue'))

const { artist } = props

const loading = ref(false)
const events = ref<LiveEvent[]>([])
const nearby = ref(true)

const fetchEvents = async () => {
  loading.value = true

  try {
    const result = await artistStore.fetchEvents(artist)

    events.value = result.events
    nearby.value = result.nearby
  } catch (e: unknown) {
    useErrorHandler('toast').handleHttpError(e)
  } finally {
    loading.value = false
  }
}

onMounted(() => fetchEvents())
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
