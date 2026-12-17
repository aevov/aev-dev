#!/bin/sh
# Grade gate for aevqoin_trace.aifa (AevQoin action-trace layer).
#
# Rows, in order:
#   normal       the module as written, compiled and run on the C host; its
#                nine output lines must be byte-identical to tools/trace-ref.mjs,
#                an independent Node implementation of the same chain, DRBG and
#                seal on the same constants.
#   determinism  two independent builds of the normal guest must produce the
#                same peer.qasm digest.
#   m-domain     the domain tag in the module copy changed V1 -> V2. The gate
#                passes only when the guest output then DIFFERS from the Node
#                reference: a check that cannot fail on a wrong module grades
#                nothing.
#   m-order      the chain step's concat order changed. Same rule: the guest
#                must differ from the reference.
#
# A mutation whose anchor is not found on exactly one line aborts the gate
# before anything is graded. Mutations are applied to a copy in the work dir,
# never in place.
#
# Usage: sh tools/grade-trace.sh
set -u

HERE="$(cd "$(dirname "$0")" && pwd)"
DIR="$(cd "$HERE/.." && pwd)"
WORK="$DIR/work"
TOOLS="${QASSEMBLY_TOOLS:-/home/baba/qassembly-e8b5d13/tools}"
CORE="${AEVQOIN_AIFA_CORE:-$HOME/cr8os-fleet/src}"
MODULE="$DIR/aevqoin_trace.aifa"
MAIN="$DIR/test_trace_main.aifa"
REF="$HERE/trace-ref.mjs"
PINNED_SRC="/home/baba/Desktop/complete quantum/cr8OS-complete-quantum/qassembly/tools/qlvm.c"
PINNED_SHA="28c5e9484eb88402"
FUEL=4294967295

FAILURES=0

fail() {
    echo "FAIL $1"
    FAILURES=$((FAILURES + 1))
}

pass() {
    echo "PASS $1"
}

mkdir -p "$WORK"

# The interpreter is built from the pinned source so the grade does not ride
# on whatever binary happens to be on the host.
QLVM="$WORK/qlvm"
if [ ! -f "$PINNED_SRC" ]; then
    echo "pinned interpreter source not found: $PINNED_SRC"
    exit 1
fi
SRC_SHA="$(sha256sum "$PINNED_SRC" | cut -c1-16)"
if [ "$SRC_SHA" != "$PINNED_SHA" ]; then
    echo "qlvm.c digest $SRC_SHA != pinned $PINNED_SHA"
    exit 1
fi
gcc -O2 -Wall -Wextra -std=c11 -o "$QLVM" "$PINNED_SRC" || { echo "build qlvm failed"; exit 1; }

for f in "$CORE/httq_util.aifa" "$CORE/httq_sha256.aifa" "$CORE/httq_drbg.aifa" \
         "$CORE/httq_aes.aifa" "$CORE/httq_packet.aifa" "$CORE/httq_crypto.aifa"; do
    if [ ! -f "$f" ]; then
        echo "core module not found: $f (set AEVQOIN_AIFA_CORE)"
        exit 1
    fi
done

# build_one <dir> <module-path>: compile, fuel, assemble, run; guest output
# lands in <dir>/guest.out
build_one() {
    _dir="$1"
    _mod="$2"
    mkdir -p "$_dir"
    cat "$CORE/httq_util.aifa" "$CORE/httq_sha256.aifa" "$CORE/httq_drbg.aifa" \
        "$CORE/httq_aes.aifa" "$CORE/httq_packet.aifa" "$CORE/httq_crypto.aifa" \
        "$_mod" "$MAIN" > "$_dir/combined.aifa" || return 1
    python3 "$TOOLS/aifa_compiler.py" "$_dir/combined.aifa" "$_dir/peer.qa" > "$_dir/build.log" 2>&1 || { tail -5 "$_dir/build.log"; return 1; }
    sed -i "s/^\.fuel .*/.fuel $FUEL/" "$_dir/peer.qa" || return 1
    grep -q "^\.fuel $FUEL$" "$_dir/peer.qa" || { echo "fuel directive missing in $_dir/peer.qa"; return 1; }
    python3 "$TOOLS/qasm_assembler.py" "$_dir/peer.qa" "$_dir/peer.qasm" >> "$_dir/build.log" 2>&1 || { tail -5 "$_dir/build.log"; return 1; }
    timeout 600 "$QLVM" "$_dir/peer.qasm" > "$_dir/guest.out" 2> "$_dir/guest.err"
    _rc=$?
    if [ "$_rc" -ne 0 ]; then
        echo "guest run failed (rc $_rc), stderr tail:"
        tail -5 "$_dir/guest.err"
        return 1
    fi
    return 0
}

# apply_mutation <module-path> <out-path> <anchor> <replacement>: the anchor
# must be found on exactly one line of the module, or the gate aborts.
apply_mutation() {
    _src="$1"
    _dst="$2"
    _anchor="$3"
    _repl="$4"
    _count="$(grep -cF "$_anchor" "$_src")"
    if [ "$_count" -ne 1 ]; then
        echo "mutation anchor found on $_count lines, want 1: $_anchor"
        exit 1
    fi
    sed "s/$(printf '%s' "$_anchor" | sed 's/[\/&]/\\&/g')/$(printf '%s' "$_repl" | sed 's/[\/&]/\\&/g')/" "$_src" > "$_dst" || exit 1
}

# Row 1: normal.
node "$REF" > "$WORK/reference.out" || { echo "node reference failed"; exit 1; }
if build_one "$WORK/normal" "$MODULE"; then
    # The interpreter prints a load header and an execution footer around the
    # guest's own stdout; the graded contract is the nine lines it emits.
    grep -E '^(TOKEN0|TOKENFINAL|VERIFY|TAMPERED_VERIFY|TCS_PERMILLE|TAMPERED_TCS_PERMILLE|SEAL_BLOB|SEAL_OPEN) ' \
        "$WORK/normal/guest.out" > "$WORK/normal/lines.out"
    if [ "$(wc -l < "$WORK/normal/lines.out")" -ne 8 ]; then
        fail "normal (guest emitted $(wc -l < "$WORK/normal/lines.out") of 8 contract lines)"
    elif diff -u "$WORK/reference.out" "$WORK/normal/lines.out" > "$WORK/normal.diff"; then
        pass "normal (guest output byte-identical to the Node reference)"
    else
        fail "normal"
        sed -n '1,20p' "$WORK/normal.diff"
    fi
else
    fail "normal (build or run)"
fi

# Row 2: determinism — two independent builds, same qasm digest.
if build_one "$WORK/det2" "$MODULE"; then
    D1="$(sha256sum "$WORK/normal/peer.qasm" | cut -d' ' -f1)"
    D2="$(sha256sum "$WORK/det2/peer.qasm" | cut -d' ' -f1)"
    if [ "$D1" = "$D2" ]; then
        pass "determinism ($D1)"
    else
        fail "determinism"
    fi
else
    fail "determinism (build or run)"
fi

# mutation_lines <dir>: filter a guest run's contract lines, or report how
# many it emitted.
mutation_lines() {
    grep -E '^(TOKEN0|TOKENFINAL|VERIFY|TAMPERED_VERIFY|TCS_PERMILLE|TAMPERED_TCS_PERMILLE|SEAL_BLOB|SEAL_OPEN) ' \
        "$1/guest.out" > "$1/lines.out"
    wc -l < "$1/lines.out" | tr -d ' '
}

# Row 3: mutation — wrong domain tag must break the match with the reference.
# The anchor names the call, not the bare tag: the module's header comment
# quotes the tag too, and a bare tag is found on two lines.
apply_mutation "$MODULE" "$WORK/m-domain.aifa" \
    'str_to_bytes("AEVQOIN_TRACE_V1")' 'str_to_bytes("AEVQOIN_TRACE_V2")'
if build_one "$WORK/mut-domain" "$WORK/m-domain.aifa"; then
    N="$(mutation_lines "$WORK/mut-domain")"
    if [ "$N" -ne 8 ]; then
        fail "m-domain (mutated guest emitted $N of 8 contract lines)"
    elif diff -q "$WORK/reference.out" "$WORK/mut-domain/lines.out" > /dev/null; then
        fail "m-domain (guest matched the reference despite the wrong tag)"
    else
        pass "m-domain (output differs from the reference, as it must)"
    fi
else
    fail "m-domain (build or run)"
fi

# Row 4: mutation — swapped chain order must break the match.
apply_mutation "$MODULE" "$WORK/m-order.aifa" \
    "concat_arrays(prev_token, op_bytes)" "concat_arrays(op_bytes, prev_token)"
if build_one "$WORK/mut-order" "$WORK/m-order.aifa"; then
    N="$(mutation_lines "$WORK/mut-order")"
    if [ "$N" -ne 8 ]; then
        fail "m-order (mutated guest emitted $N of 8 contract lines)"
    elif diff -q "$WORK/reference.out" "$WORK/mut-order/lines.out" > /dev/null; then
        fail "m-order (guest matched the reference despite the swapped concat)"
    else
        pass "m-order (output differs from the reference, as it must)"
    fi
else
    fail "m-order (build or run)"
fi

if [ "$FAILURES" -eq 0 ]; then
    echo "GATE PASS: 4 rows"
    exit 0
else
    echo "GATE FAIL: $FAILURES row(s)"
    exit 1
fi