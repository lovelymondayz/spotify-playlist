import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  headers: { 'Content-Type': 'application/json' },
})

export async function generatePlaylist(prompt: string) {
  const res = await api.post('/generate', { prompt })
  return res.data
}

export async function getPlaylists() {
  const res = await api.get('/playlists')
  return res.data
}

export async function getPlaylist(id: string) {
  const res = await api.get(`/playlists/${id}`)
  return res.data
}

export async function analyzeVibe(prompt: string) {
  const res = await api.get(`/analyze?prompt=${encodeURIComponent(prompt)}`)
  return res.data
}
