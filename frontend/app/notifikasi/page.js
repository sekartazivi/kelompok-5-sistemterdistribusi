"use client";

import { useCallback, useEffect, useState } from "react";
import { api, tanggal } from "../../lib/api";

export default function NotifikasiPage() {
  const [items, setItems] = useState([]);
  const [reqId, setReqId] = useState("");

  const load = useCallback(async () => {
    const res = await api("/notifikasi?limit=100");
    if (res.ok) setItems(res.data.items || []);
    setReqId(res.requestId);
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  return (
    <>
      <h1>Notifikasi</h1>
      <p className="sub">
        Layanan notifikasi (port 8104) adalah konsumen NATS subject <span className="mono">transfer.completed</span>:
        saat transfer sukses, transaksi menerbitkan event tanpa menunggu konsumen (fire and forget), dan layanan ini
        bereaksi membuat notifikasi. Ini contoh alur event-driven pada sistem.
      </p>
      <div className="card">
        <h2>Kotak masuk ({items.length})</h2>
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>Transaksi</th>
                <th>Pesan</th>
                <th>Dibaca</th>
                <th>Waktu</th>
              </tr>
            </thead>
            <tbody>
              {items.map((n) => (
                <tr key={n.id}>
                  <td>{n.id}</td>
                  <td>#{n.transaksi_id}</td>
                  <td>{n.pesan}</td>
                  <td>
                    <span className={`badge ${n.dibaca ? "" : "merah"}`}>{n.dibaca ? "ya" : "belum"}</span>
                  </td>
                  <td>{tanggal(n.created_at)}</td>
                </tr>
              ))}
              {items.length === 0 && (
                <tr>
                  <td colSpan={5} className="empty">
                    Belum ada notifikasi. Lakukan transfer untuk memicu event.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
        <div className="actions">
          <button className="ghost small" onClick={load}>
            Muat ulang
          </button>
          <span className="req">{reqId}</span>
        </div>
      </div>
    </>
  );
}
