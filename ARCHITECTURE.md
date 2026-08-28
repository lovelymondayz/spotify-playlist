# Spotify Playlist Generator — Architecture

## System Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                        Cloudflare Edge                          │
│                    client.arjism.com/spotify                    │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Nginx (Frontend)                           │
│                    React + Tailwind + Framer Motion             │
│                         Port 3030                               │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Go + Gin (Backend)                         │
│                    Port 8080                                    │
│  ┌───────────────┐  ┌───────────────┐  ┌───────────────┐       │
│  │  Vibe Analyzer │  │ Track Generator│  │  Playlist API │       │
│  └───────────────┘  └───────────────┘  └───────────────┘       │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                    PostgreSQL Database                           │
│                    Port 5444                                    │
│  ┌─────────────────┐  ┌─────────────────┐                      │
│  │    playlists     │  │     tracks      │                      │
│  └─────────────────┘  └─────────────────┘                      │
└─────────────────────────────────────────────────────────────────┘
```

## Tech Stack

| Layer | Technology |
|-------|------------|
| Frontend | React 18, TypeScript, Tailwind CSS, Framer Motion |
| Backend | Go 1.22, Gin framework |
| Database | PostgreSQL 16 |
| Deployment | Docker Compose, Webhook auto-deploy |
| Ports | Frontend: 3030, Backend: 8080, DB: 5444 |

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | Service info |
| GET | `/health` | Health check |
| POST | `/generate` | Generate playlist from prompt |
| GET | `/playlists` | List all playlists |
| GET | `/playlists/:id` | Get playlist details |
| GET | `/analyze?prompt=` | Analyze vibe of a prompt |

## Vibe Analysis Engine

The vibe analyzer uses keyword matching to detect:
- **Emotions**: happy, sad, angry, romantic, nostalgic
- **Activities**: workout, study, road trip, chill
- **Genres**: pop, rock, hip-hop, electronic, r&b, etc.

Each vibe maps to energy/valence values that can be used with Spotify's audio features API for real track matching.

## Database Schema

```sql
CREATE TABLE playlists (
    id TEXT PRIMARY KEY,
    prompt TEXT NOT NULL,
    spotify_id TEXT,
    track_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tracks (
    id TEXT PRIMARY KEY,
    playlist_id TEXT NOT NULL,
    spotify_id TEXT,
    name TEXT,
    artist TEXT,
    album TEXT,
    FOREIGN KEY (playlist_id) REFERENCES playlists(id)
);
```

## Deployment

1. Push to GitHub → webhook triggers auto-deploy
2. `docker compose build --no-cache` rebuilds images
3. `docker compose up -d --force-recreate` recreates containers
4. Health checks verify backend is ready
