import { useState, useRef, useEffect, useCallback } from 'react'
import ChatMessage from '../components/ChatMessage'
import ChatInput from '../components/ChatInput'
import { streamChat } from '../api/chat'
import type { ChatMessage as ChatMessageType } from '../types'

let sessionId = crypto.randomUUID()

export default function ChatPage() {
  const [messages, setMessages] = useState<ChatMessageType[]>([])
  const [streaming, setStreaming] = useState(false)
  const bottomRef = useRef<HTMLDivElement>(null)

  const scrollToBottom = useCallback(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [])

  useEffect(scrollToBottom, [messages, scrollToBottom])

  const handleSend = async (text: string) => {
    const userMsg: ChatMessageType = {
      id: crypto.randomUUID(),
      role: 'user',
      content: text,
      timestamp: Date.now(),
    }
    setMessages((prev) => [...prev, userMsg])
    setStreaming(true)

    const assistantId = crypto.randomUUID()
    const assistantMsg: ChatMessageType = {
      id: assistantId,
      role: 'assistant',
      content: '',
      timestamp: Date.now(),
    }
    setMessages((prev) => [...prev, assistantMsg])

    try {
      for await (const event of streamChat({ id: sessionId, question: text })) {
        if (event.event === 'message') {
          setMessages((prev) =>
            prev.map((m) =>
              m.id === assistantId ? { ...m, content: m.content + event.data } : m
            )
          )
        }
        if (event.event === 'done') break
        if (event.event === 'error') {
          setMessages((prev) =>
            prev.map((m) =>
              m.id === assistantId ? { ...m, content: `错误: ${event.data}` } : m
            )
          )
          break
        }
      }
    } catch (err) {
      setMessages((prev) =>
        prev.map((m) =>
          m.id === assistantId
            ? { ...m, content: `请求失败: ${err instanceof Error ? err.message : '未知错误'}` }
            : m
        )
      )
    } finally {
      setStreaming(false)
    }
  }

  return (
    <div className="flex flex-col h-full">
      <div className="flex-1 overflow-y-auto px-4 py-6">
        <div className="max-w-4xl mx-auto">
          {messages.length === 0 && (
            <div className="flex items-center justify-center h-full min-h-[400px]">
              <div className="text-center">
                <div className="text-5xl mb-4">👋</div>
                <h2 className="text-xl font-semibold text-gray-700">你好！我是 Phoebe</h2>
                <p className="text-sm text-gray-500 mt-2">你的个人 AI 助手，有什么可以帮你的？</p>
              </div>
            </div>
          )}
          {messages.map((msg) => (
            <ChatMessage key={msg.id} message={msg} />
          ))}
          <div ref={bottomRef} />
        </div>
      </div>
      <ChatInput onSend={handleSend} disabled={streaming} />
    </div>
  )
}
