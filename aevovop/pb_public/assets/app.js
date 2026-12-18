// AevQoin web wallet and explorer — shared helpers.
// Every amount is an integer count of base units rendered as a whole-AEV
// string at 6 decimals, or a plain count. Nothing here is a price per AQ.

const API = "api/aevovop";
const TOKEN_KEY = "aevqoin_api_token";

function el(id) { return document.getElementById(id); }

// The node API token is stored in this browser only. It is never embedded in
// the served page, so a page visitor does not inherit spend authority.
function getToken() {
  try { return localStorage.getItem(TOKEN_KEY) || ""; } catch (e) { return ""; }
}

function setToken(t) {
  try {
    if (t) localStorage.setItem(TOKEN_KEY, t);
    else localStorage.removeItem(TOKEN_KEY);
  } catch (e) { /* storage unavailable: token stays in the field for this page load */ }
}

function authHeaders(extra) {
  const h = extra || {};
  const t = getToken();
  if (t) h["Authorization"] = "Bearer " + t;
  return h;
}

function esc(s) {
  return String(s == null ? "" : s)
    .replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;").replace(/'/g, "&#39;");
}

async function getJSON(path) {
  const r = await fetch(API + path, { headers: authHeaders({ Accept: "application/json" }) });
  const text = await r.text();
  let body = null;
  try { body = text ? JSON.parse(text) : null; } catch (e) { body = text; }
  if (!r.ok) {
    const msg = (body && body.message) ? body.message : (typeof body === "string" ? body : ("HTTP " + r.status));
    throw Object.assign(new Error(msg), { status: r.status, body });
  }
  return body;
}

async function postJSON(path, payload) {
  const r = await fetch(API + path, {
    method: "POST",
    headers: authHeaders({ "Content-Type": "application/json", Accept: "application/json" }),
    body: JSON.stringify(payload || {}),
  });
  const text = await r.text();
  let body = null;
  try { body = text ? JSON.parse(text) : null; } catch (e) { body = text; }
  if (!r.ok) {
    const msg = (body && body.message) ? body.message : (typeof body === "string" ? body : ("HTTP " + r.status));
    throw Object.assign(new Error(msg), { status: r.status, body });
  }
  return body;
}

// fmtAEV renders integer base units as a 6-decimal AEV count. It is a count of
// units, never a price.
function fmtAEV(baseUnits) {
  if (baseUnits == null) return "—";
  const neg = baseUnits < 0;
  let v = Math.abs(Math.trunc(baseUnits));
  const whole = Math.floor(v / 1000000);
  const frac = v % 1000000;
  const s = whole.toLocaleString("en-US") + "." + String(frac).padStart(6, "0");
  return (neg ? "-" : "") + s;
}

// fmtCount renders a plain integer count with thousands separators.
function fmtCount(n) {
  if (n == null) return "—";
  return Number(n).toLocaleString("en-US");
}

function fmtHash(h, head, tail) {
  if (!h) return "—";
  head = head == null ? 10 : head;
  tail = tail == null ? 8 : tail;
  if (h.length <= head + tail + 1) return esc(h);
  return esc(h.slice(0, head)) + "…" + esc(h.slice(-tail));
}

function showNotice(id, kind, msg) {
  const n = el(id);
  if (!n) return;
  n.className = "notice " + kind;
  n.textContent = msg;
  n.style.display = msg ? "block" : "none";
}

function setNet(text) {
  const n = el("net");
  if (n) n.textContent = text;
}

// downloadText triggers a browser download of a text payload.
function downloadText(filename, text, mime) {
  const blob = new Blob([text], { type: mime || "application/octet-stream" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}