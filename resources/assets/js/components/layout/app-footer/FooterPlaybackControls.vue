<template>
  <div class="playback-controls flex flex-1 flex-col justify-center">
    <div class="flex items-center justify-between md:justify-center gap-5 md:gap-12 px-4 md:px-0">
      <FavoriteButton
        v-if="streamable && !isPlayableOnlyThroughSession(streamable)"
        :favorite="streamable.favorite"
        class="text-base scale-105 origin-top"
        @toggle="toggleFavorite"
      />

      <button v-else type="button" />
      <!-- a placeholder to maintain the asymmetric layout -->

      <FooterBtn
        :class="isRadio && 'pointer-events-none opacity-30 cursor-not-allowed'"
        class="text-2xl"
        @click.prevent="playPrev"
      >
        <Icon :icon="faStepBackward" />
        <span class="sr-only">Play previous in queue</span>
      </FooterBtn>

      <PlayButton />

      <FooterBtn
        :class="isRadio && 'pointer-events-none opacity-30 cursor-not-allowed'"
        class="text-2xl"
        @click.prevent="playNext"
      >
        <Icon :icon="faStepForward" />
        <span class="sr-only">Play next in queue</span>
      </FooterBtn>

      <RepeatModeSwitch :class="isRadio && 'pointer-events-none opacity-30 cursor-not-allowed'" class="text-base" />
    </div>
  </div>
</template>

<script lang="ts" setup>
import { faStepBackward, faStepForward } from '@fortawesome/free-solid-svg-icons'
import { computed, ref } from 'vue'
import { isPlayableOnlyThroughSession, requireInjection } from '@/utils/helpers'
import { CurrentStreamableKey } from '@/config/symbols'
import { playableStore } from '@/stores/playableStore'
import { playback } from '@/services/playbackManager'
import { radioStationStore } from '@/stores/radioStationStore'

import RepeatModeSwitch from '@/components/ui/RepeatModeSwitch.vue'
import PlayButton from '@/components/ui/FooterPlayButton.vue'
import FooterBtn from '@/components/layout/app-footer/FooterButton.vue'
import FavoriteButton from '@/components/ui/FavoriteButton.vue'

const streamable = requireInjection(CurrentStreamableKey, ref())

const isRadio = computed(() => streamable.value?.type === 'radio-stations')

const playPrev = async () => isRadio.value || (await playback().playPrev())
const playNext = async () => isRadio.value || (await playback().playNext())

const toggleFavorite = () => {
  if (isRadio.value) {
    radioStationStore.toggleFavorite(streamable.value as RadioStation)
  } else {
    playableStore.toggleFavorite(streamable.value as Playable)
  }
}
</script>

<style lang="postcss" scoped>
@reference '@css/app.pcss';
:fullscreen .playback-controls {
  @apply scale-125;
}
</style>
