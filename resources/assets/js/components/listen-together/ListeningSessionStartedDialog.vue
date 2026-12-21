<template>
  <div class="narrow max-w-[420px]" data-testid="listening-session-started" @keydown.esc="close">
    <header>
      <h1>Session started</h1>
    </header>

    <main class="space-y-4">
      <p>
        Send your friends the
        <a :href="inviteLink" class="text-k-highlight hover:text-k-fg" target="_blank">invite link</a>
        (already in your clipboard), or have them enter this code:
      </p>
      <ListeningSessionCode :code="code" class="w-fit mx-auto" />
    </main>

    <footer>
      <Btn v-koel-focus @click.prevent="close">Got it</Btn>
    </footer>
  </div>
</template>

<script lang="ts" setup>
import { listenTogetherService } from '@/services/listenTogetherService'

import Btn from '@/components/ui/form/Btn.vue'
import ListeningSessionCode from '@/components/listen-together/ListeningSessionCode.vue'

const emit = defineEmits<{ (e: 'close'): void }>()

const code = listenTogetherService.state.session!.code
const inviteLink = listenTogetherService.inviteLink()

const close = () => emit('close')
</script>
