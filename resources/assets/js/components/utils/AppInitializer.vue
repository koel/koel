<template>
  <slot />
</template>

<script lang="ts" setup>
import { onMounted } from 'vue'
import { useAuthorization } from '@/composables/useAuthorization'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { useOverlay } from '@/composables/useOverlay'
import { commonStore } from '@/stores/commonStore'
import { tagStore } from '@/stores/tagStore'
import { isLeavingOnPurpose } from '@/utils/helpers'
import { preferenceStore as preferences } from '@/stores/preferenceStore'
import { shouldWarnUponWindowUnload as shouldWarnAboutOfflineCaching } from '@/composables/useOfflinePlayback'
import { useUpload } from '@/composables/useUpload'

const emits = defineEmits<{
  (e: 'success'): void
  (e: 'error', err: unknown): void
}>()

const { showOverlay, hideOverlay } = useOverlay()
const { currentUser } = useAuthorization()
const { handleHttpError } = useErrorHandler()
const { unfinishedUploadCount } = useUpload()

/**
 * Request for notification permission if it's not provided and the user is OK with notifications.
 */
const requestNotificationPermission = async () => {
  if (
    preferences.show_now_playing_notification &&
    window.Notification &&
    window.Notification.permission !== 'granted'
  ) {
    preferences.show_now_playing_notification = (await window.Notification.requestPermission()) === 'denied'
  }
}

onMounted(async () => {
  showOverlay({ message: 'Just a little patience…' })

  try {
    await commonStore.init()
    tagStore.fetchAll()

    await requestNotificationPermission()

    window.addEventListener('beforeunload', (e: BeforeUnloadEvent) => {
      if (isLeavingOnPurpose()) {
        return
      }

      if (unfinishedUploadCount.value > 0 || shouldWarnAboutOfflineCaching() || preferences.confirm_before_closing) {
        e.preventDefault()
        e.returnValue = ''
      }
    })

    const { broadcastSubscriber } = await import('@/services/broadcastSubscriber')
    broadcastSubscriber.init(currentUser.value.id, currentUser.value.organization_id)

    const { socketService } = await import('@/services/socketService')

    if (await socketService.init()) {
      const { socketListener } = await import('@/services/socketListener')
      socketListener.listen()

      const { listenTogetherService } = await import('@/services/listenTogetherService')
      void listenTogetherService.rejoin()
    }

    emits('success')
  } catch (error: unknown) {
    handleHttpError(error)
    emits('error', error)
  } finally {
    hideOverlay()
  }
})
</script>
