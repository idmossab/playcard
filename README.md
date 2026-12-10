# Panda Land

NFC card system for the play hall: Go backend (`backend/`) and React frontend (`frontend/`).
API: see [docs/API.md](docs/API.md).

## Run in development (two terminals)

```bash
# terminal 1: the Go server on :8000
cd backend
PANDA_ADMIN_PASSWORD='choose-a-password' go run .

# terminal 2: the React dev server on :5173 (reloads when you save a file)
cd frontend
npm install        # first time only
npm run dev
```

Open http://localhost:5173/tv (or /cashier, /zone, /admin).
Calls to `/api/...` are sent on to the Go server by Vite.

## Build for the hall

```bash
cd frontend && npm run build     # writes the app to backend/web/dist
cd ../backend && go build -o panda-land .
```

`panda-land` is one file with the frontend inside. Run it in the folder of `panda.db`
and open http://<server>:8000/tv. Backups go to `backups/` (or `PANDA_BACKUP_DIR`).
