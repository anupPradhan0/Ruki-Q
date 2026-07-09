import { NextResponse } from "next/server";
import { db } from "../../../lib/mongodb";
import { accountForDevice } from "../../../lib/accounts";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

// GET — latest app-usage logs, newest first.
export async function GET() {
  const database = await db();
  const logs = await database
    .collection("applogs")
    .find({}, { projection: { _id: 0 } })
    .sort({ startedAt: -1 })
    .limit(500)
    .toArray();
  return NextResponse.json(logs);
}

// POST — ingest one app-usage log:
//   { deviceId, app, title, startedAt, endedAt, durationSec }
export async function POST(req) {
  try {
    const b = await req.json();
    const deviceId = b.deviceId || "unknown";
    await (await db()).collection("applogs").insertOne({
      account: accountForDevice(deviceId) || "unassigned",
      deviceId,
      app: b.app || b.appName || "",
      title: b.title || b.windowTitle || "",
      startedAt: b.startedAt ? new Date(b.startedAt) : new Date(),
      endedAt: b.endedAt ? new Date(b.endedAt) : null,
      durationSec: Number(b.durationSec || 0),
      createdAt: new Date(),
    });
    return NextResponse.json({ ok: true });
  } catch (e) {
    return NextResponse.json({ error: String(e.message || e) }, { status: 500 });
  }
}
