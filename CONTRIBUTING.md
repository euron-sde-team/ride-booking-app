# Contributing

Thanks for wanting to contribute! A few ground rules keep the project healthy.

## Setup

```bash
./setup.sh      # project-local Go toolchain + .env
make up         # PostgreSQL 16 via Docker
make run-backend
cd frontend && npm install && npm run dev
```

## Before opening a PR

1. **Backend tests must pass:** `make test-backend`
2. **The e2e flow must pass** (with the backend and DB running):
   `bash backend/scripts/e2e.sh` — all 17 checks green.
3. **Frontend builds:** `cd frontend && npm run build`
4. Keep diffs focused: one feature or fix per PR, no drive-by refactors.

## Conventions

- Backend: Go stdlib `net/http` routing (`"GET /api/..."` patterns), pgx for
  SQL with parameterised queries only, JSON helpers from `internal/httpx`.
- Database changes go through a new `backend/migrations/NNN_*.sql` file —
  migrations run automatically at server startup. Never edit old ones.
- Frontend: Tailwind utility classes plus the component classes defined in
  `src/index.css` (`btn-primary`, `card`, `input`, `label`). API calls go
  through `src/lib/api.js` only.
- Secrets stay out of git. `.env` is yours; document new settings in
  `.env.example`.
- Commits: small and granular, `feat:` / `fix:` / `docs:` / `test:` prefixes.

## Reporting issues

Include what you ran, what you expected, and what happened (server logs in
`/tmp/server.log`, browser console output for UI issues).