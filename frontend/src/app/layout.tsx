import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "SlipWise — Smart Expense Tracker",
  description: "Mobile-first expense tracker with AI slip OCR",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="th">
      <body className="min-h-screen antialiased">{children}</body>
    </html>
  );
}
