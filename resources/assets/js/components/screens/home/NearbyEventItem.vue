<template>
  <li class="relative min-w-0 flex items-center gap-4 px-6 py-4 hover:bg-k-fg-5 transition">
    <span class="w-11 shrink-0 flex flex-col items-center gap-1">
      <span class="text-xs leading-none uppercase tracking-widest text-k-highlight">{{ month }}</span>
      <span class="text-2xl leading-none font-thin text-k-fg">{{ day }}</span>
    </span>
    <img v-if="event.image" :src="event.image" alt="" class="size-12 rounded-sm object-cover shrink-0" />
    <span v-else class="size-12 rounded-sm bg-k-fg-10 shrink-0" />
    <span class="flex-1 min-w-0 flex flex-col gap-1">
      <span :title="event.name" class="block text-k-fg truncate">{{ event.name }}</span>
      <span class="block text-sm text-k-fg-50 truncate">
        <a
          :href="url('artists.show', { id: event.artist.id })"
          class="relative z-10 text-k-highlight hover:text-k-fg"
          >{{ event.artist.name }}</a
        >
        · {{ details }}
      </span>
    </span>
    <a :href="event.url" class="text-k-fg-40 shrink-0 after:absolute after:inset-0" target="_blank">
      <ExternalLinkIcon :size="14" />
      <span class="sr-only">Open {{ event.name }}</span>
    </a>
  </li>
</template>

<script lang="ts" setup>
import { ExternalLinkIcon } from 'lucide-vue-next'
import { computed } from 'vue'
import { useRouter } from '@/composables/useRouter'

const props = defineProps<{ event: ArtistLiveEvent }>()

const { url } = useRouter()

const dayAndMonth = computed(() => (props.event.dates.start?.split(', ')[1] ?? '').split(' '))
const day = computed(() => dayAndMonth.value[0])
const month = computed(() => dayAndMonth.value[1])

const details = computed(() => {
  const place = [props.event.venue.name, props.event.venue.city].filter(Boolean).join(', ')

  return [place, props.event.dates.start].filter(Boolean).join(' · ')
})
</script>
