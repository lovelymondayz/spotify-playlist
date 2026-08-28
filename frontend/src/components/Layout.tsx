import { Link, useLocation } from 'react-router-dom'
import { Music, ListMusic, Home } from 'lucide-react'

const nav = [
  { to: '/', label: 'Home', icon: Home },
  { to: '/playlists', label: 'Playlists', icon: ListMusic },
]

export default function Layout({ children }: { children: React.ReactNode }) {
  const loc = useLocation()
  return (
    <div className="min-h-screen bg-black">
      <nav className="border-b border-white/10 backdrop-blur-xl bg-black/50 sticky top-0 z-50">
        <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between h-16 items-center">
            <div className="flex items-center space-x-2">
              <Music className="w-6 h-6 text-green-400" />
              <span className="text-lg font-bold gradient-text">VibeCheck</span>
            </div>
            <div className="flex space-x-1">
              {nav.map(item => {
                const Icon = item.icon
                return (
                  <Link
                    key={item.to}
                    to={item.to}
                    className={`flex items-center space-x-2 px-4 py-2 rounded-full text-sm font-medium transition-all ${
                      loc.pathname === item.to
                        ? 'bg-green-500 text-black'
                        : 'text-white/70 hover:text-white hover:bg-white/10'
                    }`}
                  >
                    <Icon className="w-4 h-4" />
                    <span>{item.label}</span>
                  </Link>
                )
              })}
            </div>
          </div>
        </div>
      </nav>
      <main className="max-w-6xl mx-auto py-8 px-4 sm:px-6 lg:px-8">{children}</main>
    </div>
  )
}
