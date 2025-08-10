# Hello Golang + Next.js App Router (React) — Example Project

This repository contains a minimal two-part "Hello World" app:

- `backend/` — Golang server using Gin that exposes `GET /api/hello`.
- `frontend/` — Next.js (React) app (App Router) that fetches the message from the backend and displays it.

## Requirements

- Node.js (16+) and npm
- Go (1.20+)
- Git (optional)

## Quick start (run locally)

1. Start both backend and frontend together:
```bash
./run.sh
```
Frontend runs on `http://localhost:3000`, backend runs on `http://localhost:8080`.

Or run separately:

**Backend**
```bash
cd backend
go mod download
go run .
```

**Frontend**
```bash
cd frontend
npm install
npm run dev
```

2. Open your browser to `http://localhost:3000` — the page will fetch `http://localhost:8080/api/hello`.

## Notes

- CORS is enabled in the backend specifically for `http://localhost:3000`.
- Update CORS config in `backend/main.go` if your frontend runs on a different origin.
