"use client";

export default function RequestId({ id }) {
  if (!id) return null;
  return (
    <div style={{ marginTop: 10, fontSize: 12, color: "#64756b" }}>
      Request ID (trace): <span className="req">{id}</span>
    </div>
  );
}
