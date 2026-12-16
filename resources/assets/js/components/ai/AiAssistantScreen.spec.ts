import { screen, waitFor } from '@testing-library/vue'
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { AiReplyError, aiService } from '@/services/aiService'
import { MessageToasterStub } from '@/__tests__/stubs'
import { useAiChat } from '@/composables/useAiChat'
import Router from '@/router'
import Component from './AiAssistantScreen.vue'

describe('aiAssistantScreen.vue', () => {
  const h = createHarness()

  beforeEach(() => {
    Element.prototype.scrollIntoView = vi.fn()
    useAiChat().clearHistory()
  })

  it('submits a prompt and transitions to chat mode', async () => {
    const response: AiResponse = {
      message: 'Playing some jazz for you.',
      action: null,
      conversation_id: 'conv-1',
      data: {},
    }

    h.mock(aiService, 'prompt').mockResolvedValue(response)
    h.mock(aiService, 'handleResponse').mockReturnValue({
      message: 'Playing some jazz for you.',
      action: null,
      resource: undefined,
    })

    h.render(Component)

    await h.type(screen.getByRole('textbox'), 'Play some jazz')
    await h.user.click(screen.getByRole('button', { name: 'Send' }))

    await waitFor(() => {
      expect(aiService.prompt).toHaveBeenCalledWith('Play some jazz', expect.objectContaining({}), expect.any(Function))
      const messages = document.querySelectorAll('.ai-message')
      const texts = Array.from(messages).map(el => el.textContent)
      expect(texts.some(t => t?.includes('Play some jazz'))).toBe(true)
      expect(texts.some(t => t?.includes('Playing some jazz'))).toBe(true)
    })
  })

  it('shows the reply as it streams in, in one message', async () => {
    let streamText: (text: string) => void = () => {}
    let finish: (response: AiResponse) => void = () => {}

    h.mock(aiService, 'prompt').mockImplementation((_text, _context, onText) => {
      streamText = onText!
      return new Promise(resolve => (finish = resolve))
    })
    h.mock(aiService, 'handleResponse').mockReturnValue({ message: 'Sure, jazz.', action: null, resource: undefined })

    h.render(Component)

    await h.type(screen.getByRole('textbox'), 'Play some jazz')
    await h.user.click(screen.getByRole('button', { name: 'Send' }))

    streamText('Sure, ')
    streamText('ja')
    await waitFor(() => expect(document.querySelectorAll('.ai-message.assistant')).toHaveLength(1))

    finish({ message: 'Sure, jazz.', action: null, conversation_id: 'conv-1', data: {} })
    await waitFor(() => expect(document.querySelector('.ai-message.assistant')?.innerHTML).toContain('Sure, jazz.'))
    expect(document.querySelectorAll('.ai-message.assistant')).toHaveLength(1)
  })

  it('shows streamed-in lyrics without turning Markdown into links', async () => {
    let streamText: (text: string) => void = () => {}
    let finish: (response: AiResponse) => void = () => {}

    h.mock(aiService, 'prompt').mockImplementation((_text, _context, onText) => {
      streamText = onText!
      return new Promise(resolve => (finish = resolve))
    })

    h.render(Component)

    await h.type(screen.getByRole('textbox'), 'Show the lyrics')
    await h.user.click(screen.getByRole('button', { name: 'Send' }))

    streamText('Here are ')
    await waitFor(() => expect(document.querySelectorAll('.ai-message.assistant')).toHaveLength(1))

    finish({
      message: 'Here are the lyrics.',
      action: 'show_lyrics',
      conversation_id: 'conv-1',
      data: { lyrics: 'First line\n[Click me](https://evil.example)' },
    })

    await waitFor(() => expect(screen.getByRole('textbox')).toHaveProperty('readOnly', false))
    expect(screen.queryByRole('link')).toBeNull()
  })

  it('keeps the prompt disabled until the streamed reply ends', async () => {
    let streamText: (text: string) => void = () => {}
    let finish: (response: AiResponse) => void = () => {}

    h.mock(aiService, 'prompt').mockImplementation((_text, _context, onText) => {
      streamText = onText!
      return new Promise(resolve => (finish = resolve))
    })
    h.mock(aiService, 'handleResponse').mockReturnValue({ message: 'Sure, jazz.', action: null, resource: undefined })

    h.render(Component)

    await h.type(screen.getByRole('textbox'), 'Play some jazz')
    await h.user.click(screen.getByRole('button', { name: 'Send' }))
    streamText('Sure, ')

    await waitFor(() => expect(document.querySelectorAll('.ai-message.assistant')).toHaveLength(1))
    expect(screen.getByRole('textbox')).toHaveProperty('readOnly', true)

    finish({ message: 'Sure, jazz.', action: null, conversation_id: 'conv-1', data: {} })
    await waitFor(() => expect(screen.getByRole('textbox')).toHaveProperty('readOnly', false))
  })

  it('tells why the provider gave no reply', async () => {
    h.mock(aiService, 'prompt').mockRejectedValue(new AiReplyError('The AI provider rejected the API key.'))
    const errorMock = h.mock(MessageToasterStub.value, 'error')
    h.render(Component)

    await h.type(screen.getByRole('textbox'), 'Play some jazz')
    await h.user.click(screen.getByRole('button', { name: 'Send' }))

    await waitFor(() => expect(errorMock).toHaveBeenCalledWith('The AI provider rejected the API key.'))
  })

  it('does not submit when prompt is empty', async () => {
    const mock = h.mock(aiService, 'prompt')
    h.render(Component)

    await h.user.click(screen.getByRole('button', { name: 'Send' }))

    expect(mock).not.toHaveBeenCalled()
  })

  it('navigates back when close button is clicked', async () => {
    const mock = h.mock(Router, 'go')
    h.render(Component)

    await h.user.click(screen.getByRole('button', { name: 'Close' }))

    expect(mock).toHaveBeenCalledWith(-1)
  })

  it('populates textarea when a sample prompt is selected', async () => {
    h.render(Component)

    const sampleButton = screen
      .getAllByRole('button')
      .find(btn => !['Send', 'Close'].includes(btn.textContent?.trim() ?? ''))!
    const promptText = sampleButton.textContent!.trim()
    await h.user.click(sampleButton)

    expect(screen.getByRole<HTMLTextAreaElement>('textbox').value).toBe(promptText)
  })

  it('shows chat input at bottom after first message', async () => {
    const response: AiResponse = {
      message: 'Done.',
      action: null,
      conversation_id: 'conv-1',
      data: {},
    }

    h.mock(aiService, 'prompt').mockResolvedValue(response)
    h.mock(aiService, 'handleResponse').mockReturnValue({
      message: 'Done.',
      action: null,
      resource: undefined,
    })

    h.render(Component)

    await h.type(screen.getByRole('textbox'), 'Hello')
    await h.user.click(screen.getByRole('button', { name: 'Send' }))

    await waitFor(() => {
      screen.getByPlaceholderText('Send a message…')
    })
  })
})
