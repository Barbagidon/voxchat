import { useEffect, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import './App.css'

type ServerMessage =
  | { type: 'chat'; payload: { text: string } }
  | { type: 'error'; payload: { message: string } }

type ChatMessage = {
  id: number
  text: string
  time: string
}

type ConnectionStatus = 'connecting' | 'open' | 'closed'

function App() {
  const [status, setStatus] = useState<ConnectionStatus>('connecting')
  const [closeInfo, setCloseInfo] = useState('')
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [error, setError] = useState<string | null>(null)
  const [text, setText] = useState('')

  const wsRef = useRef<WebSocket | null>(null)
  const nextIdRef = useRef(1)

  useEffect(() => {
    const protocol = location.protocol === 'https:' ? 'wss' : 'ws'
    const ws = new WebSocket(`${protocol}://${location.host}/ws`)
    wsRef.current = ws

    let active = true

    ws.onopen = () => {
      if (!active) return
      setStatus('open')
      setCloseInfo('')
      setError(null)
    }

    ws.onmessage = (event: MessageEvent<string>) => {
      if (!active) return
      try {
        const msg = JSON.parse(event.data) as ServerMessage
        if (msg.type === 'chat') {
          setError(null)
          setMessages((prev) => [
            ...prev,
            {
              id: nextIdRef.current++,
              text: msg.payload.text,
              time: new Date().toLocaleTimeString(),
            },
          ])
        } else if (msg.type === 'error') {
          setError(msg.payload.message)
        }
      } catch {
        setError('Invalid message from server')
      }
    }

    ws.onclose = (event) => {
      if (!active) return
      setStatus('closed')
      setCloseInfo(
        event.reason ? `${event.code} (${event.reason})` : `${event.code}`,
      )
    }

    return () => {
      active = false
      ws.close()
    }
  }, [])

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault()
    const ws = wsRef.current
    if (!ws || ws.readyState !== WebSocket.OPEN) return

    ws.send(JSON.stringify({ type: 'chat', payload: { text } }))
    setText('')
  }

  return (
    <main className="chat-app">
      <header className="chat-header">
        <h1>VoxChat</h1>
        <span className={`status status-${status}`}>
          {status === 'open' && 'Connected'}
          {status === 'connecting' && 'Connecting...'}
          {status === 'closed' && `Disconnected: ${closeInfo}`}
        </span>
      </header>

      <section className="chat-messages">
        {messages.length === 0 ? (
          <p className="empty">Пока нет сообщений</p>
        ) : (
          messages.map((m) => (
            <div key={m.id} className="message">
              <span className="message-time">{m.time}</span>
              <span className="message-text">{m.text}</span>
            </div>
          ))
        )}
      </section>

      {error && <div className="chat-error">Ошибка сервера: {error}</div>}

      <form className="chat-form" onSubmit={handleSubmit}>
        <input
          type="text"
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder="Написать сообщение..."
          disabled={status !== 'open'}
        />
        <button type="submit" disabled={status !== 'open'}>
          Отправить
        </button>
      </form>
    </main>
  )
}

export default App
