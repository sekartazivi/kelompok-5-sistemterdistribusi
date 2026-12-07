# Arsitektur Sistem

## Gaya arsitektur

Microservices dengan **database per service**. Tidak ada database bersama: setiap layanan
memiliki PostgreSQL sendiri sehingga kegagalan satu layanan tidak merusak data layanan lain.
Layanan berkomunikasi dengan:

1. **REST sinkron** untuk kebutuhan langsung (validasi nasabah saat buka rekening, debit/kredit saat transfer).
2. **Event asinkron (NATS)** untuk efek samping: penerbitan notifikasi dan audit trail.

## Daftar layanan

| Layanan | Port | Database | Endpoint utama |
|---|---|---|---|
| nasabah | 8101 | nasabah | `GET/POST /api/nasabah`, `GET/PUT/DELETE /api/nasabah/{id}` |
| rekening | 8102 | rekening | `GET/POST /api/rekening`, `GET /api/rekening/{id}`, `POST /api/rekening/{id}/{setor,debit,kredit}` |
| transaksi | 8103 | transaksi | `GET /api/transaksi`, `POST /api/transaksi/transfer`, `GET /api/transaksi/{id}` |
| notifikasi | 8104 | notifikasi | `GET /api/notifikasi` |
| audit | 8105 | audit | `GET /api/audit?request_id=`, `POST /api/audit/login` |
| frontend | 3000 | - | UI teller (Next.js) |
| gateway | 8080 | - | nginx reverse proxy |

## Alur transfer (contoh paling lengkap)

1. Frontend mengirim `POST /api/transaksi/transfer` dengan `X-Request-Id`, `X-Actor`, dan `Idempotency-Key`.
2. Gateway meneruskan ke layanan transaksi.
3. Transaksi `GET` rekening asal dan tujuan (timeout 3 detik, retry backoff maks 3x - aman karena GET).
4. Transaksi `POST` debit rekening asal (tanpa retry, bukan idempoten).
5. Transaksi `POST` kredit rekening tujuan. Bila gagal: kompensasi kredit balik ke asal dan transaksi dicatat `gagal`.
6. Transaksi menyimpan data transaksi dan kunci idempotensi.
7. Transaksi menerbitkan event `transfer.completed` ke NATS (fire and forget).
8. Notifikasi menerima event dan menyimpan pesan.
9. Semua layanan mengirim `audit.events`; layanan audit menyimpannya append-only.
10. Setiap langkah memakai trace id yang sama, sehingga dapat dilacak utuh.

## Keputusan desain penting

- **Idempotency-Key** disimpan bersama respons lama. Pengiriman ulang tidak menambah uang.
- **Audit terpisah dari log teknis**: audit berbasis database dan append-only; log teknis berbasis stdout JSON.
- **Retry hanya untuk GET** agar tidak terjadi double debit.
- **Migrasi per layanan** memakai advisory lock agar aman saat container restart bersamaan.
- **Gateway tunggal** menyederhanakan CORS: browser hanya berbicara ke origin yang sama.

## Peta node (syarat 3 komputer)

- Node 1: gateway, frontend, nasabah, rekening, NATS, 2 PostgreSQL
- Node 2: transaksi, notifikasi, 2 PostgreSQL
- Node 3: audit, 1 PostgreSQL

Layanan lintas node memakai IP LAN (bukan nama container), karena jaringan Docker bridge
tidak melintasi mesin. NATS diletakkan di node 1 dan diakses ketiga node.
