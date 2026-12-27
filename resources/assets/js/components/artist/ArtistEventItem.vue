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
      <span class="block text-sm text-k-fg-50 truncate">{{ details }}</span>
    </span>
    <a :href="event.url" class="text-k-fg-40 shrink-0 after:absolute after:inset-0" target="_blank">
      <ExternalLinkIcon :size="14" />
      <span class="sr-only">Open event</span>
    </a>
  </li>
</template>

<script setup lang="ts">
import { ExternalLinkIcon } from 'lucide-vue-next'

const props = defineProps<{ event: LiveEvent }>()

const [, date] = props.event.dates.start.split(', ')
const [day, month] = date.split(' ')

const place = [props.event.venue.name, props.event.venue.city, props.event.venue.country].filter(Boolean).join(', ')
const dates = [props.event.dates.start, props.event.dates.end].filter(Boolean).join(' – ')
const details = `${place} · ${dates}`
</script>
