<template>
  <li :data-plain="plain || undefined" :data-size="size" class="count-card max-w-full" tabindex="0">
    <WithGradientBorder
      :color
      border-color="color-mix(in srgb, var(--color-fg), transparent 92%)"
      class="max-w-full rounded-full transition-transform active:scale-95 active:transition-none"
    >
      <a
        :href
        :style="{ '--card-color': color }"
        :title
        class="inline-flex max-w-full items-baseline gap-2 rounded-full whitespace-nowrap text-k-fg-90 hover:text-k-fg transition-colors"
      >
        <span class="truncate"><slot /></span>
        <span class="count shrink-0 text-k-fg-50 tabular-nums">{{ count.toLocaleString() }}</span>
      </a>
    </WithGradientBorder>
  </li>
</template>

<script setup lang="ts">
import type { CountSize } from '@/utils/genreSize'

import WithGradientBorder from '@/components/ui/WithGradientBorder.vue'

defineProps<{ href: string; title: string; count: number; color: string; size: CountSize; plain?: boolean }>()
</script>

<style scoped>
@reference '@css/app.css';

.count-card {
  a {
    background-color: color-mix(in srgb, var(--card-color) 16%, transparent);

    &:hover {
      background-color: color-mix(in srgb, var(--card-color) 28%, transparent);
    }
  }

  &[data-plain] a {
    background-color: color-mix(in srgb, var(--card-color) 5%, transparent);

    &:hover {
      background-color: color-mix(in srgb, var(--card-color) 10%, transparent);
    }
  }

  &[data-size='0'] a {
    @apply text-sm px-3 py-1.5 text-k-fg-70;
  }

  &[data-size='1'] a {
    @apply text-base px-3.5 py-2;
  }

  &[data-size='2'] a {
    @apply text-lg px-4 py-2;
  }

  &[data-size='3'] a {
    @apply text-xl px-4 py-2.5;
  }

  &[data-size='4'] a {
    @apply text-2xl px-5 py-3;
  }

  .count {
    font-size: 0.75em;
  }
}
</style>
