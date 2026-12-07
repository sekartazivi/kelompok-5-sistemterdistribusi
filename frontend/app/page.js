"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api, getActor, getLastRequestId, rupiah } from "../lib/api";

export default function Dashboard() {
  const [stats, setStats] = useState({ nasabah: "-", rekening: "-", transaksi: "-", notifikasi: "-", audit: "-", totalTransfer: 0 });
  const [error, setError] = useState("");
  const lastReq = typeof window !== "undefined" ? getLastRequestId() : "";

  useEffect(() => {
    async function load() {
      try {
        const [n, r, t, no, a] = await Promise.all([
          api("/nasabah?limit=1"),
          api("/rekening"),
          api("/transaksi?limit=100"),
          api("/notifikasi?limit=100"),
          api("/audit?limit=200"),
        ]);
        setStats({
          nasabah: n.data?.total ?? 0,
          rekening: r.data?.items?.length ?? 0,
          transaksi: t.data?.items?.length ?? 0,
          notifikasi: no.data?.items?.length ?? 0,
          audit: a.data?.items?.length ?? 0,
          totalTransfer: (t.data?.items || []).filter((x) => x.status === "sukses").reduce((s, x) => s + x.jumlah, 0),
        });
      } catch (e) {
        setError("Sebagian layanan belum dapat dihubungi: " + e.message);
      }
    }
    load();
  }, []);

  return (
    <>
      <h1>Dashboard Bank Syariah Sejahtera</h1>
      <p className="sub">
        Demo sistem microservices untuk UTS Sistem Terdistribusi: 5 layanan backend Go (nasabah, rekening,
        transaksi, notifikasi, audit), masing-masing dengan database PostgreSQL sendiri, komunikasi REST
        antarlayanan dan event-driven lewat NATS. Setiap aksi membawa <b>trace id</b> yang sama dari frontend
        sampai layanan terakhir.
      </p>

      {error && <div className="notice err">{error}</div>}

      <div className="grid">
        <div className="card">
          <h3>Nasabah</h3>
          <div className="stat">{stats.nasabah}</div>
          <p>Data nasabah bank syariah.</p>
        </div>
        <div className="card">
          <h3>Rekening</h3>
          <div className="stat">{stats.rekening}</div>
          <p>Rekening tabungan, wadiah, pembiayaan.</p>
        </div>
        <div className="card">
          <h3>Transfer</h3>
          <div className="stat">{stats.transaksi}</div>
          <p>Total nilai transfer sukses: {rupiah(stats.totalTransfer)}.</p>
        </div>
        <div className="card">
          <h3>Notifikasi</h3>
          <div className="stat">{stats.notifikasi}</div>
          <p>Reaksi event <span className="mono">transfer.completed</span>.</p>
        </div>
        <div className="card">
          <h3>Audit Trail</h3>
          <div className="stat">{stats.audit}</div>
          <p>Catatan aksi penting, append-only.</p>
        </div>
      </div>

      <div className="row" style={{ marginTop: 18 }}>
        <div className="card col">
          <h2>Alur bisnis yang didemokan</h2>
          <p style={{ color: "var(--muted)", fontSize: 13, lineHeight: 1.7 }}>
            Teller login &rarr; daftarkan nasabah &rarr; buka rekening &rarr; setor dana &rarr; transfer antarrekenaing
            &rarr; event <span className="mono">transfer.completed</span> diterbitkan &rarr; layanan notifikasi
            bereaksi &rarr; seluruh aksi tercatat di audit trail dengan trace id yang sama.
          </p>
          <div className="flow">
            <span className="chip">Frontend</span>&rarr;
            <span className="chip">Gateway</span>&rarr;
            <span className="chip">Nasabah</span>&rarr;
            <span className="chip">Rekening</span>&rarr;
            <span className="chip">Transaksi</span>&rarr;
            <span className="chip">NATS</span>&rarr;
            <span className="chip">Notifikasi</span>+
            <span className="chip">Audit</span>
          </div>
        </div>
        <div className="card col">
          <h2>Mulai cepat</h2>
          <p style={{ color: "var(--muted)", fontSize: 13, lineHeight: 1.8 }}>
            1. <Link href="/login">Masuk sebagai teller</Link> (nama tercatat di audit).<br />
            2. Daftarkan <Link href="/nasabah">nasabah</Link> baru.<br />
            3. Buka <Link href="/rekening">rekening</Link> untuk nasabah tersebut.<br />
            4. Lakukan <Link href="/transfer">transfer</Link> antarrekenaing.<br />
            5. Lihat <Link href="/notifikasi">notifikasi</Link> dan <Link href="/audit">audit trail</Link> dari
            transaksi yang sama.
          </p>
          <p style={{ fontSize: 12, marginTop: 12 }}>
            Aktor sekarang: <b>{getActor()}</b>
            {lastReq && (
              <>
                <br />
                Request terakhir: <span className="req">{lastReq}</span>
              </>
            )}
          </p>
        </div>
      </div>
    </>
  );
}
