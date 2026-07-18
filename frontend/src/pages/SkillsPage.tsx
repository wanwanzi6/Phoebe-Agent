import { useState, useEffect } from 'react'
import SkillCard from '../components/SkillCard'
import { listSkills, toggleSkill } from '../api/skills'
import type { SkillInfo } from '../types'

export default function SkillsPage() {
  const [skills, setSkills] = useState<SkillInfo[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    listSkills()
      .then(setSkills)
      .catch(console.error)
      .finally(() => setLoading(false))
  }, [])

  const handleToggle = async (id: string, enable: boolean) => {
    try {
      await toggleSkill(id, enable)
      setSkills((prev) =>
        prev.map((s) => (s.id === id ? { ...s, enabled: enable } : s))
      )
    } catch (err) {
      console.error(err)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-full">
        <p className="text-gray-500">加载中...</p>
      </div>
    )
  }

  return (
    <div className="p-6 max-w-3xl">
      <h2 className="text-lg font-semibold text-gray-800 mb-1">技能管理</h2>
      <p className="text-sm text-gray-500 mb-6">
        开关 Phoebe 的各项能力，关闭后助手将不再使用对应工具
      </p>
      <div className="space-y-3">
        {skills.map((skill) => (
          <SkillCard key={skill.id} skill={skill} onToggle={handleToggle} />
        ))}
      </div>
    </div>
  )
}
