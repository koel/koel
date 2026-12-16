<template>
  <Teleport v-if="glowing" :to="fullscreenElement ?? 'body'">
    <div
      aria-hidden="true"
      class="listen-together-glow fixed inset-0 z-1000 pointer-events-none"
      data-testid="listen-together-glow"
    >
      <span class="top" />
      <span class="bottom" />
      <span class="left" />
      <span class="right" />
    </div>
  </Teleport>
</template>

<script lang="ts" setup>
import { useEventListener } from '@vueuse/core'
import { computed, shallowRef } from 'vue'
import { listenTogetherService } from '@/services/listenTogetherService'
import { preferenceStore as preferences } from '@/stores/preferenceStore'
import { userStore } from '@/stores/userStore'

const fullscreenElement = shallowRef(document.fullscreenElement)
const hasCompany = computed(
  () =>
    listenTogetherService.state.session?.members.some(
      member => member.is_connected && member.id !== userStore.current.id,
    ) ?? false,
)
const glowing = computed(() => hasCompany.value && preferences.show_listen_together_glow)

useEventListener(document, 'fullscreenchange', () => (fullscreenElement.value = document.fullscreenElement))
</script>
