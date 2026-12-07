"use client";

// Klien API frontend: SETIAP permintaan membawa X-Request-Id (trace id) dan X-Actor.
// Trace id yang sama dipakai backend untuk log teknis dan audit trail.

const ACTOR_KEY = "bank_actor";
const LAST_REQ_KEY = "bank_last_request_id";

export function getActor() {
  if (typeof window === "undefined") return "teller";
  return window.localStorage.getItem(ACTOR_KEY) || "teller";
}

export function setActor(actor) {
  window.localStorage.setItem(ACTOR_KEY, actor);
}

export function getLastRequestId() {
  if (typeof window === "undefined") return "";
  return window.localStorage.getItem(LAST_REQ_KEY) || "";
}

export function rememberRequestId(id) {
  if (typeof window !== "undefined" && id) window.localStorage.setItem(LAST_REQ_KEY, id);
}

export function newRequestId() {
  if (typeof crypto !== "undefined" && crypto.randomUUID) return crypto.randomUUID();
  return `req-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`;
}

export async function api(path, { method = "GET", body, requestId, headers } = {}) {
  const rid = requestId || newRequestId();
  const res = await fetch(`/api${path}`, {
    method,
    cache: "no-store",
    headers: {
      "Content-Type": "application/json",
      "X-Request-Id": rid,
      "X-Actor": getActor(),
      ...headers,
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const text = await res.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = text;
  }
  rememberRequestId(rid);
  return { ok: res.ok, status: res.status, data, requestId: rid, replay: res.headers.get("Idempotent-Replay") === "true" };
}

export function rupiah(n) {
  return "Rp" + Number(n || 0).toLocaleString("id-ID");
}

export function tanggal(iso) {
  if (!iso) return "-";
  return new Date(iso).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" });
}
