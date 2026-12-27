<template>
  <li class="min-w-0">
    <a :href="event.url" class="flex items-center gap-4 px-6 py-4 hover:bg-k-fg-5 transition" target="_blank">
      <span class="w-11 shrink-0 flex flex-col items-center gap-1">
        <span class="text-xs leading-none uppercase tracking-widest text-k-highlight">{{ month }}</span>
        <span class="text-2xl leading-none font-thin text-k-fg">{{ day }}</span>
      </span>
      <img v-if="event.image" :src="event.image" alt="" class="size-12 rounded-sm object-cover shrink-0" />
      <span v-else class="size-12 rounded-sm bg-k-fg-10 shrink-0" />
      <span class="flex-1 min-w-0 flex flex-col gap-1">
        <span class="block text-k-fg truncate">{{ event.artist.name }}</span>
        <span class="block text-sm text-k-fg-50 truncate">{{ details }}</span>
      </span>
      <ExternalLinkIcon :size="14" class="text-k-fg-40 shrink-0" />
    </a>
  </li>
</template>

<script lang="ts" setup>
import { ExternalLinkIcon } from 'lucide-vue-next'

const props = defineProps<{ event: ArtistLiveEvent }>()

const [weekday, date, time] = props.event.dates.start.split(', ')
const [day, month] = date.split(' ')

const place = [props.event.venue.name, props.event.venue.city].filter(Boolean).join(', ')
const details = `${place} · ${[weekday, time].filter(Boolean).join(' ')}`
</script>
