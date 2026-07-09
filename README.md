# Ruki-Q dev dashboard

Light Next.js app (frontend + API on **one port, 8085**) to view agent
screenshots and application usage logs. Images are stored on **Cloudinary**;
metadata + app logs live in **MongoDB**.

The app lives at the repo root (deployable to Vercel as-is). The Go agent is a
separate project under `agent/windows`, built locally into a Windows binary.

## Setup

```bash
cp .env.local.example .env   # then fill in the values (.env already exists — just fill it)
npm install
npm run dev                  # http://localhost:8085
```

Or with Docker (also starts MongoDB): `docker compose up -d --build`.

Env vars (in `.env`): `MONGODB_URI`, `MONGODB_DB`,
`CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_API_KEY`, `CLOUDINARY_API_SECRET`,
`PUBLIC_BASE_URL`, `AGENT_DOWNLOAD_URL`, `AGENT_SERVER_URL`.

## Login (hardcoded, for testing)

Two accounts, defined in `lib/accounts.js`:

| Account | Password  |
|---------|-----------|
| Anup    | `anup123`  |
| Ayush   | `ayush123` |

Open http://localhost:8085 → you're redirected to `/login`. Pick a side, sign
in, and you see **only that account's** screenshots and app logs.

## Install command (Windows 11)

When logged in, the dashboard shows a **copy-able Windows 11 command** bound to
your account:

```
curl.exe -s "http://<host>:8085/api/install?device=anup-pc" | powershell -NoProfile -Command -
```

Paste it into PowerShell on the Windows 11 machine. It downloads the agent
**binary (`.exe`)**, writes the account's `device_id` into a config beside it,
and installs it — so that PC reports under the logged-in account with no manual
login on the agent.

Set these in `.env`:
- `PUBLIC_BASE_URL` — the dashboard URL reachable *from the Windows machine*
  (e.g. `http://192.168.1.20:8085`), else it uses the address you opened it with.
- `AGENT_DOWNLOAD_URL` — where the agent `.exe` is hosted. Defaults to
  `<base>/agent.exe`, i.e. the binary you drop in `public/agent.exe`.
- `AGENT_SERVER_URL` — (optional) telemetry base_url written into the config;
  defaults to the dashboard base URL.

Build the binary: `cd agent/windows && make build-windows`, then copy
`release/windows/Ruki-Q-Agent.exe` to `public/agent.exe` (see `public/README.md`).

## How a device maps to an account

There's no agent login. Each device is tied to an account by its `device_id`,
hardcoded in `DEVICE_ACCOUNTS` (`lib/accounts.js`):

```
anup-pc  -> ANUP
ayush-pc -> ayush
```

Set each Windows machine's agent config `device_id` to `anup-pc` or `ayush-pc`.
Everything it uploads is tagged to that account. Unknown devices → `unassigned`.

## Feeding data (API)

Same-origin routes, so the backend runs on 8085 too. Use a device id that maps
to an account (`anup-pc` / `ayush-pc`).

Screenshot (agent-style JSON):

```bash
curl -X POST http://localhost:8085/api/screenshots \
  -H 'Content-Type: application/json' \
  -d '{"deviceId":"anup-pc","imageBase64":"<raw base64 png>"}'
```

App log:

```bash
curl -X POST http://localhost:8085/api/logs \
  -H 'Content-Type: application/json' \
  -d '{"deviceId":"anup-pc","app":"chrome.exe","title":"Gmail","durationSec":42}'
```

## Test

```bash
npm test    # runs lib/img.test.mjs (no install needed)
```
