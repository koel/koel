<template>
  <div class="relative" data-testid="song-list-controls">
    <div class="flex gap-2 flex-wrap">
      <BtnGroup uppercase>
        <template v-if="altPressed">
          <Btn
            v-if="selectedPlayables.length < 2 && filteredPlayables.length"
            v-koel-tooltip="'Play all. Press Alt/⌥ to change mode.'"
            variant="highlight"
            class="btn-play-all"
            @click.prevent="playAll"
          >
            <Icon :icon="faPlay" fixed-width />
            <span class="sr-only">Play</span>
            All
          </Btn>

          <Btn
            v-if="selectedPlayables.length > 1"
            v-koel-tooltip="'Play selected. Press Alt/⌥ to change mode.'"
            variant="highlight"
            class="btn-play-selected"
            @click.prevent="playSelected"
          >
            <Icon :icon="faPlay" fixed-width />
            <span class="sr-only">Play</span>
            Selected
          </Btn>
        </template>

        <template v-else>
          <Btn
            v-if="selectedPlayables.length < 2 && filteredPlayables.length"
            v-koel-tooltip="'Shuffle all. Press Alt/⌥ to change mode.'"
            variant="highlight"
            class="btn-shuffle-all"
            data-testid="btn-shuffle-all"
            @click.prevent="shuffle"
          >
            <Icon :icon="faRandom" fixed-width />
            <span class="sr-only">Shuffle</span>
            All
          </Btn>

          <Btn
            v-if="selectedPlayables.length > 1"
            v-koel-tooltip="'Shuffle selected. Press Alt/⌥ to change mode.'"
            variant="highlight"
            class="btn-shuffle-selected"
            data-testid="btn-shuffle-selected"
            @click.prevent="shuffleSelected"
          >
            <Icon :icon="faRandom" fixed-width />
            <span class="sr-only">Shuffle</span>
            Selected
          </Btn>
        </template>
      </BtnGroup>

      <slot name="after-play" />

      <BtnGroup v-if="config.clearQueue">
        <Btn v-koel-tooltip variant="neutral" @click.prevent="clearQueue">
          <ListXIcon :size="16" />
          <span class="sr-only">Clear queue</span>
        </Btn>
      </BtnGroup>

      <BtnGroup v-if="config.refresh">
        <Btn variant="neutral" v-if="config.refresh" @click.prevent="refresh">
          <Icon :icon="faRotateRight" fixed-width />
          <span class="sr-only">Refresh</span>
        </Btn>
      </BtnGroup>

      <BtnGroup v-if="config.filter && allPlayables.length">
        <ListFilter />
      </BtnGroup>

      <slot />
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ListXIcon } from 'lucide-vue-next'
import { faPlay, faRandom, faRotateRight } from '@fortawesome/free-solid-svg-icons'
import type { Ref } from 'vue'
import { onBeforeUnmount, onMounted, ref, toRef } from 'vue'
import { FilteredPlayablesKey, PlayablesKey, SelectedPlayablesKey } from '@/config/symbols'
import { requireInjection } from '@/utils/helpers'

import Btn from '@/components/ui/form/Btn.vue'
import BtnGroup from '@/components/ui/form/BtnGroup.vue'
import ListFilter from '@/components/ui/ListFilter.vue'

const props = defineProps<{ config: PlayableListControlsConfig }>()

const emit = defineEmits<{
  (e: 'play-all' | 'play-selected', shuffle: boolean): void
  (e: 'filter', keywords: string): void
  (e: 'clear-queue' | 'delete-playlist' | 'refresh'): void
}>()

const config = toRef(props, 'config')

const [allPlayables] = requireInjection<[Ref<Playable[]>]>(PlayablesKey)
const [filteredPlayables] = requireInjection<[Ref<Playable[]>]>(FilteredPlayablesKey)
const [selectedPlayables] = requireInjection<[Ref<Playable[]>]>(SelectedPlayablesKey)

const altPressed = ref(false)

const shuffle = () => emit('play-all', true)
const shuffleSelected = () => emit('play-selected', true)
const playAll = () => emit('play-all', false)
const playSelected = () => emit('play-selected', false)
const clearQueue = () => emit('clear-queue')
const refresh = () => emit('refresh')
const registerKeydown = (event: KeyboardEvent) => event.key === 'Alt' && (altPressed.value = true)
const registerKeyup = (event: KeyboardEvent) => event.key === 'Alt' && (altPressed.value = false)

onMounted(() => {
  window.addEventListener('keydown', registerKeydown)
  window.addEventListener('keyup', registerKeyup)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', registerKeydown)
  window.removeEventListener('keyup', registerKeyup)
})
</script>
