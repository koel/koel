<template>
  <ExcerptResultBlock>
    <template #header>Found in lyrics</template>

    <PlayableList
      ref="playableList"
      class="border border-k-fg-5 rounded-lg overflow-hidden"
      unvirtualized
      @press:enter="onPressEnter"
    >
      <template #below-artist="{ playable }: { playable: Playable }">
        <q class="text-[0.9rem] text-k-fg-70 whitespace-normal line-clamp-2">{{ lines.get(playable.id) }}</q>
      </template>
    </PlayableList>
  </ExcerptResultBlock>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { usePlayableList } from '@/composables/usePlayableList'
import { playback } from '@/services/playbackManager'
import type { LyricsMatch } from '@/stores/searchStore'

import ExcerptResultBlock from '@/components/screens/search/ExcerptResultBlock.vue'

const props = defineProps<{ matches: LyricsMatch[] }>()

const songs = computed(() => props.matches.map(({ song }) => song))
const lines = computed(() => new Map(props.matches.map(({ song, line }) => [song.id, line])))

const { PlayableList, playableList, selectedPlayables } = usePlayableList(songs, {}, { sortable: false })

const onPressEnter = () => selectedPlayables.value.length && playback().play(selectedPlayables.value[0])
</script>
