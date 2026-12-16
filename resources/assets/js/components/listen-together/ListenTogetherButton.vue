<template>
  <div v-if="session || canStart" class="flex items-center gap-1">
    <BtnGroup>
      <Btn
        v-koel-tooltip
        :class="{ 'live-border': session }"
        data-testid="listen-together-btn"
        title="Listen Together"
        variant="neutral"
        @click.prevent="onClick"
      >
        <Icon :icon="faUserGroup" fixed-width />
        <span class="sr-only">Listen Together</span>
      </Btn>
    </BtnGroup>

    <UserAvatarStack
      v-if="session"
      :away-user-ids="awayMemberIds"
      :users="session.members"
      class="members flex! items-center"
    />
  </div>
</template>

<script lang="ts" setup>
import { faUserGroup } from '@fortawesome/free-solid-svg-icons'
import { computed } from 'vue'
import { listenTogetherService } from '@/services/listenTogetherService'
import { socketService } from '@/services/socketService'
import { queueStore } from '@/stores/queueStore'
import { copyText, defineAsyncComponent } from '@/utils/helpers'
import { useContextMenu } from '@/composables/useContextMenu'
import { useErrorHandler } from '@/composables/useErrorHandler'
import { useKoelPlus } from '@/composables/useKoelPlus'
import { useMessageToaster } from '@/composables/useMessageToaster'

import Btn from '@/components/ui/form/Btn.vue'
import BtnGroup from '@/components/ui/form/BtnGroup.vue'
import UserAvatarStack from '@/components/user/UserAvatarStack.vue'

const ContextMenu = defineAsyncComponent(() => import('@/components/listen-together/ListenTogetherContextMenu.vue'))

const { isPlus } = useKoelPlus()
const { toastSuccess } = useMessageToaster()
const { openContextMenu } = useContextMenu()

const session = computed(() => listenTogetherService.state.session)
const awayMemberIds = computed(() =>
  (session.value?.members ?? []).filter(({ is_connected }) => !is_connected).map(({ id }) => id),
)
const canStart = computed(() => isPlus.value && socketService.reachesBrowsers() && queueStore.all.length > 0)

const start = async () => {
  try {
    await copyText(await listenTogetherService.start())
    toastSuccess('Invite link copied.')
  } catch (error: unknown) {
    useErrorHandler().handleHttpError(error)
  }
}

const onClick = (event: MouseEvent) =>
  session.value ? openContextMenu<'LISTEN_TOGETHER'>(ContextMenu, event, {}) : start()
</script>

<style lang="postcss" scoped>
.members {
  :deep(ul),
  :deep(li) {
    display: flex;
  }

  :deep(img) {
    height: calc(2.5rem + 2px);
    width: auto;
  }
}
</style>
