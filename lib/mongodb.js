import { MongoClient } from "mongodb";

// One connection reused across dev hot-reloads (a new client per request would
// exhaust MongoDB connections). Init lazily so a missing URI fails at request
// time with a clear message, not at build/import time.
export async function db() {
  const uri = process.env.MONGODB_URI;
  if (!uri) throw new Error("MONGODB_URI is not set — see .env.local.example");
  if (!global._rukiqMongo) {
    global._rukiqMongo = new MongoClient(uri).connect();
  }
  const client = await global._rukiqMongo;
  return client.db(process.env.MONGODB_DB || "rukiq");
}
