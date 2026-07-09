// Normalize a base64 image payload (raw, or an existing data: URI) into a
// Cloudinary-ready PNG data URI. The agent's screenshot module sends raw PNG
// base64; a browser file upload may prefix its own data: header.
export function pngDataUri(imageBase64) {
  const raw = String(imageBase64 || "").replace(/^data:image\/\w+;base64,/, "");
  if (!raw) throw new Error("empty image");
  return `data:image/png;base64,${raw}`;
}
