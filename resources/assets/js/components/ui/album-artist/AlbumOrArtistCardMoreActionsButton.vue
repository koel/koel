<template>
  <button
    type="button"
    class="self-center ml-auto -my-2 -mr-2 w-9 h-9 hidden no-hover:grid place-items-center rounded-full hover:bg-k-fg-10 transition-[background-color]"
    @click.stop="emit('click', $event)"
  >
    <Icon :icon="faEllipsis" />
    <span class="sr-only">More actions</span>
  </button>
</template>

<script lang="ts" setup>
import { faEllipsis } from '@fortawesome/free-solid-svg-icons'

const emit = defineEmits<{ (e: 'click', event: MouseEvent): void }>()
</script>
