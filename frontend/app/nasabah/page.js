"use client";

import { useCallback, useEffect, useState } from "react";
import RequestId from "../../components/RequestId";
import { api, tanggal } from "../../lib/api";

const KOSONG = { nama: "", nik: "", email: "", no_hp: "", alamat: "", tanggal_lahir: "", status: "aktif" };

export default function NasabahPage() {
  const [form, setForm] = useState(KOSONG);
  const [items, setItems] = useState([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [q, setQ] = useState("");
  const [reqId, setReqId] = useState("");
  const [pesan, setPesan] = useState(null);
  const [loading, setLoading] = useState(false);

  const load = useCallback(async () => {
    const res = await api(`/nasabah?q=${encodeURIComponent(q)}&page=${page}&limit=10`);
    if (res.ok) {
      setItems(res.data.items || []);
      setTotal(res.data.total || 0);
    }
  }, [q, page]);

  useEffect(() => {
    load();
  }, [load]);

  function ubah(k, v) {
    setForm((f) => ({ ...f, [k]: v }));
  }

  async function simpan(e) {
    e.preventDefault();
    setLoading(true);
    setPesan(null);
    const res = await api("/nasabah", { method: "POST", body: form });
    setLoading(false);
    setReqId(res.requestId);
    if (!res.ok) {
      const err = res.data?.error;
      const fields = err?.fields ? Object.values(err.fields).join("; ") : "";
      setPesan({ jenis: "err", teks: `${err?.message || "Gagal menyimpan"} ${fields}` });
      return;
    }
    setPesan({ jenis: "ok", teks: `Nasabah #${res.data.id} (${res.data.nama}) tersimpan.` });
    setForm(KOSONG);
    setPage(1);
    load();
  }

  async function hapus(id) {
    if (!window.confirm(`Hapus nasabah #${id}?`)) return;
    const res = await api(`/nasabah/${id}`, { method: "DELETE" });
    setReqId(res.requestId);
    setPesan(res.ok ? { jenis: "ok", teks: `Nasabah #${id} dihapus.` } : { jenis: "err", teks: "Gagal menghapus" });
    load();
  }

  return (
    <>
      <h1>Data Nasabah</h1>
      <p className="sub">Layanan nasabah (port 8101) dengan database PostgreSQL sendiri.</p>

      <div className="row">
        <div className="card col" style={{ flex: "1 1 360px" }}>
          <h2>Daftarkan nasabah</h2>
          <form onSubmit={simpan}>
            <label>Nama lengkap</label>
            <input value={form.nama} onChange={(e) => ubah("nama", e.target.value)} required />
            <div className="pairs">
              <div>
                <label>NIK (16 digit)</label>
                <input value={form.nik} onChange={(e) => ubah("nik", e.target.value)} maxLength={16} required />
              </div>
              <div>
                <label>Tanggal lahir</label>
                <input type="date" value={form.tanggal_lahir} onChange={(e) => ubah("tanggal_lahir", e.target.value)} required />
              </div>
              <div>
                <label>Email</label>
                <input type="email" value={form.email} onChange={(e) => ubah("email", e.target.value)} required />
              </div>
              <div>
                <label>No. HP</label>
                <input value={form.no_hp} onChange={(e) => ubah("no_hp", e.target.value)} placeholder="081234567890" required />
              </div>
            </div>
            <label>Alamat</label>
            <input value={form.alamat} onChange={(e) => ubah("alamat", e.target.value)} />
            <label>Status</label>
            <select value={form.status} onChange={(e) => ubah("status", e.target.value)}>
              <option value="aktif">aktif</option>
              <option value="nonaktif">nonaktif</option>
            </select>
            <div className="actions">
              <button disabled={loading}>{loading ? "Menyimpan..." : "Simpan nasabah"}</button>
              <button type="button" className="ghost" onClick={() => setForm(KOSONG)}>
                Reset
              </button>
            </div>
          </form>
          {pesan && <div className={`notice ${pesan.jenis}`}>{pesan.teks}</div>}
          <RequestId id={reqId} />
        </div>

        <div className="card col" style={{ flex: "1 1 520px" }}>
          <h2>Daftar nasabah ({total})</h2>
          <input
            placeholder="Cari nama / NIK / email..."
            value={q}
            onChange={(e) => {
              setQ(e.target.value);
              setPage(1);
            }}
            style={{ marginBottom: 10 }}
          />
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Nama</th>
                  <th>NIK</th>
                  <th>Kontak</th>
                  <th>Status</th>
                  <th>Dibuat</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {items.map((n) => (
                  <tr key={n.id}>
                    <td>{n.id}</td>
                    <td><b>{n.nama}</b></td>
                    <td className="mono">{n.nik}</td>
                    <td>
                      {n.email}
                      <br />
                      <span className="mono">{n.no_hp}</span>
                    </td>
                    <td>
                      <span className={`badge ${n.status === "aktif" ? "" : "merah"}`}>{n.status}</span>
                    </td>
                    <td>{tanggal(n.created_at)}</td>
                    <td>
                      <button className="ghost small" onClick={() => hapus(n.id)}>
                        Hapus
                      </button>
                    </td>
                  </tr>
                ))}
                {items.length === 0 && (
                  <tr>
                    <td colSpan={7} className="empty">
                      Belum ada nasabah.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
          <div className="actions">
            <button className="ghost small" disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>
              &larr; Sebelumnya
            </button>
            <span style={{ fontSize: 12, color: "var(--muted)", alignSelf: "center" }}>
              Halaman {page} dari {Math.max(1, Math.ceil(total / 10))}
            </span>
            <button className="ghost small" disabled={page >= Math.ceil(total / 10)} onClick={() => setPage((p) => p + 1)}>
              Berikutnya &rarr;
            </button>
          </div>
        </div>
      </div>
    </>
  );
}
