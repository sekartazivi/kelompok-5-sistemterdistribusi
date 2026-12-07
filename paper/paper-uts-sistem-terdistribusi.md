# Rancang Bangun Sistem Microservices Bank Syariah dengan Traceability Terdistribusi dan Audit Trail Append-Only

**M. Zaki Marpiansyah (241552010015), Denvi Sekartazi Iskandar (241552010020)**

Program Studi Teknik Informatika, STMIK Tazkia, Indonesia
Email: 241552010015.zaki@student.stmik.tazkia.ac.id, 241552010020.denvi@student.stmik.tazkia.ac.id

---

## ABSTRAK

Observability dan integritas catatan audit adalah dua syarat utama sistem perbankan digital, tetapi keduanya menjadi sulit ketika sistem dipecah menjadi banyak layanan yang masing-masing memiliki basis data sendiri. Paper ini merancang dan mengimplementasikan sistem microservices untuk kasus bank syariah yang terdiri atas lima layanan backend (nasabah, rekening, transaksi, notifikasi, dan audit), sebuah frontend Next.js, serta gateway nginx, dengan satu basis data PostgreSQL untuk setiap layanan. Setiap permintaan membawa *trace id* yang diteruskan dari frontend ke seluruh layanan dan ke dalam event NATS, sehingga satu transaksi dapat dilacak utuh. Audit trail disimpan terpisah dari log teknis dan bersifat *append-only*, dijaga oleh trigger PostgreSQL dan pembatasan hak akses peran basis data. Ketahanan sistem didukung timeout pada setiap panggilan jaringan, retry dengan backoff hanya untuk operasi idempoten, endpoint `/healthz`, serta *Idempotency-Key* dan kompensasi pada transfer. Pengujian fungsional pada lingkungan Docker menunjukkan bahwa satu transfer menghasilkan jejak yang konsisten di lima layanan, pengiriman ulang tidak mendebit dana dua kali, perubahan audit ditolak basis data, dan kegagalan satu layanan ditangani dengan pesan galat yang jelas tanpa kehilangan catatan audit. Sistem dirancang untuk berjalan terdistribusi pada tiga node komputer.

**Kata Kunci (Index Terms)** - microservices, distributed tracing, audit trail, append-only, NATS, PostgreSQL, idempotency, data consistency.

---

## I. PENDAHULUAN

Industri perbankan syariah menghadapi tekanan untuk menghadirkan layanan digital yang cepat, aman, dan dapat dipertanggungjawabkan. Arsitektur monolitik sering kali sulit dikembangkan dan dipelihara ketika jumlah fitur bertambah, sehingga banyak organisasi beralih ke arsitektur microservices yang memecah sistem menjadi layanan-layanan kecil dengan batas domain yang jelas [1], [2]. Keuntungan yang diklaim meliputi independensi deployment, skalabilitas per layanan, dan isolasi kegagalan [3], [17]. Namun, perpindahan tersebut membawa biaya: komunikasi jaringan yang lebih banyak, konsistensi data lintas layanan yang lebih rumit [5], serta observability yang jauh lebih menantang.

Dua kebutuhan yang menjadi fokus paper ini adalah (1) **traceability**, yaitu kemampuan melacak satu transaksi dari klik pengguna di frontend sampai layanan terakhir yang terlibat, dan (2) **audit trail**, yaitu catatan aksi penting yang tidak dapat diubah atau dihapus oleh pengguna aplikasi. Keduanya berbeda sifat: traceability dipakai untuk debugging dan operasi, sedangkan audit trail dipakai untuk kepatuhan dan investigasi. Pada sistem yang terdistribusi, tanpa mekanisme khusus, kedua hal itu mudah hilang di tengah banyaknya log dan layanan.

Paper ini memberikan kontribusi sebagai berikut:

1. Desain dan implementasi sistem microservices untuk kasus bank syariah dengan lima layanan backend, masing-masing dengan basis data PostgreSQL sendiri, frontend Next.js, dan gateway nginx.
2. Mekanisme *traceability* end-to-end: `X-Request-Id` dipropagasikan secara eksplisit pada panggilan REST antarlayanan dan dibawa di dalam payload event NATS, dengan log terstruktur JSON di setiap layanan.
3. Audit trail *append-only* yang terpisah dari log teknis, mencatat siapa, kapan, dari mana, aksi apa, data sebelum-sesudah, dan hasilnya, serta dijaga dua lapis (trigger basis data dan hak akses peran).
4. Ketahanan operasional: timeout, retry terbatas untuk operasi idempoten, idempotency key, kompensasi, dan health check.
5. Evaluasi fungsional yang menunjukkan jejak transaksi utuh, pencegahan double debit, penolakan perubahan audit, dan perilaku saat satu layanan dimatikan.

Sisa paper disusun sebagai berikut. Bagian II membahas tinjauan pustaka. Bagian III memaparkan desain sistem. Bagian IV menjelaskan implementasi. Bagian V menyajikan hasil dan evaluasi, dan Bagian VI memberikan kesimpulan.

---

## II. TINJAUAN PUSTAKA

### A. Arsitektur Microservices

Microservices adalah gaya arsitektur yang membentuk aplikasi sebagai kumpulan layanan kecil yang berjalan pada prosesnya sendiri dan berkomunikasi melalui mekanisme ringan [1]. Newman menekankan pentingnya batas layanan berdasarkan domain bisnis dan kepemilikan data per layanan [2]. Dragoni dkk. merangkum evolusi konsep ini serta tantangan konsistensi dan operasional yang menyertainya [3]. Tinjauan literatur menunjukkan bahwa manfaat microservices sering datang bersama "pain" pada deployment, monitoring, dan konsistensi data [16]. Karena itu, pola pendukung seperti database per service, API gateway, dan observability menjadi bagian penting dari desain [4].

### B. Komunikasi Event-Driven

Selain REST, komunikasi asinkron melalui message broker banyak dipakai untuk memutus ketergantungan langsung antarlayanan. Kafka adalah sistem log terdistribusi yang populer untuk keperluan ini [6]. NATS menawarkan model publish-subscribe yang ringan dengan latensi rendah dan sederhana dioperasikan [7], sehingga cocok untuk lingkungan terbatas sumber daya seperti UTS ini. Pada pola *fire and forget*, penerbit tidak menunggu konsumen; konsekuensinya event dapat hilang bila konsumen sedang mati, sehingga perlu dipertimbangkan kebutuhan replikasi atau durable consumer [6], [7].

### C. Distributed Tracing

Trace context standar mendefinisikan bagaimana identitas trace dibawa antar layanan melalui header HTTP [8]. OpenTelemetry menyediakan spesifikasi dan tooling untuk tracing, metrics, dan logs [9]. Implementasi penuh biasanya melibatkan span, propagasi konteks, dan backend seperti Jaeger atau Tempo. Pada karya ini, prinsip dasarnya diterapkan secara ringan: satu request id per transaksi yang dipropagasikan manual dan dicatat di semua log, cukup untuk membuktikan end-to-end traceability tanpa menambah kompleksitas infrastruktur.

### D. Konsistensi, Saga, dan Idempotensi

Pada sistem terdistribusi, transaksi atomik lintas layanan tidak tersedia secara langsung. Pola saga memecah transaksi global menjadi langkah lokal yang dapat dikompensasi [10]. Idempotensi memastikan operasi yang diulang tidak mengubah hasil, yang penting ketika jaringan tidak dapat diandalkan [11]. Kombinasi kunci idempotensi, retry terbatas, dan kompensasi adalah praktik yang lazim pada sistem pembayaran [4].

### E. Audit Trail dan Basis Data

Audit trail membutuhkan jaminan integritas: data tidak boleh diubah setelah ditulis. PostgreSQL menyediakan trigger dan sistem hak akses peran yang dapat digunakan untuk menegakkan aturan ini di tingkat basis data, bukan hanya di kode aplikasi [12].

---

## III. DESAIN SISTEM

### A. Studi Kasus

Sistem mengambil kasus bank syariah dengan alur bisnis: pendaftaran nasabah, pembukaan rekening (tabungan, wadiah, pembiayaan), setoran, penarikan, transfer antarrekenaing, notifikasi, dan audit. Alur ini dipilih karena mencakup operasi baca-tulis, operasi uang, dan aksi administratif yang semuanya relevan untuk pengujian traceability dan audit.

### B. Dekomposisi Layanan dan Kepemilikan Data

Sistem terdiri atas lima layanan backend dan dua komponen presentasi (Tabel I). Setiap layanan memiliki basis data PostgreSQL sendiri; tidak ada basis data bersama. Referensi antarlayanan (misalnya `nasabah_id` pada rekening) adalah referensi logis yang divalidasi melalui pemanggilan API, bukan foreign key lintas basis data.

**TABEL I. Layanan, port, dan tanggung jawab**

| Layanan | Port | Basis data | Tanggung jawab |
|---|---|---|---|
| nasabah | 8101 | PostgreSQL `nasabah` | CRUD nasabah, validasi NIK/email/HP/umur |
| rekening | 8102 | PostgreSQL `rekening` | Buka rekening, setor, debit, kredit |
| transaksi | 8103 | PostgreSQL `transaksi` | Transfer, idempotensi, kompensasi, event |
| notifikasi | 8104 | PostgreSQL `notifikasi` | Konsumen event `transfer.completed` |
| audit | 8105 | PostgreSQL `audit` | Audit trail append-only, login, filter trace |
| frontend | 3000 | - | UI teller Next.js |
| gateway | 8088 | - | nginx reverse proxy |

### C. Model Komunikasi

Komunikasi sinkron dipakai saat hasil dibutuhkan segera: rekening memanggil nasabah untuk memvalidasi pemilik saat pembukaan rekening, dan transaksi memanggil rekening untuk membaca saldo, debit, serta kredit. Komunikasi asinkron dipakai untuk efek samping: setelah transfer tersimpan, layanan transaksi menerbitkan `transfer.completed`; layanan notifikasi bereaksi membuat pesan. Semua layanan juga menerbitkan `audit.events` ke layanan audit.

**Gambar 1.** Arsitektur sistem. `[ISI: diagram arsitektur - gunakan docs/arsitektur.md atau screenshot mermaid]`

### D. Desain Traceability

Setiap permintaan dari frontend membawa header `X-Request-Id` (UUID) dan `X-Actor`. Gateway meneruskan header tersebut. Di dalam layanan, middleware:

1. membaca `X-Request-Id` atau membuat id baru bila tidak ada;
2. menyimpan id dan actor pada `context.Context`;
3. mencatat satu baris log JSON per permintaan berisi service, request_id, actor, method, path, status, durasi, dan alamat asal.

Panggilan antarlayanan (`CallJSON`) menyalin `X-Request-Id` dan `X-Actor` ke permintaan keluar. Event NATS membawa `request_id` di dalam payload-nya, sehingga konsumen seperti notifikasi dan audit mencatat id yang sama. Dengan demikian satu id menyatukan log teknis lintas layanan.

### E. Audit Trail Append-Only

Audit trail menyimpan: `request_id`, `service`, `actor`, `source_ip` ("dari mana"), `action`, `entity`, `entity_id`, `before`, `after`, `outcome`, dan `created_at`. Event audit dikirim melalui NATS dan disimpan oleh layanan audit ke basis data terpisah.

Integritas ditegakkan dua lapis:

1. **Trigger** `trg_audit_append_only` menolak `UPDATE` dan `DELETE` pada tabel `audit_log` dengan `RAISE EXCEPTION`.
2. **Hak akses peran**: peran aplikasi `bank_app` hanya diberi `SELECT` dan `INSERT`; hak `UPDATE`, `DELETE`, dan `TRUNCATE` dicabut.

Dengan cara ini, bahkan kesalahan kode aplikasi tidak dapat mengubah catatan yang sudah ada [12].

### F. Ketahanan

- **Timeout**: klien HTTP 3 detik, ping basis data 2 detik, koneksi NATS 5 detik, `ReadHeaderTimeout` server 5 detik.
- **Retry**: hanya untuk operasi idempoten (GET), maksimum tiga percobaan dengan backoff 100/200/400 ms. Debit dan kredit tidak di-retry.
- **Idempotency-Key**: transfer dengan kunci sama mengembalikan respons lama, bukan mendebit ulang.
- **Kompensasi**: bila kredit ke rekening tujuan gagal setelah debit, dana dikembalikan ke rekening asal dan transaksi dicatat gagal.
- **Health check**: `/healthz` di setiap layanan memeriksa basis data dan konektivitas NATS.

### G. Topologi Deployment Tiga Node

Sistem dirancang agar berjalan pada tiga mesin berbeda: Node 1 (gateway, frontend, nasabah, rekening, NATS, dua basis data), Node 2 (transaksi, notifikasi, dua basis data), dan Node 3 (audit, satu basis data). Karena jaringan Docker bridge tidak melintasi mesin, alamat antarnode menggunakan IP LAN yang diatur melalui environment variable, sedangkan NATS diletakkan di Node 1 dan diakses semua node.

**Gambar 2.** Topologi tiga node. `[ISI: diagram/screenshot tiga mesin - wajib diambil saat menjalankan]`

---

## IV. IMPLEMENTASI

### A. Teknologi

Backend ditulis dalam Go [13] dengan `database/sql` dan driver `pgx`, serta klien NATS resmi [7]. Frontend menggunakan Next.js App Router [14]. Basis data PostgreSQL 16 [12]. Orkestrasi container menggunakan Docker Compose [15], gateway nginx, dan message broker NATS 2.x [7].

### B. Kontrak Event

**TABEL II. Kontrak event utama**

| Subject | Produsen | Konsumen | Muatan penting |
|---|---|---|---|
| `transfer.completed` | transaksi | notifikasi | transaksi_id, rekening asal/tujuan, jumlah, request_id, waktu |
| `audit.events` | nasabah, rekening, transaksi | audit | request_id, service, actor, source_ip, action, entity, before, after, outcome |

### C. Frontend

Frontend menyediakan halaman dashboard, login teller, nasabah, rekening, transfer, notifikasi, dan audit trail. Setiap aksi menghasilkan request id baru yang ditampilkan ke pengguna, sehingga pengguna dapat menyalinnya dan memfilter audit trail. Halaman transfer juga menampilkan kunci idempotensi dan menyediakan tombol "kirim ulang dengan kunci sama" untuk demonstrasi.

**Gambar 3.** Halaman transfer. `[SCREENSHOT: frontend - wajib diambil]`

### D. Migrasi dan Operasional

Setiap layanan menjalankan migrasi SQL tertanam saat start, dilindungi advisory lock agar aman ketika beberapa container restart bersamaan. Konfigurasi 3 node disediakan sebagai tiga berkas compose terpisah (`deploy/node1`, `node2`, `node3`).

---

## V. HASIL DAN EVALUASI

### A. Lingkungan Pengujian

Pengujian fungsional dilakukan pada satu mesin Windows 11 dengan Docker Desktop, Go 1.26, Node.js 24, dan PostgreSQL 16. Konfigurasi tiga node disiapkan dan didokumentasikan, tetapi pengambilan bukti lintas tiga mesin dilakukan terpisah. Seluruh pengukuran di bawah berasal dari eksekusi nyata skrip demo.

### B. Skenario Fungsional

**TABEL III. Hasil pengujian fungsional**

| Skenario | Harapan | Hasil |
|---|---|---|
| Transfer antarrekenaing | Transfer tersimpan, event terbit, notifikasi dibuat | Lulus: transaksi #1, notifikasi "Transfer #1 berhasil..." |
| Traceability | Trace id yang sama di semua layanan | Lulus: 9 baris log dari 5 layanan membawa `request_id` yang sama |
| Idempotensi | Kirim ulang kunci sama tidak mendebit ulang | Lulus: mengembalikan transaksi #1 yang sama |
| Audit append-only | UPDATE dan DELETE ditolak | Lulus: `ERROR: audit_log bersifat append-only` |
| Satu layanan mati | Galat jelas, tanpa debit, audit gagal tetap tercatat | Lulus: HTTP 502 `REKENING_SERVICE_GAGAL` setelah retry (8,46 detik), audit `transfer.gagal` tercatat |
| Pemulihan | Transfer normal lagi tanpa restart layanan lain | Lulus: transaksi #2 sukses |
| Health check | Semua layanan melaporkan db/nats ok | Lulus: 5 layanan `{"db":"ok","nats":"ok"}` |

### C. Traceability Satu Transaksi

Satu transfer dengan trace `fd450ce0-3df8-4173-971b-e93b1fa82507` menghasilkan baris log berikut (dipangkas):

```json
{"service":"rekening","request_id":"fd450...","actor":"Zaki","method":"GET","path":"/api/rekening/1","status":200}
{"service":"rekening","request_id":"fd450...","actor":"Zaki","method":"POST","path":"/api/rekening/1/debit","status":200}
{"service":"rekening","request_id":"fd450...","actor":"Zaki","method":"POST","path":"/api/rekening/2/kredit","status":200}
{"service":"transaksi","request_id":"fd450...","actor":"Zaki","method":"POST","path":"/api/transaksi/transfer","status":201}
{"service":"notifikasi","request_id":"fd450...","msg":"notifikasi dibuat","transaksi_id":1}
```

Pada audit trail, trace yang sama muncul pada tiga aksi: `rekening.debit`, `rekening.kredit`, dan `transfer.sukses`.

**Gambar 4.** Log trace satu transaksi. `[SCREENSHOT: docker compose logs | grep <trace>]`

### D. Audit Trail dan Append-Only

Percobaan `UPDATE audit_log SET actor='palsu' WHERE id=1` dan `DELETE FROM audit_log WHERE id=1` keduanya ditolak dengan pesan trigger. Audit juga mencatat login teller beserta source IP, sehingga aksi "masuk" pun dapat dipertanggungjawabkan.

**Gambar 5.** Halaman audit trail dengan filter request id. `[SCREENSHOT]`

### E. Uji Kegagalan Layanan

Ketika container rekening dihentikan, transfer berikutnya:

1. melakukan tiga percobaan GET dengan backoff (retry hanya untuk operasi idempoten);
2. berhenti dengan `502 REKENING_SERVICE_GAGAL` - tidak ada dana yang didebit karena kegagalan terjadi sebelum mutasi;
3. tetap menghasilkan entri audit `transfer.gagal` dengan trace id yang sama;
4. layanan lain tetap sehat (`/healthz` nasabah dan audit tetap ok).

Setelah rekening dinyalakan kembali, transfer berikutnya berhasil tanpa intervensi.

**Gambar 6.** Uji satu layanan dimatikan. `[SCREENSHOT]`

### F. Diskusi dan Keterbatasan

Hasil di atas menunjukkan bahwa kombinasi trace id eksplisit, event berisi trace, dan audit append-only dapat diimplementasikan dengan stack sederhana. Beberapa keterbatasan perlu dicatat. Pertama, autentikasi disederhanakan: actor dipilih di frontend dan belum diverifikasi dengan token, sehingga ini bukan batas keamanan yang sesungguhnya; produksi memerlukan JWT/OAuth dan mTLS. Kedua, NATS core bersifat at-most-once sehingga event dapat hilang bila konsumen mati; JetStream atau Kafka dapat dipertimbangkan [6], [7]. Ketiga, evaluasi kinerja (latensi, throughput) belum dilakukan secara terukur; pengukuran durasi retry sangat bergantung pada lingkungan. Keempat, bukti 3 node harus dilengkapi dengan screenshot dari tiga mesin pada laporan akhir.

---

## VI. KESIMPULAN

Paper ini memaparkan rancang bangun sistem microservices bank syariah dengan lima layanan backend dan basis data terpisah per layanan, dilengkapi traceability end-to-end dan audit trail append-only. Pengujian fungsional memperlihatkan bahwa satu transaksi dapat dilacak di seluruh layanan, operasi transfer aman terhadap pengiriman ulang, catatan audit tidak dapat diubah dari aplikasi maupun SQL langsung, dan kegagalan satu layanan ditangani secara terbatas dengan timeout serta retry hanya pada operasi idempoten. Sistem juga menyediakan konfigurasi deployment tiga node. Pengembangan berikutnya mencakup autentikasi terverifikasi (JWT/mTLS), penggunaan JetStream/Kafka, OpenTelemetry dengan Jaeger/Tempo, serta pengukuran kinerja yang lebih ketat.

---

## REFERENSI

[1] M. Fowler and J. Lewis, "Microservices," martinfowler.com, Mar. 2014. [Online]. Available: https://martinfowler.com/articles/microservices.html

[2] S. Newman, *Building Microservices: Designing Fine-Grained Systems*, 2nd ed. Sebastopol, CA, USA: O'Reilly Media, 2021.

[3] N. Dragoni *et al.*, "Microservices: Yesterday, today, and tomorrow," in *Present and Ulterior Software Engineering*, M. Mazzara and B. Meyer, Eds. Cham, Switzerland: Springer, 2017, pp. 195-216.

[4] C. Richardson, *Microservices Patterns: With Examples in Java*. Shelter Island, NY, USA: Manning, 2018.

[5] M. Kleppmann, *Designing Data-Intensive Applications*. Sebastopol, CA, USA: O'Reilly Media, 2017.

[6] J. Kreps, N. Narkhede, and J. Rao, "Kafka: A distributed messaging system for log processing," in *Proc. NetDB Workshop*, Athens, Greece, 2011.

[7] NATS Authors, "NATS documentation," Synadia. [Online]. Available: https://docs.nats.io

[8] W3C, "Trace Context," W3C Recommendation, Nov. 2021. [Online]. Available: https://www.w3.org/TR/trace-context/

[9] OpenTelemetry Authors, "OpenTelemetry documentation." [Online]. Available: https://opentelemetry.io/docs/

[10] H. Garcia-Molina and K. Salem, "Sagas," in *Proc. ACM SIGMOD Int. Conf. Management of Data*, 1987, pp. 249-259.

[11] P. Helland, "Idempotence is not a medical condition," *Communications of the ACM*, vol. 55, no. 5, pp. 56-65, 2012.

[12] PostgreSQL Global Development Group, "PostgreSQL 16 documentation." [Online]. Available: https://www.postgresql.org/docs/16/

[13] The Go Authors, "The Go programming language documentation." [Online]. Available: https://go.dev/doc/

[14] Vercel, "Next.js documentation." [Online]. Available: https://nextjs.org/docs

[15] Docker Inc., "Docker documentation." [Online]. Available: https://docs.docker.com/

[16] J. Soldani, D. A. Tamburri, and W.-J. van den Heuvel, "The pains and gains of microservices: A systematic grey literature review," *Journal of Systems and Software*, vol. 146, pp. 215-232, 2018.

[17] A. Balalaie, A. Heydarnoori, and P. Jamshidi, "Microservices architecture enables DevOps: Migration to a cloud-native architecture," *IEEE Software*, vol. 33, no. 3, pp. 42-52, 2016.
