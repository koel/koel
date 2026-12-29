<template>
  <SettingGroup>
    <template #title>
      <span class="inline-flex items-center gap-2">
        <span class="text-(--lastfm-color)">
          <Icon :icon="faLastfm" />
        </span>
        Last.fm
      </span>
    </template>

    <div v-if="useLastfm" data-testid="lastfm-integrated">
      <p>
        Last.fm integration is enabled.
        {{ appName }} will attempt to retrieve album and artist information from Last.fm.
      </p>
      <p v-if="connected">It appears that you have connected your Last.fm account as well – Perfect!</p>
      <p v-else>You can also connect your Last.fm account here.</p>
      <p>
        Connecting {{ appName }} and your Last.fm account enables such exciting features as
        <a
          class="text-k-highlight hover:text-k-fg"
          href="https://www.last.fm/about/trackmymusic"
          rel="noopener"
          target="_blank"
          >scrobbling</a
        >.
      </p>
      <div class="buttons mt-4 space-x-2">
        <Btn variant="ghost" bordered @click.prevent="connect">{{ connected ? 'Reconnect' : 'Connect' }}</Btn>
        <Btn variant="ghost" bordered v-if="connected" class="disconnect" @click.prevent="disconnect">Disconnect</Btn>
      </div>
    </div>

    <div v-else data-testid="lastfm-not-integrated">
      <p>
        Last.fm integration is not enabled.
        <span v-if="currentUserCan.manageSettings()" data-testid="lastfm-admin-instruction">
          Check
          <a
            class="text-k-highlight hover:text-k-fg"
            href="https://docs.koel.dev/service-integrations#last-fm"
            target="_blank"
            >documentation</a
          >
          for integration instructions.
        </span>
        <span v-else data-testid="lastfm-user-instruction"> Try politely asking an administrator to enable it. </span>
      </p>
    </div>
  </SettingGroup>
</template>

<script lang="ts">
import { forceReloadWindow } from '@/utils/helpers'

const reloadOnceConnected = (event: MessageEvent) => {
  if (event.origin === window.location.origin && event.data === 'lastfm-connected') {
    forceReloadWindow()
  }
}
</script>

<script lang="ts" setup>
import { faLastfm } from '@fortawesome/free-brands-svg-icons'
import { computed, defineAsyncComponent } from 'vue'
import { http } from '@/services/http'
import { useAuthorization } from '@/composables/useAuthorization'
import { useThirdPartyServices } from '@/composables/useThirdPartyServices'
import { usePolicies } from '@/composables/usePolicies'
import { useBranding } from '@/composables/useBranding'

import SettingGroup from '@/components/screens/settings/SettingGroup.vue'

const Btn = defineAsyncComponent(() => import('@/components/ui/form/Btn.vue'))

const { currentUser } = useAuthorization()
const { currentUserCan } = usePolicies()
const { useLastfm } = useThirdPartyServices()
const { name: appName } = useBranding()

const connected = computed(() => Boolean(currentUser.value.preferences.lastfm_session_key))

/**
 * Connect the current user to Last.fm.
 * This method opens a new window.
 * Koel will reload once the connection is successful.
 * The window is opened before the request so that popup blockers don't stop it.
 */
const connect = async () => {
  window.addEventListener('message', reloadOnceConnected)
  const popup = window.open('', '_blank', 'toolbar=no,titlebar=no,location=no,width=1024,height=640')
  const { url } = await http.get<{ url: string }>('lastfm/authorization-url')
  popup?.location.assign(url)
}

const disconnect = async () => {
  await http.delete('lastfm/disconnect')
  forceReloadWindow()
}
</script>

<style scoped>
section {
  --lastfm-color: #d31f27;
}
</style>
