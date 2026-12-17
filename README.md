<p align="center">
  <b>GoRoute</b> — a fullstack ride-hailing clone: Go backend, PostgreSQL, React + Tailwind frontend.<br>
  Runs entirely on your machine. No external API keys.
</p>

<p align="center">
  <img alt="Open source" src="https://img.shields.io/badge/open_source-%E2%9D%A4-276EF1?style=flat">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-7c3aed?style=flat"></a>
  <img alt="Go" src="https://img.shields.io/badge/Go-1.22-00ADD8?style=flat&logo=go&logoColor=white">
  <img alt="React" src="https://img.shields.io/badge/React-19-61DAFB?style=flat&logo=react&logoColor=white">
  <img alt="PostgreSQL" src="https://img.shields.io/badge/PostgreSQL-16-336791?style=flat&logo=postgresql&logoColor=white">
  <img alt="Tests" src="https://img.shields.io/badge/tests-17_e2e_passing-34d399?style=flat">
  <br>
  <a href="https://github.com/euron-sde-team/ride-booking-app/stargazers"><img alt="Star this repo" src="https://img.shields.io/github/stars/euron-sde-team/ride-booking-app?style=social&label=Star%20this%20repo"></a>
  <a href="https://github.com/euron-sde-team/ride-booking-app/issues"><img alt="Open issues" src="https://img.shields.io/github/issues/euron-sde-team/ride-booking-app?style=flat&color=8b5cf6"></a>
  <a href="https://github.com/euron-sde-team/ride-booking-app/pulls"><img alt="PRs welcome" src="https://img.shields.io/badge/PRs-welcome-34d399?style=flat"></a>
  <a href="https://euron.one/code-agent"><img alt="Built with Euron Code" src="https://img.shields.io/badge/built_with-Euron_Code-6d28d9?style=flat"></a>
</p>

<p align="center">
  <b><a href="#-quickstart">Quickstart</a></b> ·
  <b><a href="#-features">Features</a></b> ·
  <b><a href="#-architecture">Architecture</a></b> ·
  <b><a href="#-api">API</a></b> ·
  <b><a href="#-tests">Tests</a></b> ·
  <b><a href="#-contributing">Contributing</a></b>
</p>

**GoRoute** is a production-shaped clone of Uber's core flow: a rider books a
trip, the engine matches the nearest online driver, the driver drives the
lifecycle (arrived → on trip → completed), and the rider rates the trip.
Everything runs locally — Go 1.22 + PostgreSQL 16 (Docker) + React 19/Tailwind.
No maps API key, no payment provider, no third-party services.

## ⚡ Quickstart

Prerequisites: Docker (for PostgreSQL) and Node.js 18+. Go is downloaded
project-locally by `setup.sh` — nothing is installed system-wide.

```bash
git clone https://github.com/euron-sde-team/ride-booking-app.git
cd goroute

./setup.sh            # downloads Go into .toolchain/, copies .env.example -> .env
make up               # starts PostgreSQL 16 in Docker (first run applies migrations + seed)
make seed             # (optional) re-seeds demo users
make run-backend      # Go API on :8080
cd frontend && npm install && npm run dev   # UI on :5173
```

Open http://localhost:5173 and sign in with the demo accounts
(password for both is `password123`):

| Role | Email | What you can do |
|------|-------|-----------------|
| Rider | `rider@goroute.local` | Book a trip, track the driver live, rate, see history |
| Driver | `driver@goroute.local` | Go online, accept requests, drive the trip flow, see earnings |

Run both apps side by side: book as the rider, accept as the driver.

## 🔍 Features

**Rider app** (`/`)
- Book with a fare estimate before confirming (distance, duration, price)
- Auto-assignment to the nearest online driver within 10 km
- Live tracking: simulated map with the driver moving toward pickup
- Trip history with statuses, cancel while a trip is open, rate 1–5 stars

**Driver app** (`/driver`)
- Online/offline toggle with simulated GPS that keeps the backend updated
- Incoming request feed sorted by distance with your earnings per offer
- One-tap trip flow: accept → arrived → start trip → complete
- Earnings summary (completed rides + total)

**Backend**
- JWT auth (HS256) for riders and drivers, bcrypt password hashing
- Ride lifecycle state machine with role-checked transitions
- Fare engine: base + per-km + per-minute pricing, road factor, minimum fare
- Automatic migrations at startup, event log per ride, driver ratings average

## 🏗️ Architecture

```
.
├── backend/                  # Go 1.22 API (no frameworks, stdlib http + pgx)
│   ├── cmd/server/           # main: config, DB, migrations, graceful shutdown
│   ├── internal/
│   │   ├── auth/             # JWT service, signup/login, middleware, tests
│   │   ├── config/           # env-driven configuration
│   │   ├── db/               # pgxpool + embedded migration runner
│   │   ├── httpapi/          # router, CORS/logging/recover middleware
│   │   ├── httpx/            # JSON response helpers
│   │   └── rides/            # fare engine, lifecycle, matching, handlers + tests
│   ├── migrations/           # 001 schema, 002 seed
│   └── scripts/e2e.sh        # 17-check full-flow verification
├── frontend/                 # React 19 + Vite + Tailwind
│   └── src/
│       ├── context/          # AuthContext (token + user)
│       ├── components/       # Layout, ProtectedRoute, CityMap (SVG, no API)
│       ├── pages/            # Login, Signup, Rider*, DriverDashboard, Profile
│       └── lib/              # api.js (fetch + JWT), format.js
├── docker-compose.yml        # PostgreSQL 16 with healthcheck + volume
├── Makefile                  # up / down / run-backend / test-backend / seed
├── setup.sh                  # project-local Go toolchain
└── .env.example              # PORT, DATABASE_URL, JWT_SECRET, JWT_TTL_HOURS
```

The map is deliberately dependency-free: an SVG city grid projects real
lat/lon values into a viewBox, so pickup, dropoff and the driver dot are
positioned by actual coordinates without any tile provider or API key.

## 🔌 API

All routes are under `http://localhost:8080`. Auth routes take no token;
everything else needs `Authorization: Bearer <token>`.

| Method | Route | Who | Purpose |
|--------|-------|-----|---------|
| POST | `/api/auth/signup` | public | Register rider or driver (driver adds a vehicle) |
| POST | `/api/auth/login` | public | Login, returns `{token, user}` |
| GET | `/api/auth/me` | any | Current user |
| POST | `/api/rides/estimate` | rider | Fare quote without creating a ride |
| POST | `/api/rides` | rider | Request a ride (auto-assigns nearest driver) |
| GET | `/api/rides`, `/api/rides/{id}` | any | List / detail (role-scoped) |
| GET | `/api/rides/{id}/events` | any | Lifecycle event log |
| PATCH | `/api/rides/{id}/status` | any | Transition (state machine + role checked) |
| POST | `/api/rides/{id}/rate` | any | Rate the other party 1–5 |
| GET | `/api/driver/incoming` | driver | Open requests near me + earnings |
| GET | `/api/driver/active` | driver | Current open ride |
| GET | `/api/driver/rides` | driver | Assigned ride history |
| GET | `/api/driver/earnings` | driver | Completed rides + total |
| POST | `/api/driver/location` | driver | Push GPS position |
| POST | `/api/driver/online` | driver | Toggle availability |

Ride states: `requested → accepted → arrived → ongoing → completed`
(or `cancelled` from any open state). Illegal transitions return `422`.

## 🧪 Tests

```bash
make test-backend                 # unit tests: auth + fare engine + lifecycle
bash backend/scripts/e2e.sh       # 17-check full flow against a running server
```

Unit tests cover JWT issuance/verification, role middleware, signup/login
validation, haversine + fare maths, minimum fare and the transition state
machine. The e2e script drives the whole product flow over HTTP: login →
estimate → driver online → request → auto-assign → lifecycle → rating →
earnings, including conflict (409), illegal transition (422) and role
(403) guards.

## 🤝 Contributing

Issues and pull requests are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md).
Please keep `make test-backend` and `backend/scripts/e2e.sh` green.

<h3 align="center">Built with Euron Code</h3>

<p align="center">This repository was built with <b><a href="https://euron.one/code-agent">Euron Code</a></b>, the terminal coding agent for Euron students — from the people who build these platforms. If you like how this repository is built, come and see what we build with it.</p>

<p align="center">
  <a href="https://euron.one"><img src="https://img.shields.io/badge/Euron-learn_with_industry_experts-6d28d9?style=flat" alt="Euron"></a>
  <a href="https://www.instagram.com/euron_official"><img src="https://img.shields.io/badge/Instagram-E4405F?style=flat-square&logo=instagram&logoColor=white" alt="Instagram"></a>
  <a href="https://www.linkedin.com/company/euronone/posts/"><img src="https://img.shields.io/badge/LinkedIn-0A66C2?style=flat-square&logo=linkedin&logoColor=white" alt="LinkedIn"></a>
  <a href="https://x.com/euron712"><img src="https://img.shields.io/badge/X-000000?style=flat-square&logo=x&logoColor=white" alt="X"></a>
  <a href="https://www.youtube.com/@Euron-official"><img src="https://img.shields.io/badge/YouTube-FF0000?style=flat-square&logo=youtube&logoColor=white" alt="YouTube"></a>
</p>

## 📄 License

[MIT](LICENSE) © ENGAGESPHERE TECHNOLOGY PRIVATE LIMITED