#!/usr/bin/env bash
# Demo alur bisnis lengkap: 2 nasabah, 2 rekening, setoran, transfer (1 trace id).
# Pemakaian:  ./scripts/demo.sh
# Butuh: curl, jq
set -euo pipefail

BASE="${BASE_URL:-http://localhost:8088}"
ACTOR="Zaki"

rid() { cat /proc/sys/kernel/random/uuid 2>/dev/null || uuidgen; }
H() { echo -H "Content-Type: application/json" -H "X-Actor: $ACTOR" -H "X-Request-Id: $1"; }

post() { # path body rid [extra-header]
  local path=$1 body=$2 r=$3 extra=${4:-}
  curl -sS -X POST "$BASE$path" -H "Content-Type: application/json" -H "X-Actor: $ACTOR" \
    -H "X-Request-Id: $r" ${extra:+-H "$extra"} -d "$body"
}
get() { curl -sS "$BASE$1" -H "X-Actor: $ACTOR" -H "X-Request-Id: $(rid)"; }

echo "Gateway: $BASE"

LOGIN_RID=$(rid)
post /api/audit/login "{\"actor\":\"$ACTOR\"}" "$LOGIN_RID" >/dev/null
echo "[1] login sebagai $ACTOR trace=$LOGIN_RID"

ACAK=$(date +%s)$RANDOM
N1=$(post /api/nasabah "{\"nama\":\"Demo Satu $ACAK\",\"nik\":\"3271${ACAK: -10}\",\"email\":\"demo1.$ACAK@example.com\",\"no_hp\":\"081234567890\",\"alamat\":\"Jl. Demo 1\",\"tanggal_lahir\":\"1995-01-15\",\"status\":\"aktif\"}" "$(rid)")
N2=$(post /api/nasabah "{\"nama\":\"Demo Dua $ACAK\",\"nik\":\"3272${ACAK: -10}\",\"email\":\"demo2.$ACAK@example.com\",\"no_hp\":\"081298765432\",\"alamat\":\"Jl. Demo 2\",\"tanggal_lahir\":\"1993-05-20\",\"status\":\"aktif\"}" "$(rid)")
ID1=$(echo "$N1" | jq -r .id); ID2=$(echo "$N2" | jq -r .id)
echo "[2] nasabah: #$ID1, #$ID2"

R1=$(post /api/rekening "{\"nasabah_id\":$ID1,\"jenis\":\"tabungan\",\"saldo_awal\":0}" "$(rid)")
R2=$(post /api/rekening "{\"nasabah_id\":$ID2,\"jenis\":\"tabungan\",\"saldo_awal\":0}" "$(rid)")
RK1=$(echo "$R1" | jq -r .id); RK2=$(echo "$R2" | jq -r .id)
echo "[3] rekening: $(echo "$R1" | jq -r .nomor) (#$RK1), $(echo "$R2" | jq -r .nomor) (#$RK2)"

post "/api/rekening/$RK1/setor" '{"jumlah":1000000}' "$(rid)" >/dev/null
post "/api/rekening/$RK2/setor" '{"jumlah":250000}' "$(rid)" >/dev/null
echo "[4] setoran: 1.000.000 -> #$RK1, 250.000 -> #$RK2"

TRACE=$(rid)
IDEM=$(rid)
T=$(post /api/transaksi/transfer "{\"dari_rekening_id\":$RK1,\"ke_rekening_id\":$RK2,\"jumlah\":25000,\"keterangan\":\"demo UTS kelompok 5\"}" "$TRACE" "Idempotency-Key: $IDEM")
echo "[5] transfer sukses: transaksi #$(echo "$T" | jq -r .transaksi.id)"
echo "    TRACE ID = $TRACE"

T2=$(post /api/transaksi/transfer "{\"dari_rekening_id\":$RK1,\"ke_rekening_id\":$RK2,\"jumlah\":25000,\"keterangan\":\"demo UTS kelompok 5\"}" "$(rid)" "Idempotency-Key: $IDEM")
echo "[6] kirim ulang kunci sama -> transaksi #$(echo "$T2" | jq -r .transaksi.id) (harus sama)"

echo
echo "[7] audit trail untuk trace $TRACE"
get "/api/audit?request_id=$TRACE&limit=100" | jq -r '.items[] | [.created_at,.service,.actor,.action,.entity,.entity_id,.outcome] | @tsv' | column -t

echo
echo "[8] log teknis: docker compose -f deploy/docker-compose.yml logs nasabah rekening transaksi notifikasi audit | grep $TRACE"
