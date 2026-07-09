import { NextResponse } from "next/server";
import cloudinary from "../../../lib/cloudinary";
import { db } from "../../../lib/mongodb";
import { pngDataUri } from "../../../lib/img.mjs";
import { accountForDevice } from "../../../lib/accounts";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

// GET — latest screenshots, newest first.
export async function GET() {
  const database = await db();
  const shots = await database
    .collection("screenshots")
    .find({}, { projection: { _id: 0 } })
    .sort({ capturedAt: -1 })
    .limit(200)
    .toArray();
  return NextResponse.json(shots);
}

// POST — ingest one screenshot, store the image on Cloudinary and its metadata
// in MongoDB. Accepts either:
//   JSON:      { deviceId, capturedAt, imageBase64 }   (agent-style)
//   form-data: file=<png> [deviceId=...]               (browser/curl)
export async function POST(req) {
  try {
    let dataUri, deviceId, capturedAt;
    const ct = req.headers.get("content-type") || "";

    if (ct.includes("application/json")) {
      const b = await req.json();
      deviceId = b.deviceId || "unknown";
      capturedAt = b.capturedAt ? new Date(b.capturedAt) : new Date();
      dataUri = pngDataUri(b.imageBase64);
    } else {
      const form = await req.formData();
      const file = form.get("file");
      if (!file || typeof file === "string") {
        return NextResponse.json({ error: "file field required" }, { status: 400 });
      }
      deviceId = form.get("deviceId") || "unknown";
      capturedAt = new Date();
      const buf = Buffer.from(await file.arrayBuffer());
      dataUri = `data:${file.type || "image/png"};base64,${buf.toString("base64")}`;
    }

    const account = accountForDevice(deviceId) || "unassigned";

    const up = await cloudinary.uploader.upload(dataUri, { folder: "rukiq/screenshots" });

    await (await db()).collection("screenshots").insertOne({
      account,
      deviceId,
      capturedAt,
      url: up.secure_url,
      publicId: up.public_id,
      createdAt: new Date(),
    });

    return NextResponse.json({ ok: true, url: up.secure_url });
  } catch (e) {
    return NextResponse.json({ error: String(e.message || e) }, { status: 500 });
  }
}
