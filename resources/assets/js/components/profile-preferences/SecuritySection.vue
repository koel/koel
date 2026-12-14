<template>
  <div class="flex flex-col gap-6">
    <section
      v-for="(subsection, index) in subsections"
      :key="index"
      class="rounded-xl border border-k-fg-10 bg-k-fg-3 p-6"
    >
      <component :is="subsection" />
    </section>
  </div>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { useAuthorization } from '@/composables/useAuthorization'

import ChangePasswordForm from '@/components/profile-preferences/ChangePasswordForm.vue'
import TwoFactorAuthSettings from '@/components/auth/two-factor/TwoFactorAuthSettings.vue'
import PasskeySettings from '@/components/auth/passkey/PasskeySettings.vue'
import OtherSessions from '@/components/auth/OtherSessions.vue'

const { currentUser } = useAuthorization()

const subsections = computed(() => {
  if (!window.KOEL.is_demo) {
    return [ChangePasswordForm, TwoFactorAuthSettings, PasskeySettings, OtherSessions]
  }

  return currentUser.value.two_factor ? [ChangePasswordForm, TwoFactorAuthSettings] : [ChangePasswordForm]
})
</script>
