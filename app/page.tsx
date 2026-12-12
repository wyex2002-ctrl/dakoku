"use client";
import { useEffect, useState, useRef, useCallback } from "react";
import {
  ClockCheck,
  Volume2,
  VolumeX,
  LogIn,
  LogOut,
  Coffee,
  Play,
  UserRound,
  ChevronDown,
  Nfc,
  History,
  CheckCircle2,
  CircleAlert,
  ClipboardList,
} from "lucide-react";
import Scenery from "./Scenery";
import { actions, cards, clock, dateKey, type Punch } from "./model";

const icons = [LogIn, LogOut, Coffee, Play];
const dateFormat = new Intl.DateTimeFormat("ja-JP", {
  timeZone: "Asia/Tokyo",
  year: "numeric",
  month: "long",
  day: "numeric",
  weekday: "short",
});
export default function Page() {
  const [now, setNow] = useState(0);
  const [action, choose] = useState(0);
  const [card, select] = useState(cards[0].id);
  const [sound, toggle] = useState(true);
  const [busy, setBusy] = useState(false);
  const [records, setRecords] = useState<Punch[]>([]);
  const [offline, setOffline] = useState(false);
  const [all, expand] = useState(false);
  const [notice, notify] = useState<{ ok: boolean; text: string } | null>(null);
  const audio = useRef<AudioContext | null>(null);
  const offset = useRef(0);
  const seq = useRef(0);
  const refresh = useCallback(async () => {
    const id = ++seq.current;
    try {
      const res = await fetch("/api", {
        cache: "no-store",
        signal: AbortSignal.timeout(5000),
      });
      const data = await res.json();
      if (!res.ok) throw Error();
      if (seq.current !== id) return;
      offset.current = data.now - Date.now();
      setNow(data.now);
      setRecords(data.records);
      setOffline(false);
    } catch {
      if (id === seq.current) setOffline(true);
    }
  }, []);
  useEffect(() => {
    refresh();
    const timer = setInterval(() => setNow(Date.now() + offset.current), 1000);
    const poll = setInterval(refresh, 10000);
    return () => {
      clearInterval(timer);
      clearInterval(poll);
    };
  }, [refresh]);
  useEffect(() => {
    if (!notice) return;
    const t = setTimeout(() => notify(null), 4000);
    return () => clearTimeout(t);
  }, [notice]);
  async function scan(id: string) {
    if (busy) return;
    setBusy(true);
    if (sound && window.AudioContext) audio.current ??= new AudioContext();
    let ok = false;
    try {
      const res = await fetch("/api", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ card: id, action }),
        signal: AbortSignal.timeout(6000),
      });
      const data = await res.json();
      ok = res.ok;
      notify({
        ok,
        text: ok
          ? `${cards.find((c) => c.id === id)?.name} さん　${clock(data.time)} に${actions[action]}を記録しました`
          : data.message,
      });
    } catch {
      notify({ ok: false, text: "通信エラーです。打刻履歴をご確認ください。" });
    } finally {
      setBusy(false);
      refresh();
    }
    const ctx = audio.current;
    if (sound && ctx) {
      const osc = ctx.createOscillator(),
        gain = ctx.createGain();
      gain.gain.value = 0.09;
      gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + 0.4);
      osc.frequency.value = ok ? 770 : 230;
      if (ok) osc.frequency.setValueAtTime(1024, ctx.currentTime + 0.1);
      osc.connect(gain).connect(ctx.destination);
      osc.start();
      osc.stop(ctx.currentTime + 0.4);
    }
  }
  const time = now ? clock(now) : "--:--:--";
  const today = records.filter((r) => dateKey(r.time) === dateKey(now));
  return (
    <>
      <header>
        <div className="brand">
          <ClockCheck size={32} strokeWidth={2.6} />
          Dakoku
        </div>
        <span className="mode">シミュレーションモード</span>
        <button
          className="sound"
          aria-label="打刻音"
          aria-pressed={sound}
          onClick={() => toggle(!sound)}
        >
          {sound ? <Volume2 /> : <VolumeX />}
        </button>
      </header>
      <section className="hero">
        <Scenery />
        <div className="date">{now ? dateFormat.format(now) : "　"}</div>
        <div className="clock">
          {time.slice(0, 5)}
          <span>{time.slice(6)}</span>
        </div>
      </section>
      <main>
        <section className="panel">
          <h1>打刻種別を選択してください</h1>
          <div className="actions">
            {icons.map((Icon, i) => (
              <button
                key={i}
                className={"a" + i}
                aria-pressed={action === i}
                disabled={busy}
                onClick={() => {
                  choose(i);
                  notify(null);
                }}
              >
                <Icon size={34} />
                {actions[i]}
              </button>
            ))}
          </div>
          <div className="scan">
            <label>
              <UserRound size={21} />
              <select
                aria-label="模擬カード"
                disabled={busy}
                value={card}
                onChange={(e) => {
                  select(e.target.value);
                  notify(null);
                }}
              >
                {cards.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}　{c.id}
                  </option>
                ))}
              </select>
              <ChevronDown size={18} />
            </label>
            <button
              className="touch"
              disabled={busy}
              onClick={() => scan(card)}
            >
              <Nfc />
              {busy ? "打刻中…" : "カードをタッチ（模擬）"}
            </button>
          </div>
        </section>
        <section className="history">
          <h2>
            <History size={22} />
            本日の打刻履歴 <small>{today.length} 件</small>
          </h2>
          {offline ? (
            <p>履歴を取得できません。再接続中…</p>
          ) : !today.length ? (
            <p>
              <ClipboardList />
              本日の打刻はまだありません
            </p>
          ) : (
            (all ? today : today.slice(0, 5)).map((r, i) => (
              <div className="row" key={i}>
                <time>{clock(r.time)}</time>
                {cards.find((c) => c.id === r.card)?.name}
                <b className={"a" + r.action}>{actions[r.action]}</b>
              </div>
            ))
          )}
          {today.length > 5 && (
            <button className="more" onClick={() => expand(!all)}>
              {all ? "閉じる" : "すべて表示"}
            </button>
          )}
        </section>
      </main>
      {notice && (
        <div role="status" className={notice.ok ? "toast" : "toast error"}>
          {notice.ok ? <CheckCircle2 /> : <CircleAlert />}
          {notice.text}
        </div>
      )}
    </>
  );
}
