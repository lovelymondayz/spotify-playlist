import { useState, useEffect } from 'react'
import { useParams } from 'react-router-dom'
import { motion } from 'framer-motion'
import { ArrowLeft, Loader2, Music } from 'lucide-react'
import { Link } from 'react-router-dom'
import { getPlaylist } from '../services/api'

export default function PlaylistDetail() {
  const { id } = useParams()
  const [playlist, setPlaylist] = useState<any>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (id) {
      getPlaylist(id)
        .then(setPlaylist)
        .catch(console.error)
        .finally(() => setLoading(false))
    }
  }, [id])

  if (loading) {
    return (
      <div className="flex items-center justify-center py-20">
        <Loader2 className="w-8 h-8 text-green-400 animate-spin" />
      </div>
    )
  }

  if (!playlist) {
    return (
      <div className="card-glow p-12 text-center">
        <p className="text-white/60">Playlist not found.</p>
        <Link to="/playlists" className="inline-block mt-4 btn-primary">
          Back to Playlists
        </Link>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <Link to="/playlists" className="inline-flex items-center space-x-2 text-white/60 hover:text-white transition-colors">
        <ArrowLeft className="w-4 h-4" />
        <span>Back to Playlists</span>
      </Link>

      <div className="card-glow p-6 space-y-2">
        <h1 className="text-3xl font-semibold text-white">{playlist.prompt}</h1>
        <p className="text-white/50">{playlist.track_count} tracks • {new Date(playlist.created_at).toLocaleDateString()}</p>
      </div>

      <div className="space-y-2">
        {playlist.tracks?.map((track: any, i: number) => (
          <motion.div
            key={track.id}
            initial={{ opacity: 0, x: -10 }}
            animate={{ opacity: 1, x: 0 }}
            transition={{ delay: i * 0.03 }}
            className="flex items-center space-x-4 p-4 rounded-xl bg-white/5 hover:bg-white/10 transition-colors"
          >
            <span className="text-white/40 text-sm w-8">{i + 1}</span>
            <div className="w-10 h-10 rounded-lg bg-green-500/20 flex items-center justify-center">
              <Music className="w-5 h-5 text-green-400" />
            </div>
            <div className="flex-1">
              <p className="text-white font-medium">{track.name}</p>
              <p className="text-white/50 text-sm">{track.artist}</p>
            </div>
            <span className="text-white/30 text-sm">{track.album}</span>
          </motion.div>
        ))}
      </div>
    </div>
  )
}
