<template>
  <ScreenBase>
    <ScreenEmptyState>
      <template #icon>
        <Icon :icon="faUserGroup" />
      </template>

      You're invited to listen together.
      <span class="mt-6">
        <Btn :disabled="joining" data-testid="join-listening-session" size="large" @click.prevent="join">Join</Btn>
      </span>
    </ScreenEmptyState>
  </ScreenBase>
</template>

<script setup lang="ts">
import { faUserGroup } from '@fortawesome/free-solid-svg-icons'
import { ref } from 'vue'
import { logger } from '@/utils/logger'
import { listenTogetherService } from '@/services/listenTogetherService'
import { useRouter } from '@/composables/useRouter'
import { useErrorHandler } from '@/composables/useErrorHandler'

import Btn from '@/components/ui/form/Btn.vue'
import ScreenBase from '@/components/screens/ScreenBase.vue'
import ScreenEmptyState from '@/components/ui/ScreenEmptyState.vue'

const { go, url, getRouteParam } = useRouter()

const joining = ref(false)

const join = async () => {
  joining.value = true

  try {
    await listenTogetherService.join(getRouteParam('id'))
    go(url('queue'))
  } catch (error: unknown) {
    useErrorHandler('dialog').handleHttpError(error, {
      404: 'This Listen Together session has ended.',
    })
    logger.error(error)
    go(url('home'))
  } finally {
    joining.value = false
  }
}
</script>
