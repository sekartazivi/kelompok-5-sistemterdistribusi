import "./globals.css";
import Nav from "../components/Nav";

export const metadata = {
  title: "Bank Syariah Sejahtera - Demo Microservices",
  description: "Frontend UTS Sistem Terdistribusi kelompok 5",
};

export default function RootLayout({ children }) {
  return (
    <html lang="id">
      <body>
        <Nav />
        <main className="container">{children}</main>
        <footer className="footer">
          UTS Sistem Terdistribusi &middot; Kelompok 5 &middot; M. Zaki Marpiansyah &amp; Denvi Sekartazi Iskandar
        </footer>
      </body>
    </html>
  );
}
