"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import RequestId from "../../components/RequestId";
import { api, setActor } from "../../lib/api";

export default function LoginPage() {
  const router = useRouter();
  const [nama, setNama] = useState("");
  const [hasil, setHasil] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  async function masuk(e) {
    e.preventDefault();
    setLoading(true);
    setError("");
    const res = await api("/audit/login", { method: "POST", body: { actor: nama } });
    setLoading(false);
    if (!res.ok) {
      setError(res.data?.error?.message || "Gagal masuk");
      return;
    }
    setActor(nama);
    setHasil(res);
    setTimeout(() => router.push("/"), 800);
  }

  return (
    <div style={{ maxWidth: 460, margin: "40px auto" }}>
      <h1>Masuk sebagai teller</h1>
      <p className="sub">
        Nama ini dipakai sebagai <b>actor</b> pada log teknis dan audit trail. Aksi login ikut dicatat
        (siapa, kapan, dari mana).
      </p>
      <div className="card">
        <form onSubmit={masuk}>
          <label>Nama teller / petugas</label>
          <input value={nama} onChange={(e) => setNama(e.target.value)} placeholder="mis. Zaki" required />
          <div className="actions">
            <button disabled={loading}>{loading ? "Memproses..." : "Masuk"}</button>
          </div>
        </form>
        {error && <div className="notice err">{error}</div>}
        {hasil && (
          <div className="notice ok">
            Berhasil masuk sebagai <b>{nama}</b>. Audit login tersimpan.
            <RequestId id={hasil.requestId} />
          </div>
        )}
      </div>
    </div>
  );
}
