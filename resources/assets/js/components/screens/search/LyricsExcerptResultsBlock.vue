<template>
  <ExcerptResultBlock>
    <template #header>Found in lyrics</template>

    <PlayableList
      ref="playableList"
      class="border border-k-fg-5 rounded-lg overflow-hidden"
      unvirtualized
      @press:enter="onPressEnter"
    />
  </ExcerptResultBlock>
</template>

<script lang="ts" setup>
import { toRef } from 'vue'
import { usePlayableList } from '@/composables/usePlayableList'
import { playback } from '@/services/playbackManager'

import ExcerptResultBlock from '@/components/screens/search/ExcerptResultBlock.vue'

const props = defineProps<{ songs: Song[] }>()

const { PlayableList, playableList, selectedPlayables } = usePlayableList(
  toRef(props, 'songs'),
  {},
  { sortable: false },
)

const onPressEnter = () => selectedPlayables.value.length && playback().play(selectedPlayables.value[0])
</script>
