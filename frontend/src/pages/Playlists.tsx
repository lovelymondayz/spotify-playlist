import { useState, useEffect } from 'react'
import { motion } from 'framer-motion'
import { ListMusic, Loader2 } from 'lucide-react'
import { Link } from 'react-router-dom'
import { getPlaylists } from '../services/api'

export default function Playlists() {
  const [playlists, setPlaylists] = useState<any[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    getPlaylists()
      .then(data => setPlaylists(data.playlists || []))
      .catch(console.error)
      .finally(() => setLoading(false))
  }, [])

  if (loading) {
    return (
      <div className="flex items-center justify-center py-20">
        <Loader2 className="w-8 h-8 text-green-400 animate-spin" />
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center space-x-3">
        <ListMusic className="w-6 h-6 text-green-400" />
        <h1 className="text-3xl font-semibold text-white">Your Playlists</h1>
      </div>

      {playlists.length === 0 ? (
        <div className="card-glow p-12 text-center">
          <p className="text-white/60 text-lg">No playlists yet.</p>
          <Link to="/" className="inline-block mt-4 btn-primary">
            Generate your first playlist
          </Link>
        </div>
      ) : (
        <div className="grid gap-4">
          {playlists.map((pl, i) => (
            <motion.div
              key={pl.id}
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: i * 0.05 }}
            >
              <Link
                to={`/playlists/${pl.id}`}
                className="card-glow p-5 block hover:border-green-400/30 transition-all"
              >
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-white font-medium">{pl.prompt}</p>
                    <p className="text-white/50 text-sm mt-1">
                      {pl.track_count} tracks • {new Date(pl.created_at).toLocaleDateString()}
                    </p>
                  </div>
                  <span className="text-xs text-white/30 font-mono">{pl.id.slice(0, 8)}</span>
                </div>
              </Link>
            </motion.div>
          ))}
        </div>
      )}
    </div>
  )
}
