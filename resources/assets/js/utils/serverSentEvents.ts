export interface ServerSentEvent {
  id: string | null
  name: string
  data: string
}

const parseEvent = (block: string): ServerSentEvent => {
  const event: ServerSentEvent = { id: null, name: 'message', data: '' }
  const dataLines: string[] = []

  for (const line of block.split('\n')) {
    const separatorIndex = line.indexOf(':')

    if (separatorIndex <= 0) {
      continue
    }

    const field = line.slice(0, separatorIndex)
    const value = line.slice(separatorIndex + 1).replace(/^ /, '')

    if (field === 'id') {
      event.id = value
    } else if (field === 'event') {
      event.name = value
    } else if (field === 'data') {
      dataLines.push(value)
    }
  }

  event.data = dataLines.join('\n')

  return event
}

/**
 * Reads a text/event-stream body until it ends, handing each complete event to `onEvent`.
 * Keep-alive comments carry no data and are skipped.
 */
export const readServerSentEvents = async (
  body: ReadableStream<Uint8Array>,
  onEvent: (event: ServerSentEvent) => void,
) => {
  const reader = body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''

  try {
    while (true) {
      const { value, done } = await reader.read()

      if (done) {
        return
      }

      buffer += decoder.decode(value, { stream: true })
      const blocks = buffer.split('\n\n')
      buffer = blocks.pop() ?? ''

      blocks
        .map(parseEvent)
        .filter(event => event.data !== '')
        .forEach(onEvent)
    }
  } finally {
    reader.cancel().catch(() => {})
  }
}
