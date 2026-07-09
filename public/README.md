# public/

Static files served at the site root.

Drop the locally-built Windows agent binary here as **`agent.exe`** — it will be
served at `/agent.exe`, which is what the dashboard's install command downloads
by default. Build it with:

```
cd agent/windows
make build-windows          # -> release/windows/Ruki-Q-Agent.exe
cp release/windows/Ruki-Q-Agent.exe ../../public/agent.exe
```

To host the binary elsewhere instead (e.g. a release URL), set
`AGENT_DOWNLOAD_URL` in `.env` and the install command uses that.
