import { DatabaseSync } from "node:sqlite";
import { cards, dateKey, type Punch } from "../model.ts";

function open() {
  const db = new DatabaseSync(process.env.DAKOKU_DB || "demo.sqlite");
  db.exec(`PRAGMA busy_timeout=3000;
    CREATE TABLE IF NOT EXISTS punches(
      id INTEGER PRIMARY KEY, card TEXT, action INTEGER, time INTEGER, day TEXT);
    CREATE INDEX IF NOT EXISTS by_card ON punches(card,id);
    CREATE INDEX IF NOT EXISTS by_day ON punches(day,id)`);
  return db;
}

export function GET() {
  const db = open();
  try {
    const now = Date.now();
    const records = db
      .prepare(
        "SELECT card,action,time FROM punches WHERE day=? ORDER BY id DESC",
      )
      .all(dateKey(now));
    return Response.json(
      { records, now },
      { headers: { "Cache-Control": "no-store" } },
    );
  } finally {
    db.close();
  }
}

export async function POST(request: Request) {
  const data =
    request.headers.get("content-type")?.split(";")[0] === "application/json"
      ? await request.json().catch(() => null)
      : null;
  const { card, action } = data ?? {};
  const error = (message: string, status = 409) =>
    Response.json({ message }, { status });
  if (!cards.some((c) => c.id === card))
    return error("未登録のカードです", 400);
  if (!Number.isInteger(action) || action < 0 || action > 3)
    return error("打刻種別を選択してください", 400);
  const db = open();
  try {
    db.exec("BEGIN IMMEDIATE");
    const last = db
      .prepare(
        "SELECT action,time FROM punches WHERE card=? ORDER BY id DESC LIMIT 1",
      )
      .get(card) as Pick<Punch, "action" | "time"> | undefined;
    const time = Date.now();
    if (last?.action === action) return error("すでに打刻済みです");
    if (last?.action === 2 && action !== 3)
      return error("先に休憩終了を打刻してください");
    if ((!last || last.action === 1) && action !== 0)
      return error("先に出勤を打刻してください");
    if (last?.action === 0 || last?.action === 3) {
      if (action === 0) return error("すでに出勤しています");
      if (action === 3) return error("休憩中ではありません");
    }
    db.prepare("INSERT INTO punches(card,action,time,day) VALUES(?,?,?,?)").run(
      card,
      action,
      time,
      dateKey(time),
    );
    db.exec("COMMIT");
    return Response.json({ time });
  } finally {
    db.close();
  } // Closing rolls back any uncommitted transaction.
}
