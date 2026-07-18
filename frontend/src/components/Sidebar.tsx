import { NavLink } from 'react-router-dom'

const links = [
  { to: '/chat', label: '对话', icon: '💬' },
  { to: '/skills', label: '技能', icon: '🧩' },
  { to: '/knowledge', label: '知识库', icon: '📚' },
]

export default function Sidebar() {
  return (
    <aside className="w-56 bg-gray-50 border-r border-gray-200 flex flex-col">
      <div className="p-4 border-b border-gray-200">
        <h1 className="text-lg font-bold text-indigo-600">Phoebe</h1>
        <p className="text-xs text-gray-500 mt-1">Personal Agent</p>
      </div>
      <nav className="flex-1 p-3 space-y-1">
        {links.map((link) => (
          <NavLink
            key={link.to}
            to={link.to}
            className={({ isActive }) =>
              `flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm transition-colors ${
                isActive
                  ? 'bg-indigo-100 text-indigo-700 font-medium'
                  : 'text-gray-600 hover:bg-gray-100'
              }`
            }
          >
            <span>{link.icon}</span>
            <span>{link.label}</span>
          </NavLink>
        ))}
      </nav>
      <div className="p-4 border-t border-gray-200">
        <p className="text-xs text-gray-400">Phoebe Agent v0.1</p>
      </div>
    </aside>
  )
}
