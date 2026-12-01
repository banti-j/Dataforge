import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Commerce360 — Multi-Database Engineering Platform",
  description: "Smart bicycle retail, wholesale, inventory, AI RAG, and interactive Database Engineering Lab",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body className="min-h-screen antialiased">{children}</body>
    </html>
  );
}
