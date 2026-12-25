import type { Metadata } from "next";
import "@/app/globals.css";

export const metadata: Metadata = {
  title: "OPD Alert",
  description: "ระบบเฝ้าระวังคนไข้นัดรอคัดกรอง",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="th">
      <head>
        <link
          href="https://fonts.googleapis.com/css2?family=Mitr:wght@200;300;400;500;600;700&display=swap"
          rel="preload"
          as="style"
        />
        <link
          href="https://fonts.googleapis.com/css2?family=Mitr:wght@200;300;400;500;600;700&display=swap"
          rel="stylesheet"
        />
      </head>
      <body className="antialiased" style={{ fontFamily: "Mitr, sans-serif" }}>
        {children}
      </body>
    </html>
  );
}
