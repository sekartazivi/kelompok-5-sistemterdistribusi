"use client";

import { useCallback, useEffect, useState } from "react";
import { api, tanggal } from "../../lib/api";

function DetailJson({ value }) {
  if (value === null || value === undefined) return <span style={{ color: "var(--muted)" }}>-</span>;
  return <pre className="json">{JSON.stringify(value, null, 2)}</pre>;
}

export default function AuditPage() {
  const [items, setItems] = useState([]);
  const [filter, setFilter] = useState("");
  const [limit, setLimit] = useState(50);
  const [reqId, setReqId] = useState("");

  const load = useCallback(
    async (requestId = filter, batas = limit) => {
      const qs = new URLSearchParams({ limit: String(batas) });
      if (requestId) qs.set("request_id", requestId);
      const res = await api("/audit?" + qs.toString());
      if (res.ok) setItems(res.data.items || []);
      setReqId(res.requestId);
    },
    [filter, limit]
  );

  useEffect(() => {
    const rid = new URLSearchParams(window.location.search).get("request_id") || "";
    setFilter(rid);
    load(rid);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return (
    <>
      <h1>Audit Trail</h1>
      <p className="sub">
        Layanan audit (port 8105) menyimpan setiap aksi penting: siapa (actor), kapan, dari mana (source IP),
        aksi apa, data sebelum dan sesudah, serta hasilnya. Tersimpan di database terpisah dan bersifat
        append-only: trigger PostgreSQL menolak UPDATE/DELETE, dan role aplikasi tidak diberi hak ubah/hapus.
      </p>

      <div className="card">
        <div className="row" style={{ alignItems: "flex-end", gap: 12 }}>
          <div style={{ flex: "1 1 420px" }}>
            <label>Filter Request ID (trace satu transaksi)</label>
            <input className="mono" value={filter} onChange={(e) => setFilter(e.target.value)} placeholder="kosong = semua" />
          </div>
          <div>
            <label>Jumlah</label>
            <select value={limit} onChange={(e) => setLimit(Number(e.target.value))}>
              <option value={20}>20</option>
              <option value={50}>50</option>
              <option value={100}>100</option>
              <option value={200}>200</option>
            </select>
          </div>
          <div className="actions" style={{ marginTop: 0 }}>
            <button onClick={() => load()}>Terapkan</button>
            <button
              className="ghost"
              onClick={() => {
                setFilter("");
                load("");
              }}
            >
              Semua
            </button>
          </div>
        </div>

        <div className="table-wrap" style={{ marginTop: 14 }}>
          <table>
            <thead>
              <tr>
                <th>Waktu</th>
                <th>Service</th>
                <th>Aktor</th>
                <th>Aksi</th>
                <th>Entitas</th>
                <th>Hasil</th>
                <th>Dari</th>
                <th>Trace</th>
                <th>Detail</th>
              </tr>
            </thead>
            <tbody>
              {items.map((a) => (
                <tr key={a.id}>
                  <td style={{ whiteSpace: "nowrap" }}>{tanggal(a.created_at)}</td>
                  <td>{a.service}</td>
                  <td>{a.actor}</td>
                  <td>
                    <b>{a.action}</b>
                  </td>
                  <td>
                    {a.entity} #{a.entity_id}
                  </td>
                  <td>
                    <span className={`badge ${a.outcome === "sukses" ? "" : "merah"}`}>{a.outcome}</span>
                  </td>
                  <td className="mono">{a.source_ip}</td>
                  <td>
                    <span className="req">{a.request_id}</span>
                  </td>
                  <td>
                    <details>
                      <summary style={{ cursor: "pointer", fontSize: 12 }}>lihat</summary>
                      <div style={{ fontSize: 11, color: "var(--muted)", margin: "6px 0 2px" }}>sebelum:</div>
                      <DetailJson value={a.before} />
                      <div style={{ fontSize: 11, color: "var(--muted)", margin: "6px 0 2px" }}>sesudah:</div>
                      <DetailJson value={a.after} />
                    </details>
                  </td>
                </tr>
              ))}
              {items.length === 0 && (
                <tr>
                  <td colSpan={9} className="empty">
                    Tidak ada catatan audit untuk filter ini.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
        <div style={{ marginTop: 10, fontSize: 12, color: "var(--muted)" }}>
          Permintaan ini memakai trace: <span className="req">{reqId}</span>
        </div>
      </div>
    </>
  );
}
