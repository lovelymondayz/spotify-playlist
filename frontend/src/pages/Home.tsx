import { useState } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import { Sparkles, Music2, Loader2 } from 'lucide-react'
import { generatePlaylist } from '../services/api'

const examples = [
  "songs for a rainy sunday morning",
  "hype music for the gym at 6am",
  "indie folk for a road trip through the mountains",
  "90s throwback for feeling nostalgic",
  "lo-fi beats for studying at 2am",
  "romantic dinner playlist for two",
]

export default function Home() {
  const [prompt, setPrompt] = useState('')
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<any>(null)
  const [error, setError] = useState('')

  const handleGenerate = async () => {
    if (!prompt.trim()) return
    setLoading(true)
    setError('')
    try {
      const data = await generatePlaylist(prompt)
      setResult(data)
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to generate playlist')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="space-y-12">
      {/* Hero */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        className="text-center space-y-6 py-12"
      >
        <h1 className="text-5xl sm:text-7xl font-extrabold">
          <span className="gradient-text">Type anything.</span>
          <br />
          <span className="text-white">Get a playlist.</span>
        </h1>
        <p className="text-xl text-white/60 max-w-2xl mx-auto">
          Turn any vibe, emotion, or moment into the perfect Spotify playlist. 
          No more searching — just describe how you feel.
        </p>
      </motion.div>

      {/* Input */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ delay: 0.1 }}
        className="max-w-2xl mx-auto"
      >
        <div className="card-glow p-6 space-y-4">
          <div className="flex items-center space-x-3">
            <Sparkles className="w-5 h-5 text-green-400" />
            <input
              type="text"
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && handleGenerate()}
              placeholder="e.g., songs for a rainy sunday morning..."
              className="input-field flex-1"
            />
            <button
              onClick={handleGenerate}
              disabled={loading || !prompt.trim()}
              className="btn-primary flex items-center space-x-2 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {loading ? (
                <Loader2 className="w-5 h-5 animate-spin" />
              ) : (
                <Music2 className="w-5 h-5" />
              )}
              <span>Generate</span>
            </button>
          </div>
        </div>
      </motion.div>

      {/* Examples */}
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        transition={{ delay: 0.2 }}
        className="flex flex-wrap justify-center gap-2"
      >
        {examples.map((ex, i) => (
          <button
            key={i}
            onClick={() => setPrompt(ex)}
            className="px-4 py-2 rounded-full bg-white/5 border border-white/10 text-sm text-white/70 hover:text-white hover:border-green-400/50 transition-all"
          >
            {ex}
          </button>
        ))}
      </motion.div>

      {/* Result */}
      <AnimatePresence>
        {result && (
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -20 }}
            className="card-glow p-6 space-y-4"
          >
            <div className="flex items-center justify-between">
              <div>
                <h2 className="text-2xl font-semibold text-white">Your Playlist</h2>
                <p className="text-white/60">
                  Vibe: <span className="text-green-400 capitalize">{result.vibe}</span> • {result.trackCount} tracks
                </p>
              </div>
              <span className="text-sm text-white/40">ID: {result.playlistID.slice(0, 8)}</span>
            </div>
            <div className="space-y-2">
              {result.tracks?.map((track: any, i: number) => (
                <div key={i} className="flex items-center space-x-3 p-3 rounded-xl bg-white/5 hover:bg-white/10 transition-colors">
                  <span className="text-white/40 text-sm w-6">{i + 1}</span>
                  <div className="flex-1">
                    <p className="text-white font-medium">{track.name}</p>
                    <p className="text-white/50 text-sm">{track.artist}</p>
                  </div>
                  <span className="text-white/30 text-sm">{track.album}</span>
                </div>
              ))}
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Error */}
      {error && (
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          className="card-glow p-4 text-red-400 text-center"
        >
          {error}
        </motion.div>
      )}
    </div>
  )
}
