import type { SkillInfo } from '../types'

interface Props {
  skill: SkillInfo
  onToggle: (id: string, enable: boolean) => void
}

export default function SkillCard({ skill, onToggle }: Props) {
  return (
    <div className="bg-white rounded-xl border border-gray-200 p-4 flex items-center justify-between hover:shadow-sm transition-shadow">
      <div className="flex-1">
        <h3 className="text-sm font-semibold text-gray-800">{skill.name}</h3>
        <p className="text-xs text-gray-500 mt-1">{skill.description}</p>
        <p className="text-xs text-gray-400 mt-1">{skill.tool_count} 个工具</p>
      </div>
      <label className="relative inline-flex items-center cursor-pointer">
        <input
          type="checkbox"
          checked={skill.enabled}
          onChange={() => onToggle(skill.id, !skill.enabled)}
          className="sr-only peer"
        />
        <div className="w-11 h-6 bg-gray-200 rounded-full peer peer-checked:bg-indigo-600 peer-focus:ring-2 peer-focus:ring-indigo-300 transition-colors after:content-[''] after:absolute after:top-0.5 after:start-[2px] after:bg-white after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:after:translate-x-full" />
      </label>
    </div>
  )
}
