import { accountForDevice } from "../../../lib/accounts";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

// GET /api/install?device=anup-pc
// Returns a Windows 11 PowerShell script that downloads the agent BINARY (.exe),
// binds it to this device's account (writes device_id into a config beside the
// exe), and installs it. Piped into PowerShell by the dashboard's copy-command.
function ps(text) {
  return new Response(text, {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
}

export async function GET(req) {
  const device = new URL(req.url).searchParams.get("device") || "";
  if (!accountForDevice(device)) {
    return ps(`Write-Error "Unknown device '${device}' — not mapped to any account."`);
  }

  const base = process.env.PUBLIC_BASE_URL || new URL(req.url).origin;
  // Default to the binary served by this app at /agent.exe (drop the locally
  // built exe into public/agent.exe). Override with AGENT_DOWNLOAD_URL.
  const downloadUrl = process.env.AGENT_DOWNLOAD_URL || `${base}/agent.exe`;
  const serverUrl = process.env.AGENT_SERVER_URL || base;

  const script = `# Ruki-Q agent — Windows 11 install for device ${device}
$ErrorActionPreference = 'Stop'
$dir = "$env:LOCALAPPDATA\\Ruki-Q"
New-Item -ItemType Directory -Force -Path $dir | Out-Null
$exe = Join-Path $dir 'Ruki-Q-Agent.exe'

Write-Host "Downloading agent..."
curl.exe -L "${downloadUrl}" -o $exe

# Bind this install to the account by writing device_id into a config next to the exe.
@"
server:
  base_url: "${serverUrl}"
  timeout: 30s
  retry_max: 3
agent:
  device_id: "${device}"
  collection_interval: 1m
  upload_interval: 1m
  screenshot_interval: 30s
  focus_poll_interval: 2s
logging:
  level: info
features:
  app: true
  browser: true
  screenshot: true
  system_events: true
"@ | Set-Content -Path (Join-Path $dir 'config.yaml') -Encoding UTF8

Write-Host "Installing (device ${device})..."
Start-Process -FilePath $exe -ArgumentList '-install','-config',(Join-Path $dir 'config.yaml') -Wait
Write-Host "Done — this PC is now reporting as ${device}."
`;
  return ps(script);
}
