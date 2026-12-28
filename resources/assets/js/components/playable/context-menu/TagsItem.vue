<template>
  <ContextMenuTagsItem v-if="onlySongs" :taggables="playables as Song[]" />
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { getPlayableCollectionContentType } from '@/utils/typeGuards'

import ContextMenuTagsItem from '@/components/ui/context-menu/ContextMenuTagsItem.vue'

const props = defineProps<{ playables: Playable[] }>()

const onlySongs = computed(() => getPlayableCollectionContentType(props.playables) === 'songs')
</script>
