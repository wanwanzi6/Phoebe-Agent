import type { SkillInfo } from '../types'

interface SkillListRes {
  skills: SkillInfo[]
}

export async function listSkills(): Promise<SkillInfo[]> {
  const res = await fetch('/api/skills')
  if (!res.ok) throw new Error(`list skills failed: ${res.statusText}`)
  const data: SkillListRes = await res.json()
  return data.skills
}

export async function toggleSkill(id: string, enable: boolean): Promise<void> {
  const endpoint = enable ? '/api/skills/enable' : '/api/skills/disable'
  const res = await fetch(endpoint, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ id }),
  })
  if (!res.ok) throw new Error(`toggle skill failed: ${res.statusText}`)
}
