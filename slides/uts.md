---
marp: true
theme: default
paginate: true
title: UTS Sistem Terdistribusi - Kelompok 5
---

<!-- Ekspor ke PDF: VS Code + ekstensi Marp, atau `npx @marp-team/marp-cli slides/uts.md -o slides/uts.pdf` -->

# Sistem Microservices Bank Syariah dengan Traceability dan Audit Trail

**UTS Sistem Terdistribusi (MITI.504) - Kelompok 5**

M. Zaki Marpiansyah (241552010015)
Denvi Sekartazi Iskandar (241552010020)

STMIK Tazkia - Teknik Informatika

Durasi: 20 menit (15 menit materi + demo)

---

## Latar Belakang

- Bank syariah butuh sistem digital yang cepat, aman, dan **dapat diaudit**.
- Monolit sulit dikembangkan; microservices memberi modularitas dan isolasi kegagalan.
- Namun terdistribusi = banyak jaringan, banyak layanan, **sulit dilacak**.

**Masalah:**
1. Bagaimana melacak satu transaksi dari klik sampai layanan terakhir?
2. Bagaimana memastikan catatan audit tidak bisa diubah?
3. Bagaimana bersikap saat satu layanan gagal?

---

## Tujuan & Kontribusi

1. Sistem microservices bank syariah: 5 layanan backend + frontend + gateway.
2. **Traceability end-to-end** dengan trace id yang dipropagasikan ke REST dan event.
3. **Audit trail append-only** terpisah dari log teknis.
4. **Ketahanan**: timeout, retry terbatas, idempotensi, kompensasi, healthz.
5. Deployment **3 node** komputer.

---

## Studi Kasus: Bank Syariah

Alur bisnis lengkap:

1. Login teller
2. Daftar nasabah
3. Buka rekening (tabungan / wadiah / pembiayaan)
4. Setor dana
5. Transfer antarrekenaing
6. Notifikasi
7. Audit trail

---

## Arsitektur Sistem

- **Gateway nginx** - satu pintu masuk.
- **Frontend Next.js** - UI teller.
- **5 layanan Go**: nasabah, rekening, transaksi, notifikasi, audit.
- **PostgreSQL per layanan** - database per service.
- **NATS** - event bus.

`[SCREENSHOT: diagram arsitektur / halaman dashboard]`

---

## Layanan & Kepemilikan Data

| Layanan | Port | Database |
|---|---|---|
| nasabah | 8101 | PostgreSQL nasabah |
| rekening | 8102 | PostgreSQL rekening |
| transaksi | 8103 | PostgreSQL transaksi |
| notifikasi | 8104 | PostgreSQL notifikasi |
| audit | 8105 | PostgreSQL audit |

Tidak ada database bersama - referensi antarlayanan lewat API.

---

## Komunikasi: REST + Event

**Sinkron (REST):**
- rekening -> nasabah: validasi pemilik saat buka rekening
- transaksi -> rekening: baca saldo, debit, kredit

**Asinkron (NATS):**
- `transfer.completed` -> notifikasi
- `audit.events` -> audit

Setiap panggilan jaringan punya **timeout 3 detik**.

---

## Traceability

```
Frontend (X-Request-Id)
   -> Gateway
      -> Nasabah / Rekening / Transaksi
         -> event NATS (request_id di payload)
            -> Notifikasi / Audit
```

- Middleware mencatat satu baris **JSON log** per request.
- `CallJSON` menyalin `X-Request-Id` dan `X-Actor` ke layanan tujuan.
- Event membawa `request_id` yang sama.

---

## Audit Trail Append-Only

Setiap aksi penting dicatat:

**siapa, kapan, dari mana, aksi apa, data sebelum-sesudah, hasilnya**

Dijaga dua lapis:
1. Trigger PostgreSQL menolak `UPDATE`/`DELETE`.
2. Role aplikasi hanya punya `INSERT`/`SELECT`.

---

## Ketahanan

- **Timeout** di setiap panggilan jaringan.
- **Retry + backoff** hanya untuk operasi idempoten (GET).
- **Idempotency-Key** pada transfer: kirim ulang tidak mendebit dua kali.
- **Kompensasi**: kredit gagal -> dana dikembalikan.
- **/healthz** di setiap layanan.

---

## Demo 1: Alur Bisnis Lengkap

`[SCREENSHOT/LIVE: login -> nasabah -> rekening -> setor -> transfer]`

Jalankan: `scripts/demo.ps1` (Windows) atau `scripts/demo.sh` (Linux).

---

## Demo 2: Trace Satu Transaksi

`[SCREENSHOT/LIVE: grep log dengan trace id]`

```powershell
docker compose -f deploy/docker-compose.yml logs nasabah rekening transaksi notifikasi audit | Select-String <TRACE_ID>
```

Harapan: `request_id` yang sama di transaksi, rekening (GET/debit/kredit), notifikasi, audit.

---

## Demo 3: Audit Trail

`[SCREENSHOT/LIVE: halaman /audit difilter request id]`

Lalu buktikan append-only:

```bash
docker compose -f deploy/docker-compose.yml exec postgres-audit \
  psql -U bank -d audit -c "UPDATE audit_log SET actor='palsu' WHERE id=1;"
# ERROR: audit_log bersifat append-only
```

---

## Demo 4: Satu Layanan Dimatikan

`docker compose stop rekening`

Yang terjadi:
- 3 percobaan GET dengan backoff (timeout 3 detik).
- `502 REKENING_SERVICE_GAGAL`, **tidak ada debit**.
- Audit `transfer.gagal` tetap tercatat dengan trace sama.
- Layanan lain tetap sehat.
- Setelah `start`, transfer normal lagi.

---

## Deployment 3 Node

| Node | Isi |
|---|---|
| Node 1 | gateway, frontend, nasabah, rekening, NATS, 2 DB |
| Node 2 | transaksi, notifikasi, 2 DB |
| Node 3 | audit, 1 DB |

Satu perintah per node: `docker compose up -d --build`.

`[SCREENSHOT: 3 node berjalan]`

---

## Hasil Pengujian

| Skenario | Hasil |
|---|---|
| Transfer | Lulus - transaksi tersimpan, notifikasi terbit |
| Traceability | Lulus - 9 log, 5 layanan, id sama |
| Idempotensi | Lulus - transaksi yang sama |
| Audit append-only | Lulus - UPDATE/DELETE ditolak |
| Satu layanan mati | Lulus - 502 jelas, tanpa debit, audit tercatat |
| Healthz | Lulus - db/nats ok |

---

## Keterbatasan

- Autentikasi sederhana (actor belum diverifikasi token) - produksi butuh JWT/mTLS.
- NATS core at-most-once - dapat naik ke JetStream/Kafka.
- Belum ada pengukuran throughput/latensi formal.
- Bukti 3 node menyusul di laporan.

---

## Kesimpulan

- Sistem microservices bank syariah berhasil dibangun dengan database per layanan.
- Satu transaksi dapat dilacak utuh lewat trace id yang konsisten.
- Audit trail terpisah dan terbukti tidak dapat diubah.
- Kegagalan layanan ditangani terbatas dan tercatat.

**Terima kasih - siap demo & tanya jawab.**
