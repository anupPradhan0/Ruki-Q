# Ruki-Q — Windows install

## Linux (server) — do first

```bash
cd agent
make package-windows    # creates dist/Ruki-Q-Windows.zip
make live               # keep this terminal open
```

Open the dashboard URL printed by `make live` in your browser.

Send **`dist/Ruki-Q-Windows.zip`** to the Windows PC (not an old unzipped folder).

---

## Windows — each PC (one time)

1. **Delete** old folders (`Ruki-Q-Windows (6)`, etc.).
2. Unzip **only** the new `Ruki-Q-Windows.zip`.
3. Open `BUILD_ID.txt` — must show a recent build date.
4. Edit `configs\config.yaml` if ngrok URL changed (`base_url: "https://....ngrok-free.dev/v1"`).
5. Run **`INSTALL.bat`** (double-click OK). **Close only the installer window** when done — the agent keeps running.
6. If the agent is not visible: see **`WINDOWS-TROUBLESHOOT.md`** in the zip (Task Manager → **Details** → `Ruki-Q-Agent.exe`).

Install clears old **`data\queue.json`** so previous `usb`/`disk`/`geo` uploads are not resent.

**Correct install output:**

```text
Install to: C:\Users\...\AppData\Local\Ruki-Q
[OK] Config and agent copied.
[OK] Autostart: Ruki-Q-Agent on sign-in (hidden, no extra window)
[OK] Agent started hidden (no second terminal)
[OK] Ruki-Q-Agent.exe is RUNNING (waited up to 15s)
[OK] Cleared old upload queue (queue.json)
No extra window - safe to close this installer.
```

**Wrong (old zip):** `Ruki-Q-Agent.exe -install` as Step 2, or `schtasks /Run` after install (second black window).

---

## Background and autostart (no extra terminal)

| What | How |
|------|-----|
| Install location | `%LOCALAPPDATA%\Ruki-Q\` |
| Runs in background | Hidden PowerShell `Start-Process` + `-background` |
| After sign-in | Task **Ruki-Q-Agent** (`ONLOGON`) — TR uses hidden PowerShell |
| After install | `-launch-background` only (not `schtasks /Run`) |

You should see **only one window** during install (the installer). **No second black CMD** to keep open.

**Verify autostart (Task To Run should mention powershell):**

```bat
schtasks /Query /TN "Ruki-Q-Agent" /V /FO LIST
```

**Start manually (if needed):**

```bat
"%LOCALAPPDATA%\Ruki-Q\Ruki-Q-Agent.exe" -launch-background -config "%LOCALAPPDATA%\Ruki-Q\config.yaml"
```

Or **`START-AGENT.bat`**.

**Status:**

```bat
"%LOCALAPPDATA%\Ruki-Q\Ruki-Q-Agent.exe" -status
```

**Logs:** `%LOCALAPPDATA%\Ruki-Q\data\logs\agent.log` — look for `uploaded batch`

**Dashboard:** ngrok URL without `/v1`

## What the agent collects

Only: app focus timeline, browser tab timeline, screenshots (1m), system events (power/lock/display), manual recording (owner-started), and heartbeat. Upload every **1 minute**. See `docs/telemetry-modules.md`.

**Start screen recording from server:**

```bash
curl -X POST "https://YOUR-NGROK/v1/agents/HOSTNAME/commands" \
  -H "Content-Type: application/json" \
  -d '{"type":"start_screen","triggered_by":"owner"}'
# Stop: {"type":"stop_screen"}
```

---

## Access denied fix

Install uses **LocalAppData**, not locked ProgramData.  
If you still see ProgramData errors, you are on an **old zip**.

Optional: right-click INSTALL.bat → Run as administrator (cleanup only).

---

## Autostart note

Autostart runs when **you sign in to Windows** (`ONLOGON`), not at the boot screen before login. That is normal for a non-admin user install (screenshots, your session).
