# Spotify-Playlist API

Endpoint inventory generated from the route registrations in the Go backend
(`meta/scripts/gen_api_md.py`). Request/response schemas are documented per endpoint as they are reviewed;
see the handler named in each row for the authoritative contract.

## Authentication
Authenticated endpoints require `Authorization: Bearer <token>`.

## Endpoints

| Method | Path | Auth | Rate limit | Handler |
|---|---|---|---|---|
| GET | `/` | no | 100/min anon, 1000/min authed | `root` |
| GET | `/analyze` | no | 100/min anon, 1000/min authed | `analyzeHandler` |
| POST | `/generate` | no | 100/min anon, 1000/min authed | `generatePlaylist` |
| GET | `/health` | no | 100/min anon, 1000/min authed | `health` |
| GET | `/playlists` | no | 100/min anon, 1000/min authed | `listPlaylists` |
| GET | `/playlists/:id` | no | 100/min anon, 1000/min authed | `getPlaylist` |

## Errors
Errors are JSON. The target shape (constitution 2.2) is:
```json
{ "error": { "code": "VALIDATION_ERROR", "message": "...", "details": [{ "field": "email", "reason": "..." }] } }
```
