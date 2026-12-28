<template>
  <CountCard
    :href="url('genres.show', { id: genre.id })"
    :title="genre.name || 'No Genre'"
    :count="genre.song_count"
    :color="genreColor"
    :size
    :plain="isPlain"
    class="genre-card"
    draggable="true"
    @dragstart="onDragStart"
    @contextmenu.prevent="onContextMenu"
  >
    <span :class="genre.name || 'italic'">{{ genre.name || 'No Genre' }}</span>
  </CountCard>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { textToHsl } from '@/utils/formatters'
import type { CountSize } from '@/utils/genreSize'
import { useRouter } from '@/composables/useRouter'
import { useDraggable } from '@/composables/useDragAndDrop'
import { useContextMenu } from '@/composables/useContextMenu'
import { defineAsyncComponent } from '@/utils/helpers'

import CountCard from '@/components/ui/CountCard.vue'

const props = defineProps<{ genre: Genre; size: CountSize }>()

const ContextMenu = defineAsyncComponent(() => import('@/components/genre/GenreContextMenu.vue'))

const { url } = useRouter()
const { startDragging } = useDraggable('genre')
const { openContextMenu } = useContextMenu()

const isPlain = computed(() => !props.genre.name || props.size === 0)

const genreColor = computed(() => (isPlain.value ? 'var(--color-fg)' : textToHsl(props.genre.id)))

const onContextMenu = (event: MouseEvent) =>
  openContextMenu<'GENRE'>(ContextMenu, event, {
    genre: props.genre,
  })

const onDragStart = (event: DragEvent) => startDragging(event, props.genre)
</script>
