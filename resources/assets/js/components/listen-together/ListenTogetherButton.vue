<template>
  <div v-if="session || canListenTogether" class="flex items-center gap-1">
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
      :users="members"
      class="members flex! items-center"
    />
  </div>
</template>

<script lang="ts" setup>
import { faUserGroup } from '@fortawesome/free-solid-svg-icons'
import { computed } from 'vue'
import { listenTogetherService } from '@/services/listenTogetherService'
import { socketService } from '@/services/socketService'
import { userStore } from '@/stores/userStore'
import { defineAsyncComponent } from '@/utils/helpers'
import { useContextMenu } from '@/composables/useContextMenu'
import { useKoelPlus } from '@/composables/useKoelPlus'

import Btn from '@/components/ui/form/Btn.vue'
import BtnGroup from '@/components/ui/form/BtnGroup.vue'
import UserAvatarStack from '@/components/user/UserAvatarStack.vue'

const ContextMenu = defineAsyncComponent(() => import('@/components/listen-together/ListenTogetherContextMenu.vue'))
const StartContextMenu = defineAsyncComponent(
  () => import('@/components/listen-together/ListenTogetherStartContextMenu.vue'),
)

const { isPlus } = useKoelPlus()
const { openContextMenu } = useContextMenu()

const session = computed(() => listenTogetherService.state.session)
const members = computed(() =>
  (session.value?.members ?? []).toSorted(
    (a, b) => Number(b.id === userStore.current.id) - Number(a.id === userStore.current.id),
  ),
)
const awayMemberIds = computed(() =>
  (session.value?.members ?? []).filter(({ is_connected }) => !is_connected).map(({ id }) => id),
)
const canListenTogether = computed(() => isPlus.value && socketService.reachesBrowsers())

const onClick = (event: MouseEvent) =>
  session.value
    ? openContextMenu<'LISTEN_TOGETHER'>(ContextMenu, event, {})
    : openContextMenu<'LISTEN_TOGETHER_START'>(StartContextMenu, event, {})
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
