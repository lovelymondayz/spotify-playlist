.PHONY: dev build up down logs clean deploy

# Development
dev:
	cd backend && go run cmd/server/main.go &
	cd frontend && npm install && npm run dev

# Build
build:
	cd backend && CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server
	cd frontend && npm install && npm run build

# Docker
up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

# Clean
clean:
	docker compose down -v
	rm -rf backend/server frontend/dist

# Deploy (via webhook)
deploy:
	git push origin main

# Test
test:
	cd backend && go test ./...
	cd frontend && npm run build
