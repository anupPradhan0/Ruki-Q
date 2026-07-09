"use client";

import { useState } from "react";

export default function InstallCommand({ command, device }) {
  const [copied, setCopied] = useState(false);
  async function copy() {
    try {
      await navigator.clipboard.writeText(command);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      /* clipboard blocked (e.g. non-https) — user can select the text manually */
    }
  }
  return (
    <div className="install">
      <div className="install-head">
        <span>
          Install the agent on <b>Windows 11</b> — binds this PC to your account (<code>{device}</code>)
        </span>
        <button className="copy" onClick={copy}>
          {copied ? "Copied ✓" : "Copy"}
        </button>
      </div>
      <code className="cmd">{command}</code>
      <div className="muted small">Paste into PowerShell on the Windows 11 machine and press Enter.</div>
    </div>
  );
}
