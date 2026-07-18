import { useState, useRef } from 'react'
import { uploadFile } from '../api/upload'
import type { UploadRes } from '../types'

export default function KnowledgePage() {
  const [uploading, setUploading] = useState(false)
  const [result, setResult] = useState<UploadRes | null>(null)
  const [error, setError] = useState('')
  const inputRef = useRef<HTMLInputElement>(null)

  const handleFile = async (file: File | undefined) => {
    if (!file) return
    setUploading(true)
    setError('')
    setResult(null)
    try {
      const res = await uploadFile(file)
      setResult(res)
    } catch (err) {
      setError(err instanceof Error ? err.message : '上传失败')
    } finally {
      setUploading(false)
    }
  }

  return (
    <div className="p-6 max-w-3xl">
      <h2 className="text-lg font-semibold text-gray-800 mb-1">知识库</h2>
      <p className="text-sm text-gray-500 mb-6">
        上传文档到知识库，Phoebe 将在对话中检索相关内容
      </p>

      <div
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => { e.preventDefault(); handleFile(e.dataTransfer.files[0]) }}
        className="border-2 border-dashed border-gray-300 rounded-xl p-10 text-center hover:border-indigo-400 transition-colors cursor-pointer"
        onClick={() => inputRef.current?.click()}
      >
        <input
          ref={inputRef}
          type="file"
          accept=".md,.txt,.pdf,.csv,.doc,.docx"
          className="hidden"
          onChange={(e) => handleFile(e.target.files?.[0])}
        />
        <div className="text-4xl mb-3">{uploading ? '⏳' : '📄'}</div>
        <p className="text-sm text-gray-600">
          {uploading ? '上传中...' : '点击或拖拽文件到此处上传'}
        </p>
        <p className="text-xs text-gray-400 mt-2">支持 MD, TXT, PDF, CSV, DOC, DOCX</p>
      </div>

      {error && (
        <div className="mt-4 p-3 bg-red-50 text-red-600 text-sm rounded-lg">
          {error}
        </div>
      )}

      {result && (
        <div className="mt-4 p-4 bg-green-50 rounded-lg">
          <p className="text-sm text-green-700 font-medium">上传成功</p>
          <p className="text-xs text-green-600 mt-1">文件名: {result.fileName}</p>
          <p className="text-xs text-green-600">
            大小: {(result.fileSize / 1024).toFixed(1)} KB
          </p>
        </div>
      )}
    </div>
  )
}
