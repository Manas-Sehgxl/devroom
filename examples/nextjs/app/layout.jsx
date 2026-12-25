import "./globals.css";

export const metadata = { title: "Trek Notes" };

export default function Layout({ children }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
