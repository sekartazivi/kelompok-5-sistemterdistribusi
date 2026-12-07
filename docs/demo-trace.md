# Demo Traceability & Audit Trail

Panduan membuktikan satu transaksi dapat dilacak utuh dan tercatat di audit trail.
Asumsi: sistem berjalan di satu mesin, gateway di `http://localhost:8088`.

## 1. Jalankan skenario demo

PowerShell (Windows):

```powershell
.\scripts\demo.ps1
```

Bash (Linux/macOS):

```bash
./scripts/demo.sh
```

Skrip membuat 2 nasabah, 2 rekening, setor dana, lalu **satu transfer** dengan
`X-Request-Id` tetap. Di akhir skrip dicetak daftar audit untuk trace tersebut.

## 2. Lihat log teknis dengan trace id yang sama

Trace id transfer dicetak skrip (contoh `d4f1...`). Semua layanan mencetak JSON ke stdout:

```powershell
# Windows
docker compose -f deploy/docker-compose.yml logs nasabah rekening transaksi notifikasi audit | Select-String "<TRACE_ID>"
```

```bash
# Linux/macOS
docker compose -f deploy/docker-compose.yml logs nasabah rekening transaksi notifikasi audit | grep "<TRACE_ID>"
```

Harapan hasil: baris `http_request` dari layanan transaksi (`POST /api/transaksi/transfer`),
layanan rekening (GET/Debit/Kredit), layanan notifikasi (`notifikasi dibuat`), dan audit
(`audit tersimpan`) semuanya membawa `request_id` yang sama.

## 3. Lihat audit trail di UI

Buka `http://localhost:8088/audit?request_id=<TRACE_ID>` atau isi kolom filter di halaman
Audit Trail. Setiap baris memuat actor, sumber, aksi, entitas, hasil, serta JSON sebelum/sesudah.

Contoh baris untuk satu transfer sukses:

| service | action | entity | outcome |
|---|---|---|---|
| transaksi | transfer.sukses | transaksi #7 | sukses |
| rekening | rekening.debit | rekening #1 | sukses |
| rekening | rekening.kredit | rekening #2 | sukses |

## 4. Bukti append-only

```bash
docker compose -f deploy/docker-compose.yml exec postgres-audit \
  psql -U bank -d audit -c "UPDATE audit_log SET actor='palsu' WHERE id=1;"
```

Hasil: `ERROR: audit_log bersifat append-only` (trigger menolak). `DELETE` juga ditolak.

## 5. Uji satu layanan dimatikan

```bash
docker compose -f deploy/docker-compose.yml stop rekening
```

Lalu coba transfer dari UI. Yang terjadi:

- Layanan transaksi mencoba `GET` rekening: 3 percobaan dengan backoff (100/200/400 ms), masing-masing timeout 3 detik.
- Transfer ditolak dengan `502 REKENING_SERVICE_GAGAL`; tidak ada debit yang terjadi (gagal sebelum mutasi).
- Event audit `transfer.gagal` tetap tercatat dengan trace id yang sama.
- Layanan lain tetap hidup: `/healthz` nasabah, transaksi, notifikasi, audit masih `ok`.

```bash
docker compose -f deploy/docker-compose.yml start rekening
```

Setelah rekening hidup kembali, transfer berhasil lagi tanpa restart layanan lain.
