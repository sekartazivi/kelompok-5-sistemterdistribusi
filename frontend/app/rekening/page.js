"use client";

import { useCallback, useEffect, useState } from "react";
import RequestId from "../../components/RequestId";
import { api, rupiah, tanggal } from "../../lib/api";

export default function RekeningPage() {
  const [nasabah, setNasabah] = useState([]);
  const [items, setItems] = useState([]);
  const [buka, setBuka] = useState({ nasabah_id: "", jenis: "tabungan", saldo_awal: 0 });
  const [mutasi, setMutasi] = useState({ rekening_id: "", jumlah: 100000 });
  const [reqId, setReqId] = useState("");
  const [pesan, setPesan] = useState(null);
  const [loading, setLoading] = useState(false);

  const load = useCallback(async () => {
    const [n, r] = await Promise.all([api("/nasabah?limit=100"), api("/rekening")]);
    if (n.ok) setNasabah(n.data.items || []);
    if (r.ok) setItems(r.data.items || []);
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  async function bukaRekening(e) {
    e.preventDefault();
    setLoading(true);
    const res = await api("/rekening", {
      method: "POST",
      body: { nasabah_id: Number(buka.nasabah_id), jenis: buka.jenis, saldo_awal: Number(buka.saldo_awal) },
    });
    setLoading(false);
    setReqId(res.requestId);
    if (!res.ok) {
      setPesan({ jenis: "err", teks: res.data?.error?.message || "Gagal membuka rekening" });
      return;
    }
    setPesan({ jenis: "ok", teks: `Rekening ${res.data.nomor} dibuka untuk nasabah #${res.data.nasabah_id}.` });
    load();
  }

  async function mutasiRekening(arah) {
    if (!mutasi.rekening_id) return;
    const res = await api(`/rekening/${mutasi.rekening_id}/${arah}`, {
      method: "POST",
      body: { jumlah: Number(mutasi.jumlah) },
    });
    setReqId(res.requestId);
    if (!res.ok) {
      setPesan({ jenis: "err", teks: res.data?.error?.message || "Mutasi gagal" });
      return;
    }
    setPesan({
      jenis: "ok",
      teks: `${arah === "setor" ? "Setoran" : "Penarikan"} ${rupiah(mutasi.jumlah)} berhasil. Saldo: ${rupiah(res.data.saldo)}.`,
    });
    load();
  }

  const namaNasabah = (id) => nasabah.find((n) => n.id === id)?.nama || `#${id}`;

  return (
    <>
      <h1>Rekening</h1>
      <p className="sub">
        Layanan rekening (port 8102). Saat membuka rekening, layanan ini memanggil layanan nasabah
        (GET dengan timeout + retry) untuk memastikan nasabah benar-benar ada.
      </p>

      <div className="row">
        <div className="card col">
          <h2>Buka rekening</h2>
          <form onSubmit={bukaRekening}>
            <label>Nasabah</label>
            <select value={buka.nasabah_id} onChange={(e) => setBuka({ ...buka, nasabah_id: e.target.value })} required>
              <option value="">- pilih nasabah -</option>
              {nasabah.map((n) => (
                <option key={n.id} value={n.id}>
                  #{n.id} - {n.nama}
                </option>
              ))}
            </select>
            <div className="pairs">
              <div>
                <label>Jenis</label>
                <select value={buka.jenis} onChange={(e) => setBuka({ ...buka, jenis: e.target.value })}>
                  <option value="tabungan">tabungan</option>
                  <option value="wadiah">wadiah</option>
                  <option value="pembiayaan">pembiayaan</option>
                </select>
              </div>
              <div>
                <label>Saldo awal</label>
                <input type="number" min="0" value={buka.saldo_awal} onChange={(e) => setBuka({ ...buka, saldo_awal: e.target.value })} />
              </div>
            </div>
            <div className="actions">
              <button disabled={loading}>{loading ? "Memproses..." : "Buka rekening"}</button>
            </div>
          </form>

          <h2 style={{ marginTop: 22 }}>Setor / tarik</h2>
          <label>Rekening</label>
          <select value={mutasi.rekening_id} onChange={(e) => setMutasi({ ...mutasi, rekening_id: e.target.value })}>
            <option value="">- pilih rekening -</option>
            {items.map((r) => (
              <option key={r.id} value={r.id}>
                {r.nomor} - {namaNasabah(r.nasabah_id)} ({rupiah(r.saldo)})
              </option>
            ))}
          </select>
          <label>Jumlah</label>
          <input type="number" min="1" value={mutasi.jumlah} onChange={(e) => setMutasi({ ...mutasi, jumlah: e.target.value })} />
          <div className="actions">
            <button className="small" onClick={() => mutasiRekening("setor")}>
              Setor
            </button>
            <button className="small ghost" onClick={() => mutasiRekening("debit")}>
              Tarik
            </button>
          </div>
          {pesan && <div className={`notice ${pesan.jenis}`}>{pesan.teks}</div>}
          <RequestId id={reqId} />
        </div>

        <div className="card col" style={{ flex: "1 1 540px" }}>
          <h2>Daftar rekening ({items.length})</h2>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Nomor</th>
                  <th>Pemilik</th>
                  <th>Jenis</th>
                  <th>Saldo</th>
                  <th>Status</th>
                  <th>Dibuka</th>
                </tr>
              </thead>
              <tbody>
                {items.map((r) => (
                  <tr key={r.id}>
                    <td>{r.id}</td>
                    <td className="mono">{r.nomor}</td>
                    <td>{namaNasabah(r.nasabah_id)}</td>
                    <td>
                      <span className="badge">{r.jenis}</span>
                    </td>
                    <td>
                      <b>{rupiah(r.saldo)}</b>
                    </td>
                    <td>{r.status}</td>
                    <td>{tanggal(r.created_at)}</td>
                  </tr>
                ))}
                {items.length === 0 && (
                  <tr>
                    <td colSpan={7} className="empty">
                      Belum ada rekening.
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
