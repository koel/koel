<template>
  <slot />
</template>

<script lang="ts" setup>
import { onMounted } from 'vue'
import { useMessageToaster } from '@/composables/useMessageToaster'
import { useRouter } from '@/composables/useRouter'
import { eventBus } from '@/utils/eventBus'
import { authService } from '@/services/authService'
import { forceReloadWindow } from '@/utils/helpers'

let go: ReturnType<typeof useRouter>['go']
let toastInfo: ReturnType<typeof useMessageToaster>['toastInfo']

onMounted(() => {
  go = useRouter().go
  toastInfo = useMessageToaster().toastInfo
})

eventBus.on('LOG_OUT', async () => {
  await authService.logout()
  go('/')
  forceReloadWindow()
})

eventBus.on('LISTENING_SESSION_ENDED_BY_HOST', () => toastInfo('The host ended the session.'))
</script>
