# Bank Syariah Sejahtera - Microservices + Traceability + Audit Trail

UTS **Sistem Terdistribusi (MITI.504)** - Kelompok 5, Teknik Informatika, STMIK Tazkia
M. Zaki Marpiansyah (241552010015) & Denvi Sekartazi Iskandar (241552010020)

Satu sistem microservices utuh untuk kasus **bank syariah**: frontend, 5 layanan backend Go
(masing-masing dengan database PostgreSQL sendiri), komunikasi REST antarlayanan, alur
event-driven lewat NATS, log terstruktur dengan trace id, dan audit trail append-only.

Sistem ini juga menjadi sumber data UTS Data Engineering kelompok yang sama.

## Arsitektur

```mermaid
flowchart LR
    U[Pengguna / Browser] -->|HTTP + X-Request-Id| GW[Gateway nginx :8088]
    GW --> FE[Frontend Next.js :3000]
    GW -->|/api/nasabah| NS[Layanan Nasabah :8101]
    GW -->|/api/rekening| RK[Layanan Rekening :8102]
    GW -->|/api/transaksi| TX[Layanan Transaksi :8103]
    GW -->|/api/notifikasi| NF[Layanan Notifikasi :8104]
    GW -->|/api/audit| AU[Layanan Audit :8105]

    NS --- DB1[(PostgreSQL nasabah)]
    RK --- DB2[(PostgreSQL rekening)]
    TX --- DB3[(PostgreSQL transaksi)]
    NF --- DB4[(PostgreSQL notifikasi)]
    AU --- DB5[(PostgreSQL audit)]

    RK -->|GET nasabah, timeout+retry| NS
    TX -->|GET/debit/kredit, timeout| RK
    TX -->|event transfer.completed| NATS{{NATS}}
    NATS --> NF
    NATS --> AU
    NS & RK & TX & NF -->|event audit.events| NATS
```

| Layanan | Port | Database | Tanggung jawab |
|---|---|---|---|
| nasabah | 8101 | PostgreSQL `nasabah` | CRUD nasabah, validasi NIK/email/HP/umur |
| rekening | 8102 | PostgreSQL `rekening` | Buka rekening, setor, debit, kredit, cek saldo |
| transaksi | 8103 | PostgreSQL `transaksi` | Transfer, idempotency key, kompensasi, event |
| notifikasi | 8104 | PostgreSQL `notifikasi` | Konsumen event `transfer.completed` |
| audit | 8105 | PostgreSQL `audit` | Audit trail append-only, login, filter trace |
| frontend | 3000 | - | Next.js (App Router), UI teller |
| gateway | 8088 | - | nginx: routing `/api/*` dan frontend |

## Menjalankan

### Satu mesin (demo cepat)

```bash
cd deploy
docker compose up -d --build
```

Buka http://localhost:8088 .

### Tiga node komputer (sesuai syarat tugas)

Pembagian node:

| Node | Isi |
|---|---|
| Node 1 | gateway, frontend, layanan nasabah + rekening, NATS, 2 database |
| Node 2 | layanan transaksi + notifikasi, 2 database |
| Node 3 | layanan audit, 1 database |

Di **setiap** node:

```bash
cp deploy/nodeN/.env.example deploy/nodeN/.env   # isi IP LAN tiap node
cd deploy/nodeN
docker compose up -d --build
```

Ketiga mesin harus satu jaringan LAN dan saling bisa `ping`. Pastikan port
8088 (node 1), 8101-8105, dan 4222 terbuka di firewall. Aplikasi diakses dari
browser ke `http://<IP-NODE1>:8088`.

## Alur bisnis demo

1. **Login** sebagai teller (tercatat di audit: actor, waktu, sumber IP).
2. **Nasabah** - daftarkan nasabah.
3. **Rekening** - buka rekening nasabah tersebut (layanan rekening memanggil layanan nasabah).
4. **Rekening** - setor dana awal.
5. **Transfer** - transfer antarrekenaing dengan Idempotency-Key.
6. Event `transfer.completed` diterbitkan; **Notifikasi** bereaksi membuat pesan.
7. **Audit Trail** - filter dengan Request ID transaksi tadi untuk melihat seluruh jejaknya.

## Traceability

Setiap permintaan membawa `X-Request-Id` dari frontend. Header diteruskan oleh gateway,
oleh semua panggilan antarlayanan (`platform.CallJSON`), dan ikut di dalam event NATS
(`request_id`). Semua layanan mencetak satu baris log JSON per permintaan:

```json
{"time":"...","level":"INFO","msg":"http_request","service":"transaksi","request_id":"...","actor":"Zaki","method":"POST","path":"/api/transaksi/transfer","status":201,"duration_ms":42.1,"remote_addr":"..."}
```

Jejak satu transaksi:

```bash
# Linux/macOS
docker compose logs nasabah rekening transaksi notifikasi audit | grep <REQUEST_ID>
# Windows PowerShell
docker compose logs nasabah rekening transaksi notifikasi audit | Select-String <REQUEST_ID>
```

Panduan lengkap: [docs/demo-trace.md](docs/demo-trace.md).

## Audit Trail

Setiap aksi penting (login, perubahan data, transaksi uang, aksi admin) dikirim ke layanan
audit lewat NATS dan disimpan terpisah dari log teknis: **siapa, kapan, dari mana, aksi,
entitas, data sebelum-sesudah, hasil**.

Append-only dijaga dua lapis:

1. Trigger PostgreSQL `trg_audit_append_only` menolak `UPDATE`/`DELETE`.
2. Role aplikasi `bank_app` hanya diberi `INSERT`/`SELECT`.

Coba buktikan:

```bash
docker compose exec postgres-audit psql -U bank -d audit -c "UPDATE audit_log SET actor='palsu' WHERE id=1;"
# ERROR: audit_log bersifat append-only
```

## Ketahanan & kualitas kode

- **Timeout** di setiap panggilan jaringan: `http.Client{Timeout: 3s}`, DB ping 2-5 detik, NATS 5 detik, HTTP server `ReadHeaderTimeout`.
- **Retry hanya untuk operasi idempoten** (GET): 3 percobaan, backoff 100/200/400 ms. Debit/kredit tidak di-retry.
- **`/healthz`** di setiap layanan (cek database + NATS).
- **Idempotency-Key** pada transfer: pengiriman ulang mengembalikan respons lama (`Idempotent-Replay: true`), uang tidak didebit dua kali.
- **Kompensasi**: bila kredit tujuan gagal setelah debit, dana dikembalikan ke rekening asal.
- Migrasi SQL otomatis per layanan dengan advisory lock.

## Struktur repo

```
backend/            layanan Go (cmd/<service>, internal/platform, internal/migrate/sql)
frontend/           Next.js App Router
gateway/            template nginx
deploy/             docker-compose satu mesin + node1/node2/node3
docs/               arsitektur, pembagian kerja, demo trace
```

## Catatan keterbatasan

- Autentikasi disederhanakan: nama teller dipilih di halaman login dan dipakai sebagai
  `actor`. Ini demo alur audit, bukan mekanisme keamanan penuh (JWT/OAuth tidak dipakai).
- Nomor rekening dibuat acak oleh layanan rekening; tidak ada rekonsiliasi lintas-bank.
- Skenario 3 node perlu 3 mesin/VM sungguhan; screenshot bukti diambil oleh kelompok.
