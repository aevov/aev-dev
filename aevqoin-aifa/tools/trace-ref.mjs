// Independent Node reference for the AevQoin action-trace grade gate.
// Implements the same chain, the same hash-based counter DRBG
// (httq_drbg.aifa) and the same AES-256-CBC seal (httq_aes.aifa +
// httq_crypto.aifa) off-guest, and prints the same lines as
// test_trace_main.aifa. tools/grade-trace.sh diffs the two outputs; any
// mismatch fails the gate. Test constants only, identical to the guest.

import { createHmac, createHash, createCipheriv, createDecipheriv } from "node:crypto";

const DOMAIN = "AEVQOIN_TRACE_V1";
const KEY = Buffer.from("aevqoin-trace-grade-key", "utf8");
const OPS = [
  "op0:transfer:1500000",
  "op1:stake:250000",
  "op2:validate:block-8812",
  "op3:reward:node-7:1200",
  "op4:seal:evaluation-42",
];
const TAMPERED = [
  "op0:transfer:1500000",
  "op1:stake:999999",
  "op2:validate:block-8812",
  "op3:reward:node-7:1200",
  "op4:seal:evaluation-42",
];
const SEED = Buffer.from("0123456789abcdef0123456789abcdef", "utf8");
const ENC_KEY = Buffer.from("aevqoin-seal-grade-key-32-bytes!", "utf8");
const PAYLOAD = Buffer.from("sealed-evaluation-result-42", "utf8");

function hmac(key, ...parts) {
  return createHmac("sha256", key).update(Buffer.concat(parts)).digest();
}

function sha256(buf) {
  return createHash("sha256").update(buf).digest();
}

function traceSign(key, ops) {
  let token = hmac(key, Buffer.from(DOMAIN, "utf8"));
  const tokens = [token];
  for (const op of ops) {
    token = hmac(key, token, Buffer.from(op, "utf8"));
    tokens.push(token);
  }
  return tokens;
}

function traceVerify(key, ops, tokens) {
  let expected = hmac(key, Buffer.from(DOMAIN, "utf8"));
  if (!expected.equals(tokens[0])) return 0;
  for (let i = 0; i < ops.length; i++) {
    expected = hmac(key, expected, Buffer.from(ops[i], "utf8"));
    if (!expected.equals(tokens[i + 1])) return 0;
  }
  return 1;
}

function traceCoherence(key, ops, tokens) {
  const total = tokens.length;
  if (total === 0) return 0;
  let expected = hmac(key, Buffer.from(DOMAIN, "utf8"));
  let verified = expected.equals(tokens[0]) ? 1 : 0;
  for (let i = 0; i < total - 1; i++) {
    expected = hmac(key, expected, Buffer.from(ops[i], "utf8"));
    if (expected.equals(tokens[i + 1])) verified += 1;
  }
  return Math.floor((verified * 1000) / total);
}

// Hash-based counter DRBG, ported from httq_drbg.aifa:
//   out = SHA256(V || counter_be32); V = (V + out + counter + 1) mod 2^256.
function makeDrbg(seedBytes) {
  const MASK = (1n << 256n) - 1n;
  let v = BigInt("0x" + seedBytes.toString("hex"));
  let counter = 1;
  return function next() {
    const counterBuf = Buffer.alloc(4);
    counterBuf.writeUInt32BE(counter);
    const vBuf = Buffer.from(v.toString(16).padStart(64, "0"), "hex");
    const out = sha256(Buffer.concat([vBuf, counterBuf]));
    v = (v + BigInt("0x" + out.toString("hex")) + BigInt(counter) + 1n) & MASK;
    counter += 1;
    return out;
  };
}

// httq_crypto.aifa: a key that is not 32 bytes is normalised with sha256.
function aesKey(key) {
  return key.length === 32 ? key : sha256(key);
}

function sealBlob(payload, key) {
  const next = makeDrbg(SEED);
  // httq_packet_new draws once for the packet id; httq_encrypt_packet draws
  // once more for the IV. The id is not printed, but the draw order is part
  // of the graded contract.
  sha256(next());
  const iv = next().subarray(0, 16);
  const cipher = createCipheriv("aes-256-cbc", aesKey(key), iv);
  return Buffer.concat([iv, cipher.update(payload), cipher.final()]);
}

function openBlob(blob, key) {
  const iv = blob.subarray(0, 16);
  const ct = blob.subarray(16);
  const decipher = createDecipheriv("aes-256-cbc", aesKey(key), iv);
  return Buffer.concat([decipher.update(ct), decipher.final()]);
}

const tokens = traceSign(KEY, OPS);
console.log("TOKEN0 " + tokens[0].toString("hex"));
console.log("TOKENFINAL " + tokens[tokens.length - 1].toString("hex"));
console.log("VERIFY " + traceVerify(KEY, OPS, tokens));
console.log("TAMPERED_VERIFY " + traceVerify(KEY, TAMPERED, tokens));
console.log("TCS_PERMILLE " + traceCoherence(KEY, OPS, tokens));
console.log("TAMPERED_TCS_PERMILLE " + traceCoherence(KEY, TAMPERED, tokens));
const blob = sealBlob(PAYLOAD, ENC_KEY);
console.log("SEAL_BLOB " + blob.toString("hex"));
console.log("SEAL_OPEN " + openBlob(blob, ENC_KEY).toString("hex"));