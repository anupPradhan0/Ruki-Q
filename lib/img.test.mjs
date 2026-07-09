import assert from "node:assert";
import { pngDataUri } from "./img.mjs";

// raw base64 -> data URI
assert.equal(pngDataUri("AAAA"), "data:image/png;base64,AAAA");
// existing data: header is stripped and re-applied as png
assert.equal(pngDataUri("data:image/jpeg;base64,AAAA"), "data:image/png;base64,AAAA");
// empty -> error
assert.throws(() => pngDataUri(""));
assert.throws(() => pngDataUri(null));

console.log("img.test ok");
