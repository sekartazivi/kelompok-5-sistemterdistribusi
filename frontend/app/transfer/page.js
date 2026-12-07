"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import RequestId from "../../components/RequestId";
import { api, newRequestId, rupiah, tanggal } from "../../lib/api";

export default function TransferPage() {
  const [rekening, setRekening] = useState([]);
  const [transaksi, setTransaksi] = useState([]);
  const [form, setForm] = useState({ dari_rekening_id: "", ke_rekening_id: "", jumlah: 50000, keterangan: "" });
  const [kunci, setKunci] = useState("");
  const [hasil, setHasil] = useState(null);
  const [reqId, setReqId] = useState("");
  const [pesan, setPesan] = useState(null);
  const [loading, setLoading] = useState(false);

  const load = useCallback(async () => {
    const [r, t] = await Promise.all([api("/rekening"), api("/transaksi?limit=15")]);
    if (r.ok) setRekening(r.data.items || []);
    if (t.ok) setTransaksi(t.data.items || []);
  }, []);

  useEffect(() => {
    setKunci(newRequestId());
    load();
  }, [load]);

  function transferBaru() {
    setKunci(newRequestId());
    setHasil(null);
    setPesan(null);
    setForm({ dari_rekening_id: "", ke_rekening_id: "", jumlah: 50000, keterangan: "" });
  }

  async function kirim(e) {
    if (e) e.preventDefault();
    setLoading(true);
    setPesan(null);
    const res = await api("/transaksi/transfer", {
      method: "POST",
      headers: { "Idempotency-Key": kunci },
      body: {
        dari_rekening_id: Number(form.dari_rekening_id),
        ke_rekening_id: Number(form.ke_rekening_id),
        jumlah: Number(form.jumlah),
        keterangan: form.keterangan,
      },
    });
    setLoading(false);
    setReqId(res.requestId);
    setHasil(res);
    if (!res.ok) {
      setPesan({ jenis: "err", teks: res.data?.error?.message || "Transfer gagal" });
      return;
    }
    setPesan({
      jenis: "ok",
      teks: res.replay
        ? "Kunci idempotensi sama: respons lama dikembalikan, uang TIDAK didebit dua kali."
        : `Transfer #${res.data.transaksi.id} berhasil.`,
    });
    load();
  }

  const nomor = (id) => rekening.find((r) => r.id === id)?.nomor || `#${id}`;

  return (
    <>
      <h1>Transfer Antarrekenaing</h1>
      <p className="sub">
        Layanan transaksi (port 8103) mendebit rekening asal, mengkredit rekening tujuan (dengan kompensasi bila
        gagal), menyimpan transaksi, lalu menerbitkan event <span className="mono">transfer.completed</span> ke NATS.
        Idempotency-Key mencegah transfer ganda saat tombol dikirim dua kali.
      </p>

      <div className="row">
        <div className="card col" style={{ flex: "1 1 420px" }}>
          <h2>Transfer baru</h2>
          <form onSubmit={kirim}>
            <label>Rekening asal</label>
            <select value={form.dari_rekening_id} onChange={(e) => setForm({ ...form, dari_rekening_id: e.target.value })} required>
              <option value="">- pilih rekening -</option>
              {rekening.map((r) => (
                <option key={r.id} value={r.id}>
                  {r.nomor} (saldo {rupiah(r.saldo)})
                </option>
              ))}
            </select>
            <label>Rekening tujuan</label>
            <select value={form.ke_rekening_id} onChange={(e) => setForm({ ...form, ke_rekening_id: e.target.value })} required>
              <option value="">- pilih rekening -</option>
              {rekening.map((r) => (
                <option key={r.id} value={r.id}>
                  {r.nomor} (saldo {rupiah(r.saldo)})
                </option>
              ))}
            </select>
            <div className="pairs">
              <div>
                <label>Jumlah</label>
                <input type="number" min="1" value={form.jumlah} onChange={(e) => setForm({ ...form, jumlah: e.target.value })} required />
              </div>
              <div>
                <label>Keterangan</label>
                <input value={form.keterangan} onChange={(e) => setForm({ ...form, keterangan: e.target.value })} placeholder="mis. bayar sewa" />
              </div>
            </div>
            <label>Idempotency-Key</label>
            <input className="mono" value={kunci} onChange={(e) => setKunci(e.target.value)} />
            <div className="actions">
              <button disabled={loading}>{loading ? "Mengirim..." : "Kirim transfer"}</button>
              <button type="button" className="ghost" disabled={!hasil || loading} onClick={() => kirim()}>
                Kirim ulang (kunci sama)
              </button>
              <button type="button" className="ghost" onClick={transferBaru}>
                Transfer baru
              </button>
            </div>
          </form>

          {pesan && <div className={`notice ${pesan.jenis}`}>{pesan.teks}</div>}
          {hasil?.ok && (
            <div className="notice info">
              Transaksi #{hasil.data.transaksi.id} &middot; status {hasil.data.transaksi.status}
              <br />
              <Link href={`/audit?request_id=${encodeURIComponent(reqId)}`}>Lihat trace transaksi ini di Audit Trail &rarr;</Link>
            </div>
          )}
          <RequestId id={reqId} />
        </div>

        <div className="card col" style={{ flex: "1 1 520px" }}>
          <h2>Transfer terakhir</h2>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Dari</th>
                  <th>Ke</th>
                  <th>Jumlah</th>
                  <th>Status</th>
                  <th>Waktu</th>
                  <th>Trace</th>
                </tr>
              </thead>
              <tbody>
                {transaksi.map((t) => (
                  <tr key={t.id}>
                    <td>{t.id}</td>
                    <td className="mono">{nomor(t.dari_rekening_id)}</td>
                    <td className="mono">{nomor(t.ke_rekening_id)}</td>
                    <td>{rupiah(t.jumlah)}</td>
                    <td>
                      <span className={`badge ${t.status === "sukses" ? "" : "merah"}`}>{t.status}</span>
                    </td>
                    <td>{tanggal(t.created_at)}</td>
                    <td>
                      <Link className="mono" href={`/audit?request_id=${encodeURIComponent(t.request_id)}`}>
                        {t.request_id?.slice(0, 8) || "-"}...
                      </Link>
                    </td>
                  </tr>
                ))}
                {transaksi.length === 0 && (
                  <tr>
                    <td colSpan={7} className="empty">
                      Belum ada transfer.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </>
  );
}
