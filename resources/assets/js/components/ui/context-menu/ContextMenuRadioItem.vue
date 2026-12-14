<template>
  <MenuItem v-if="isOnAir" @click="copyRadioLink">Copy Radio Link</MenuItem>
  <MenuItem v-else @click="broadcast">Broadcast as Radio</MenuItem>
</template>

<script lang="ts" setup>
import { computed, onMounted } from 'vue'
import { playlistRadioService } from '@/services/playlistRadioService'
import type { RadioSource } from '@/services/playlistRadioService'
import { copyText } from '@/utils/helpers'
import { useContextMenu } from '@/composables/useContextMenu'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { useMessageToaster } from '@/composables/useMessageToaster'

const props = defineProps<{ source: RadioSource }>()

const { MenuItem, trigger } = useContextMenu()
const { toastSuccess } = useMessageToaster()
const { handleHttpError } = useErrorHandler()

const isOnAir = computed(() => playlistRadioService.isOnAir(props.source))

const broadcast = () =>
  trigger(async () => {
    try {
      await copyText(await playlistRadioService.start(props.source))
      toastSuccess('Radio link copied.')
    } catch (error: unknown) {
      handleHttpError(error)
    }
  })

const copyRadioLink = () =>
  trigger(async () => {
    await copyText(playlistRadioService.linkOf(props.source)!)
    toastSuccess('Radio link copied.')
  })

onMounted(() => {
  if (!playlistRadioService.hasFetchedLink(props.source)) {
    playlistRadioService.fetchLink(props.source).catch(handleHttpError)
  }
})
</script>
