<template>
  <CountCard
    :href="url('tags.show', { id: tag.id })"
    :title="tag.name"
    :count="tag.item_count"
    :color="size === 0 ? 'var(--color-fg)' : textToHsl(tag.id)"
    :size
    :plain="size === 0"
    @contextmenu.prevent="onContextMenu"
  >
    {{ tag.name }}
  </CountCard>
</template>

<script setup lang="ts">
import { textToHsl } from '@/utils/formatters'
import type { CountSize } from '@/utils/genreSize'
import { useRouter } from '@/composables/useRouter'
import { useContextMenu } from '@/composables/useContextMenu'
import { defineAsyncComponent } from '@/utils/helpers'

import CountCard from '@/components/ui/CountCard.vue'

const props = defineProps<{ tag: Tag; size: CountSize }>()

const TagContextMenu = defineAsyncComponent(() => import('@/components/tag/TagContextMenu.vue'))

const { url } = useRouter()
const { openContextMenu } = useContextMenu()

const onContextMenu = (event: MouseEvent) => openContextMenu<'TAG'>(TagContextMenu, event, { tag: props.tag })
</script>
