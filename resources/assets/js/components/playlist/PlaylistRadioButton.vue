<template>
  <BtnGroup>
    <Btn
      v-koel-tooltip
      :class="{ 'live-border': isOnAir }"
      :data-on-air="isOnAir || undefined"
      :title="label"
      data-testid="playlist-radio-btn"
      variant="neutral"
      @click.prevent="onClick"
    >
      <RadioTowerIcon :size="16" />
      <span class="sr-only">{{ label }}</span>
    </Btn>
  </BtnGroup>
</template>

<script lang="ts" setup>
import { RadioTowerIcon } from 'lucide-vue-next'
import { computed, toRefs } from 'vue'
import { playlistRadioService } from '@/services/playlistRadioService'
import type { RadioSource } from '@/services/playlistRadioService'
import { copyText, defineAsyncComponent } from '@/utils/helpers'
import { useContextMenu } from '@/composables/useContextMenu'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { useMessageToaster } from '@/composables/useMessageToaster'

import Btn from '@/components/ui/form/Btn.vue'
import BtnGroup from '@/components/ui/form/BtnGroup.vue'

const props = defineProps<{ source: RadioSource }>()
const { source } = toRefs(props)

const ContextMenu = defineAsyncComponent(() => import('@/components/playlist/PlaylistRadioContextMenu.vue'))

const { openContextMenu } = useContextMenu()
const { toastSuccess } = useMessageToaster()

const isOnAir = computed(() => playlistRadioService.isOnAir(source.value))
const label = computed(() => (isOnAir.value ? 'On Air' : 'Broadcast as Radio'))

const broadcast = async () => {
  try {
    await copyText(await playlistRadioService.start(source.value))
    toastSuccess('Radio link copied.')
  } catch (error: unknown) {
    useErrorHandler().handleHttpError(error)
  }
}

const onClick = (event: MouseEvent) =>
  isOnAir.value ? openContextMenu<'PLAYLIST_RADIO'>(ContextMenu, event, { source: source.value }) : broadcast()
</script>
