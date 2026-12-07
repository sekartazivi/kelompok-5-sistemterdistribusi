"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useState } from "react";
import { getActor } from "../lib/api";

const MENU = [
  ["/", "Dashboard"],
  ["/nasabah", "Nasabah"],
  ["/rekening", "Rekening"],
  ["/transfer", "Transfer"],
  ["/notifikasi", "Notifikasi"],
  ["/audit", "Audit Trail"],
];

export default function Nav() {
  const path = usePathname();
  const [actor, setActorState] = useState("teller");

  useEffect(() => {
    setActorState(getActor());
  }, [path]);

  return (
    <header className="nav">
      <div className="nav-inner">
        <Link href="/" className="brand">
          <span className="brand-mark">BSS</span>
          <span>
            Bank Syariah Sejahtera
            <small>Microservices Demo</small>
          </span>
        </Link>
        <nav className="menu">
          {MENU.map(([href, label]) => (
            <Link key={href} href={href} className={path === href ? "active" : ""}>
              {label}
            </Link>
          ))}
        </nav>
        <div className="actor">
          <span className="dot" />
          {actor}
          <Link href="/login" className="actor-change">
            ganti
          </Link>
        </div>
      </div>
    </header>
  );
}
