import { NextResponse } from "next/server";
import { ACCOUNTS } from "../../../lib/accounts";

export const runtime = "nodejs";

export async function POST(req) {
  const { account, password } = await req.json().catch(() => ({}));
  const rec = ACCOUNTS[account];
  if (!rec || rec.password !== password) {
    return NextResponse.json({ error: "Invalid account or password" }, { status: 401 });
  }
  const res = NextResponse.json({ ok: true, account });
  res.cookies.set("account", account, {
    httpOnly: true,
    sameSite: "lax",
    path: "/",
    maxAge: 60 * 60 * 24 * 7, // 1 week
  });
  return res;
}
