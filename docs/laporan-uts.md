# Laporan UTS Sistem Terdistribusi - Kelompok 5

**Judul:** Sistem Microservices Bank Syariah dengan Traceability dan Audit Trail
**Anggota:** M. Zaki Marpiansyah (241552010015), Denvi Sekartazi Iskandar (241552010020)
**Institusi:** STMIK Tazkia - Teknik Informatika
**Tanggal:** [ISI]

> Catatan: kerangka ini memakai hasil uji nyata pada satu mesin. Bagian bertanda
> `[SCREENSHOT: ...]` wajib diisi bukti dari environment 3 node sebelum dikumpulkan.

## 1. Ringkasan
Sistem bank syariah berbasis microservices: 5 layanan backend Go, frontend Next.js, gateway nginx,
NATS, dan PostgreSQL per layanan. Fitur utama: traceability end-to-end, audit trail append-only,
timeout/retry/healthz, idempotensi, dan kompensasi transfer.

## 2. Arsitektur
- Diagram: lihat `docs/arsitektur.md`.
- Pembagian layanan dan database: Tabel I README.
- Deployment: Node 1 (gateway, frontend, nasabah, rekening, NATS, 2 DB), Node 2 (transaksi, notifikasi, 2 DB),
  Node 3 (audit, 1 DB).

[SCREENSHOT: `docker compose ps` di ketiga node - semua container Up]
[SCREENSHOT: `ipconfig`/`ip a` atau hostname tiap node sebagai bukti 3 mesin berbeda]

## 3. Alur Bisnis
Login teller -> daftar nasabah -> buka rekening -> setor -> transfer -> notifikasi -> audit.

[SCREENSHOT: halaman login]
[SCREENSHOT: halaman nasabah dengan data baru]
[SCREENSHOT: halaman rekening]
[SCREENSHOT: halaman transfer setelah transfer sukses]

## 4. Traceability
Trace id dibawa dari frontend melalui gateway ke semua layanan dan event NATS.

Contoh hasil uji (trace `fd450ce0-...`): log `http_request` dari layanan transaksi, rekening (GET/Debit/Kredit),
notifikasi, dan audit membawa `request_id` yang sama.

[SCREENSHOT: hasil grep log trace (PowerShell `Select-String`)]

## 5. Audit Trail
Setiap aksi penting tercatat: actor, waktu, source IP, aksi, entitas, before/after, outcome.
Append-only dijaga trigger PostgreSQL + role `bank_app`.

[SCREENSHOT: halaman audit trail difilter request id]
[SCREENSHOT: `UPDATE`/`DELETE` audit ditolak: "ERROR: audit_log bersifat append-only"]

## 6. Uji Ketahanan
- Timeout setiap panggilan jaringan.
- Retry backoff hanya untuk GET.
- Idempotency-Key: pengiriman ulang mengembalikan transaksi yang sama.
- Satu layanan dimatikan: 502 `REKENING_SERVICE_GAGAL`, audit `transfer.gagal` tercatat, transfer pulih setelah layanan hidup.

[SCREENSHOT: transfer gagal saat layanan rekening mati]
[SCREENSHOT: audit `transfer.gagal` dengan trace id yang sama]
[SCREENSHOT: transfer sukses setelah layanan hidup kembali]

## 7. Evaluasi & Pembahasan
Isi tabel hasil uji (lihat `paper/paper-uts-sistem-terdistribusi.md`, Tabel III) dan diskusikan
keterbatasan: autentikasi sederhana, NATS at-most-once, belum ada pengukuran throughput.

## 8. Kesimpulan
[ISI: 3-5 kalimat]

## 9. Lampiran
- Tautan GitHub: https://github.com/sekartazivi/kelompok-5-sistemterdistribusi
- Petunjuk run: README.md
- Demo trace: docs/demo-trace.md
- Paper IEEE Access: paper/paper-uts-sistem-terdistribusi.md
