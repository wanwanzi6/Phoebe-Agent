import type { UploadRes } from '../types'

export async function uploadFile(file: File): Promise<UploadRes> {
  const form = new FormData()
  form.append('file', file)
  const res = await fetch('/api/upload', {
    method: 'POST',
    body: form,
  })
  if (!res.ok) throw new Error(`upload failed: ${res.statusText}`)
  return res.json()
}
