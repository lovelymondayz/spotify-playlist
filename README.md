# Spotify Playlist Generator

A viral, Gen-Z web app that transforms anything you type into a Spotify playlist. 
Turn any text, emotion, or vibe into the perfect playlist.

## Features

- 🎵 **Type anything** → Get a Spotify playlist
- 🎨 **Vibe-based matching** using AI keywords
- 🔐 **Spotify OAuth** - create playlists directly in your account
- 📱 **Mobile-first** responsive design
- 🚀 **Shareable** playlists with OG image preview

## Tech Stack

- **Backend:** Go 1.22 + Gin + Spotify Web API
- **Frontend:** React 18 + TypeScript + Tailwind + Framer Motion
- **Database:** PostgreSQL (playlist history)
- **Auth:** Spotify OAuth 2.0

## Quick Start

```bash
# Clone
git clone https://github.com/lovelymondayz/spotify-playlist.git
cd spotify-playlist

# Backend
cd backend
cp .env.example .env
# Add your Spotify API credentials
go run cmd/server/main.go

# Frontend
cd frontend
npm install
npm run dev
```

## Environment Variables

```env
SPOTIFY_CLIENT_ID=your_spotify_client_id
SPOTIFY_CLIENT_SECRET=your_spotify_client_secret
SPOTIFY_REDIRECT_URI=http://localhost:8080/callback
DATABASE_URL=postgres://user:pass@localhost:5432/spotify_playlist?sslmode=disable
PORT=8080
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | Service info |
| GET | `/health` | Health check |
| GET | `/auth/login` | Start Spotify OAuth flow |
| GET | `/auth/callback` | OAuth callback |
| POST | `/generate` | Generate playlist from prompt |
| GET | `/playlists` | List user's playlists |
| GET | `/playlists/:id` | Get playlist details |

## License

MIT
