#!/bin/bash
set -e
cd /root/hermes/spotify-playlist
git pull origin main
docker compose build --no-cache
docker compose up -d --force-recreate
