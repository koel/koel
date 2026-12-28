<template>
  <SettingGroup>
    <template #title>
      <span class="inline-flex items-center gap-2">
        <img :src="sonosphereLogo" alt="" height="20" width="20" />
        Sonosphere
      </span>
    </template>

    <div v-if="connected" data-testid="sonosphere-connected">
      <p>Your Sonosphere account is connected. {{ appName }} will submit your listens as you play.</p>
      <div class="mt-4">
        <Btn type="button" variant="ghost" bordered @click.prevent="disconnect">Disconnect</Btn>
      </div>
    </div>

    <form v-else data-testid="sonosphere-form" @submit.prevent="handleSubmit">
      <p>
        Connect your Sonosphere account to submit your listens as you play. Create a ListenBrainz token under your
        <a
          class="text-k-highlight hover:text-k-fg"
          href="https://sonosphere.fm/settings/applications"
          rel="noopener"
          target="_blank"
        >
          Sonosphere settings
        </a>
        and paste it below.
      </p>
      <div class="mt-4 flex items-start gap-2 lg:w-1/2">
        <div class="flex-1">
          <PasswordField
            v-model="data.token"
            autocomplete="off"
            name="token"
            placeholder="Sonosphere user token"
            required
          />
        </div>
        <Btn :disabled="loading" type="submit">Connect</Btn>
      </div>
    </form>
  </SettingGroup>
</template>

<script lang="ts" setup>
import sonosphereLogo from '@/../img/logos/sonosphere.svg'

import { computed } from 'vue'
import { http } from '@/services/http'
import { useAuthorization } from '@/composables/useAuthorization'
import { useBranding } from '@/composables/useBranding'
import { useForm } from '@/composables/useForm'
import { useMessageToaster } from '@/composables/useMessageToaster'

import Btn from '@/components/ui/form/Btn.vue'
import PasswordField from '@/components/ui/form/PasswordField.vue'
import SettingGroup from '@/components/screens/settings/SettingGroup.vue'

const { currentUser } = useAuthorization()
const { name: appName } = useBranding()
const { toastSuccess } = useMessageToaster()

const connected = computed(() => Boolean(currentUser.value.preferences.sonosphere_token))

const { data, loading, handleSubmit } = useForm<{ token: string }>({
  initialValues: { token: '' },
  toast: {
    loading: 'Connecting…',
    success: 'Sonosphere account connected.',
  },
  onSubmit: async ({ token }) => {
    await http.post('sonosphere/token', { token })
    return token
  },
  onSuccess: (token: string) => (currentUser.value.preferences.sonosphere_token = token),
})

const disconnect = async () => {
  await http.delete('sonosphere/token')
  currentUser.value.preferences.sonosphere_token = undefined
  toastSuccess('Sonosphere account disconnected.')
}
</script>
