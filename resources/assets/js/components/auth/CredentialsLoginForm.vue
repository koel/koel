<template>
  <AuthFormCard :failed data-testid="login-form" @submit="handleSubmit">
    <FormRow>
      <TextInput v-model="data.email" :autofocus="!loginHint" :placeholder="emailPlaceholder" required type="email" />
    </FormRow>

    <FormRow>
      <PasswordField
        v-model="data.password"
        :autofocus="Boolean(loginHint)"
        :placeholder="passwordPlaceholder"
        required
      />
    </FormRow>

    <FormRow>
      <Btn class="w-full" data-testid="submit" :disabled="loading" type="submit">Log In</Btn>
    </FormRow>

    <div v-if="forgotPasswordUrl">
      <a :href="forgotPasswordHref" class="text-right text-[.95rem] text-k-fg-70">Forgot password?</a>
    </div>

    <div v-else-if="canResetPassword">
      <button class="text-right text-[.95rem] text-k-fg-70" type="button" @click.prevent="$emit('forgotPassword')">
        Forgot password?
      </button>
    </div>
  </AuthFormCard>
</template>

<script lang="ts" setup>
import { computed, onBeforeUnmount, ref } from 'vue'
import { Filter } from '@/config/hooks'
import { applyFilters } from '@/hooks'
import { authService } from '@/services/authService'
import { isHttpError } from '@/services/http'
import { logger } from '@/utils/logger'
import { useForm } from '@/composables/useForm'
import { useMessageToaster } from '@/composables/useMessageToaster'

import Btn from '@/components/ui/form/Btn.vue'
import PasswordField from '@/components/ui/form/PasswordField.vue'
import TextInput from '@/components/ui/form/TextInput.vue'
import FormRow from '@/components/ui/form/FormRow.vue'
import AuthFormCard from '@/components/auth/AuthFormCard.vue'

const emit = defineEmits<{
  (e: 'loggedIn'): void
  (e: 'twoFactorRequired', loginToken: string): void
  (e: 'forgotPassword'): void
}>()

const demoAccount = window.KOEL.demo_account || {
  email: 'demo@koel.dev',
  password: 'demo',
}

const { toastError } = useMessageToaster()

const failed = ref(false)
const canResetPassword = window.KOEL.mailer_configured && !window.KOEL.is_demo
const emailPlaceholder = window.KOEL.is_demo ? demoAccount.email : 'Your email address'
const passwordPlaceholder = window.KOEL.is_demo ? demoAccount.password : 'Your password'
const forgotPasswordUrl = applyFilters<string | null>(Filter.FORGOT_PASSWORD_URL, null)

const takeLoginHint = () => {
  const url = new URL(window.location.href)
  const hint = url.searchParams.get('login_hint') ?? ''

  if (url.searchParams.has('login_hint')) {
    url.searchParams.delete('login_hint')
    window.history.replaceState(window.history.state, '', url)
  }

  return hint
}

const loginHint = takeLoginHint()

let errorResetTimer: number | null = null

const clearErrorResetTimer = () => {
  if (errorResetTimer !== null) {
    window.clearTimeout(errorResetTimer)
    errorResetTimer = null
  }
}

const { data, loading, handleSubmit } = useForm<{ email: string; password: string }>({
  initialValues: window.KOEL.is_demo
    ? demoAccount
    : {
        email: loginHint,
        password: '',
      },
  toast: {
    loading: 'Logging in…',
  },
  onSubmit: async ({ email, password }) => await authService.login(email, password),
  onSuccess: challenge => {
    failed.value = false
    data.password = ''

    if (challenge) {
      emit('twoFactorRequired', challenge.login_token)
      return
    }

    emit('loggedIn')
  },
  onError: (error: unknown) => {
    failed.value = true
    logger.error(error)

    if (isHttpError(error) && error.response.status === 429) {
      toastError('Too many attempts. Try again in a minute.')
    }

    clearErrorResetTimer()
    errorResetTimer = window.setTimeout(() => {
      failed.value = false
      errorResetTimer = null
    }, 2000)
  },
})

const forgotPasswordHref = computed(() => {
  if (!forgotPasswordUrl) {
    return undefined
  }

  const url = new URL(forgotPasswordUrl, window.location.href)

  if (data.email) {
    url.searchParams.set('email', data.email)
  }

  return url.toString()
})

onBeforeUnmount(clearErrorResetTimer)
</script>
