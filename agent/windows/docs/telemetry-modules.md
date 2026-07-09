# Telemetry modules (slim agent)

All payloads use the envelope in `internal/models/payload.go`: `agent_id`, `hostname`, `collected_at`, `module`, `data`.

Upload: `POST {base_url}/telemetry` with a JSON array of payloads. Default intervals: **1 minute** collect and upload; **2 seconds** focus poll.

## Modules

| Module | Feature flag | Description |
|--------|--------------|-------------|
| `heartbeat` | always on | Agent version, device id, hostname |
| `apptimeline` | `app` | Foreground app sessions (open/close, duration, window title, document path) |
| `browser` | `browser` | Browser tab sessions (URL, title, dwell time) |
| `screenshot` | `screenshot` | PNG desktop capture with `collected_at` |
| `systemevents` | `system_events` | Power, lock, display, session events |

## Offline sync

Failed uploads re-queue batches in `{data_dir}/queue.json`. Data is sent when connectivity returns (no drop unless the queue file is manually cleared).

## Removed modules

`geo`, `printer`, `usb`, `disk`, `software`, `softwarelog`, `process`, `activity`, `recording` (manual screen/audio capture), live A/V streaming (Watch/Listen), and hardware `system` snapshots are no longer collected.
