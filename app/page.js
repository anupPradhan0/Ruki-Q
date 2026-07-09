import { cookies, headers } from "next/headers";
import { redirect } from "next/navigation";
import { db } from "../lib/mongodb";
import { ACCOUNTS, deviceForAccount } from "../lib/accounts";
import LogoutButton from "./logout-button";
import InstallCommand from "./install-command";

export const dynamic = "force-dynamic";

async function load(account) {
  try {
    const database = await db();
    const [shots, logs] = await Promise.all([
      database.collection("screenshots").find({ account }, { projection: { _id: 0 } })
        .sort({ capturedAt: -1 }).limit(60).toArray(),
      database.collection("applogs").find({ account }, { projection: { _id: 0 } })
        .sort({ startedAt: -1 }).limit(200).toArray(),
    ]);
    return { shots, logs, error: null };
  } catch (e) {
    return { shots: [], logs: [], error: String(e.message || e) };
  }
}

function fmt(d) {
  return d ? new Date(d).toLocaleString() : "—";
}

export default async function Page() {
  const account = cookies().get("account")?.value;
  if (!account || !ACCOUNTS[account]) redirect("/login");

  const { shots, logs, error } = await load(account);

  // Per-account Windows 11 install command. The device id is baked in, so the
  // agent this user installs reports under their account automatically.
  const device = deviceForAccount(account) || account;
  const base = process.env.PUBLIC_BASE_URL || `http://${headers().get("host") || "localhost:8085"}`;
  const installUrl = `${base}/api/install?device=${encodeURIComponent(device)}`;
  const installCommand = `curl.exe -s "${installUrl}" | powershell -NoProfile -Command -`;

  return (
    <div className="wrap">
      <div className="topbar">
        <div>
          <h1>Ruki-Q — Screenshots & App Logs</h1>
          <div className="muted">
            Signed in as <b>{ACCOUNTS[account].label}</b> ({account})
          </div>
        </div>
        <LogoutButton />
      </div>

      <InstallCommand command={installCommand} device={device} />

      {error && (
        <div className="err">
          Could not load data: {error}
          <br />
          Set MONGODB_URI in <code>dev/.env</code> and make sure MongoDB is running.
        </div>
      )}

      <h2>Screenshots ({shots.length})</h2>
      {shots.length === 0 ? (
        <div className="empty">No screenshots yet for this account.</div>
      ) : (
        <div className="grid">
          {shots.map((s, i) => (
            <a className="shot" key={i} href={s.url} target="_blank" rel="noreferrer">
              <img src={s.url} alt="screenshot" loading="lazy" />
              <div className="meta">
                <div className="dev">{s.deviceId}</div>
                <div className="muted">{fmt(s.capturedAt)}</div>
              </div>
            </a>
          ))}
        </div>
      )}

      <h2>App Logs ({logs.length})</h2>
      {logs.length === 0 ? (
        <div className="empty">No app logs yet for this account.</div>
      ) : (
        <table>
          <thead>
            <tr>
              <th>Device</th>
              <th>Application</th>
              <th>Window title</th>
              <th>Started</th>
              <th className="num">Duration (s)</th>
            </tr>
          </thead>
          <tbody>
            {logs.map((l, i) => (
              <tr key={i}>
                <td>{l.deviceId}</td>
                <td>{l.app}</td>
                <td className="muted">{l.title}</td>
                <td>{fmt(l.startedAt)}</td>
                <td className="num">{l.durationSec || 0}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
