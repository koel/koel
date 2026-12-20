<template>
  <ul>
    <MenuItem v-if="canStart" @click="start">Start a Session</MenuItem>
    <MenuItem @click="openJoinForm">Join with a Code…</MenuItem>
  </ul>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { listenTogetherService } from '@/services/listenTogetherService'
import { queueStore } from '@/stores/queueStore'
import { copyText, defineAsyncComponent } from '@/utils/helpers'
import { useContextMenu } from '@/composables/useContextMenu'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { useModal } from '@/composables/useModal'

const JoinListeningSessionForm = defineAsyncComponent(
  () => import('@/components/listen-together/JoinListeningSessionForm.vue'),
)
const ListeningSessionStartedDialog = defineAsyncComponent(
  () => import('@/components/listen-together/ListeningSessionStartedDialog.vue'),
)

const { MenuItem, trigger } = useContextMenu()
const { openModal } = useModal()

const canStart = computed(() => queueStore.all.length > 0)

const start = () =>
  trigger(async () => {
    try {
      await copyText(await listenTogetherService.start())
      openModal<'LISTENING_SESSION_STARTED'>(ListeningSessionStartedDialog)
    } catch (error: unknown) {
      useErrorHandler().handleHttpError(error)
    }
  })

const openJoinForm = () => trigger(() => openModal<'JOIN_LISTENING_SESSION_FORM'>(JoinListeningSessionForm))
</script>
