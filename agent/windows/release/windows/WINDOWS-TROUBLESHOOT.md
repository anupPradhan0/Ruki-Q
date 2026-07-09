# Ruki-Q — Windows troubleshooting

Install location: `%LOCALAPPDATA%\Ruki-Q\`

## Check if the agent is running

```bat
"%LOCALAPPDATA%\Ruki-Q\Ruki-Q-Agent.exe" -status
tasklist /FI "IMAGENAME eq Ruki-Q-Agent.exe"
```

**Task Manager:** open **Details** (not Apps only), sort by name, find **Ruki-Q-Agent.exe**. The agent runs hidden (no window).

## Start / restart agent

```bat
"%LOCALAPPDATA%\Ruki-Q\Ruki-Q-Agent.exe" -launch-background -config "%LOCALAPPDATA%\Ruki-Q\config.yaml"
```

Or run **START-AGENT.bat** from the zip folder.

## Debug (visible console — must stay in Task Manager)

```bat
"%LOCALAPPDATA%\Ruki-Q\Ruki-Q-Agent.exe" -foreground -config "%LOCALAPPDATA%\Ruki-Q\config.yaml"
```

Leave that window open; you should see `agent starting` with `pid=` in the log.

## PID file

After start, check:

```bat
type "%LOCALAPPDATA%\Ruki-Q\data\agent.pid"
type "%LOCALAPPDATA%\Ruki-Q\data\logs\spawn.log"
```

## Log files (all under `data\logs\`)

| File | What it shows |
|------|----------------|
| `install.log` | INSTALL.bat / START-AGENT.bat steps + wait loop |
| `spawn.log` | Direct vs PowerShell launch, PID, health checks |
| `agent.log` | Runtime uploads, collectors, errors |
| `bootstrap.log` | Install/CLI bootstrap errors |
| `crash.log` | Panics, spawn child died, fatal exits |

```bat
type "%LOCALAPPDATA%\Ruki-Q\data\logs\install.log"
type "%LOCALAPPDATA%\Ruki-Q\data\logs\spawn.log"
type "%LOCALAPPDATA%\Ruki-Q\data\logs\agent.log"
type "%LOCALAPPDATA%\Ruki-Q\data\logs\crash.log"
```

## One-command diagnose

```bat
"%LOCALAPPDATA%\Ruki-Q\Ruki-Q-Agent.exe" -diagnose -config "%LOCALAPPDATA%\Ruki-Q\config.yaml"
```

Prints last 20 lines of every log + tasklist + `-status`.

**New slim agent** should show:

- `collectors=5` and `pollers=2` on startup
- `uploaded batch` with modules like `heartbeat`, `apptimeline`, `browser`, `screenshot`, `systemevents` — **not** `usb`, `disk`, `geo`, `process`, `system`

## Clear old offline queue (fixes old modules re-uploading)

Stop the agent (Task Manager → End **Ruki-Q-Agent.exe**), then:

```bat
del "%LOCALAPPDATA%\Ruki-Q\data\queue.json"
```

Start the agent again.

## Config and server URL

```bat
type "%LOCALAPPDATA%\Ruki-Q\config.yaml"
```

`base_url` must match your Linux **make live** ngrok URL (ends with `/v1`).

If you see `ERR_NGROK_3200` or `404` in the log, on Linux run:

```bash
cd agent
make live
```

Copy the new URL into `config.yaml` on the PC and restart the agent.

## Reinstall from latest zip

1. On Linux: `make package-windows` → send `dist/Ruki-Q-Windows.zip`
2. On Windows: unzip, run **INSTALL.bat** (install clears `queue.json` automatically)
3. Check **BUILD_ID.txt** date matches your build day

## Dashboard still shows old modules

Old data is on the Linux server. Clear it there:

```bash
make live-stop
printf '[]\n' > data/telemetry.json
make live
```

Then wait for new uploads from the PC with the slim agent.
