import "./style.css";
export const metadata = { title: "Dakoku | 打刻端末" };
export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="ja">
      <body>{children}</body>
    </html>
  );
}
