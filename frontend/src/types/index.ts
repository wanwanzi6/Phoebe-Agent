export interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  content: string
  timestamp: number
}

export interface SkillInfo {
  id: string
  name: string
  description: string
  enabled: boolean
  tool_count: number
}

export interface ChatReq {
  id: string
  question: string
}

export interface ChatRes {
  answer: string
}

export interface SSEEvent {
  event: string
  data: string
}

export interface UploadRes {
  fileName: string
  filePath: string
  fileSize: number
}
