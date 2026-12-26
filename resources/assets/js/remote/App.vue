<template>
  <div :class="{ standalone: inStandaloneMode }" class="h-screen bg-k-bg">
    <template v-if="authenticated">
      <AlbumArtOverlay v-if="showAlbumArtOverlay" :album="(state.streamable as Song).album_id" />

      <main class="h-screen flex flex-col items-center justify-between text-center relative z-1">
        <template v-if="connected">
          <template v-if="state.streamable">
            <StreamableDetails :streamable="state.streamable" />
            <RemoteFooter :streamable="state.streamable" />
          </template>

          <p v-else>No song is playing.</p>
        </template>
        <Scanner v-else />
      </main>
    </template>

    <div v-else class="h-screen flex flex-col items-center justify-center">
      <Auth @logged-in="onUserLoggedIn" />
    </div>

    <DialogBox ref="dialog" />
    <MessageToaster ref="toaster" />
    <UpdateNotification />
  </div>
</template>

<script lang="ts" setup>
import { computed, defineAsyncComponent, onMounted, provide, reactive, ref } from 'vue'
import { authService } from '@/services/authService'
import { socketService } from '@/services/socketService'
import { preferenceStore } from '@/stores/preferenceStore'
import { userStore } from '@/stores/userStore'
import { isSong } from '@/utils/typeGuards'
import { logger } from '@/utils/logger'
import type { RemoteState } from '@/remote/types'
import { DialogBoxKey, MessageToasterKey } from '@/config/symbols'

import DialogBox from '@/components/ui/DialogBox.vue'
import UpdateNotification from '@/components/ui/system-notices/UpdateNotification.vue'
import MessageToaster from '@/components/ui/message-toaster/MessageToaster.vue'

const StreamableDetails = defineAsyncComponent(() => import('@/remote/components/StreamableDetails.vue'))
const Scanner = defineAsyncComponent(() => import('@/remote/components/Scanner.vue'))
const RemoteFooter = defineAsyncComponent(() => import('@/remote/components/RemoteFooter.vue'))
const AlbumArtOverlay = defineAsyncComponent(() => import('@/components/ui/AlbumArtOverlay.vue'))
const Auth = defineAsyncComponent(() => import('@/components/auth/Auth.vue'))

const authenticated = ref(false)
const connected = ref(false)

const state = reactive<RemoteState>({
  streamable: null,
  volume: 0,
})

provide('state', state)

const dialog = ref<InstanceType<typeof DialogBox>>()
provide(DialogBoxKey, dialog)

const toaster = ref<InstanceType<typeof MessageToaster>>()
provide(MessageToasterKey, toaster)

const showAlbumArtOverlay = computed(() => {
  return preferenceStore.show_album_art_overlay && state.streamable && isSong(state.streamable)
})

const inStandaloneMode = ref(
  (window.navigator as any).standalone || window.matchMedia('(display-mode: standalone)').matches,
)

const init = async () => {
  try {
    userStore.init((await authService.getProfile()) as CurrentUser)
    await socketService.init()

    socketService
      .listen('SOCKET_STREAMABLE', playable => (state.streamable = playable))
      .listen('SOCKET_PLAYBACK_STOPPED', () => state.streamable && (state.streamable.playback_state = 'Stopped'))
      .listen('SOCKET_VOLUME_CHANGED', (volume: number) => (state.volume = volume))
      .listen('SOCKET_STATUS', (data: { streamable?: Streamable; volume: number }) => {
        state.volume = data.volume || 0
        state.streamable = data.streamable || null
        connected.value = true
      })
  } catch (error: unknown) {
    logger.error(error)
    authenticated.value = false
  }
}

const onUserLoggedIn = async () => {
  authenticated.value = true
  await init()
}

onMounted(async () => {
  // The app has just been initialized, check if we can get the user data with an already existing token
  if (authService.hasApiToken()) {
    authenticated.value = true
    await init()
  }
})
</script>

<style scoped>
@reference '@css/app.css';
.standalone {
  @apply pt-[20px];

  :deep(.cover) {
    width: calc(80vw - 4px);
    height: calc(80vw - 4px);
  }
}
</style>
