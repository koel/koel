import { computed, ref } from 'vue'
import { aiService } from '@/services/aiService'
import { queueStore } from '@/stores/queueStore'
import { radioStationStore } from '@/stores/radioStationStore'

let idCounter = 0

const messages = ref<AiChatMessage[]>([])
const loading = ref(false)

export const useAiChat = () => {
  const hasMessages = computed(() => messages.value.length > 0)

  const addUserMessage = (text: string) => {
    messages.value.push({
      id: `msg-${++idCounter}`,
      role: 'user',
      content: text,
      error: false,
    })
  }

  const addAssistantMessage = (text: string, error = false, plainText = false) => {
    messages.value.push({
      id: `msg-${++idCounter}`,
      role: 'assistant',
      content: text,
      error,
      plainText,
    })
  }

  const sendPrompt = async (text: string) => {
    addUserMessage(text)
    loading.value = true
    let reply: AiChatMessage | null = null

    const showText = (piece: string) => {
      if (!reply) {
        addAssistantMessage('')
        reply = messages.value[messages.value.length - 1]
      }

      reply.content += piece
    }

    const showFinalReply = (content: string, error = false, plainText = false) => {
      if (!reply) {
        addAssistantMessage(content, error, plainText)
        return
      }

      reply.content = content
      reply.error = error
      reply.plainText = plainText
    }

    try {
      const response = await aiService.prompt(
        text,
        {
          songId: queueStore.current?.id,
          radioStationId: radioStationStore.current?.id,
        },
        showText,
      )

      const result = aiService.handleResponse(response)
      const showsLyrics = result.action === 'show_lyrics' || result.action === 'update_lyrics'
      showFinalReply(result.message, false, showsLyrics)

      return result
    } catch (e: unknown) {
      showFinalReply('Something went wrong. Please try again.', true)
      throw e
    } finally {
      loading.value = false
    }
  }

  const clearHistory = () => {
    messages.value = []
    aiService.resetConversation()
  }

  return {
    messages,
    loading,
    hasMessages,
    sendPrompt,
    clearHistory,
  }
}
