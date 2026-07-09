"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";

// Names only — no passwords in the client bundle.
const SIDES = [
  { id: "ANUP", label: "Anup" },
  { id: "ayush", label: "Ayush" },
];

export default function Login() {
  const router = useRouter();
  const [account, setAccount] = useState("ANUP");
  const [password, setPassword] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setBusy(true);
    setErr("");
    const res = await fetch("/api/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ account, password }),
    });
    setBusy(false);
    if (res.ok) {
      router.push("/");
      router.refresh();
    } else {
      const j = await res.json().catch(() => ({}));
      setErr(j.error || "Login failed");
    }
  }

  return (
    <div className="login">
      <h1>Sign in</h1>
      <div className="muted">Pick a side, then enter its password.</div>

      <div className="cards">
        {SIDES.map((s) => (
          <button
            type="button"
            key={s.id}
            className={"card" + (account === s.id ? " sel" : "")}
            onClick={() => setAccount(s.id)}
          >
            {s.label}
          </button>
        ))}
      </div>

      <form onSubmit={submit}>
        <input
          type="password"
          placeholder={`${account} password`}
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          autoFocus
        />
        <button type="submit" disabled={busy}>
          {busy ? "Signing in…" : `Sign in as ${account}`}
        </button>
      </form>

      {err && <div className="err">{err}</div>}
      <div className="hint muted">Test logins — Anup: anup123 · Ayush: ayush123</div>
    </div>
  );
}
