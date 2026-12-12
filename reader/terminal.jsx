import Admin from "./Admin";
import React, { useState, useEffect, useRef } from "react";
import { createRoot } from "react-dom/client";
import {
  ClockCheck,
  LogIn,
  LogOut,
  Coffee,
  Play,
  Nfc,
  CheckCircle2,
  CircleAlert,
} from "lucide-react";
import Scenery from "../app/Scenery";
import { clock, actions } from "../app/model";
const date = new Intl.DateTimeFormat("ja-JP", {
  timeZone: "Asia/Tokyo",
  dateStyle: "full",
});
function Terminal() {
  const [admin, setAdmin] = useState(false);
  const [now, tick] = useState(Date.now);
  const [busy, wait] = useState(null);
  const [result, show] = useState(null);
  const [register, edit] = useState(false);
  const [name, setName] = useState("");
  const request = useRef(null),
    audio = useRef(null);
  useEffect(() => {
    const timer = setInterval(() => tick(Date.now()), 1000);
    return () => clearInterval(timer);
  }, []);
  useEffect(() => {
    if (result) {
      const timer = setTimeout(() => show(null), 6500);
      return () => clearTimeout(timer);
    }
  }, [result]);
  async function tap(index) {
    if (request.current) return;
    const ctrl = new AbortController();
    request.current = ctrl;
    wait(index);
    show(null);
    try {
      if (window.AudioContext) audio.current ??= new AudioContext();
    } catch {}
    try {
      const res = await fetch("/tap", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(index === 4 ? { name } : { action: index }),
        signal: ctrl.signal,
      });
      const data = await res.json();
      show({
        error: !!data.Error,
        employee: data.Error ? data.Name : null,
        text:
          data.Error ||
          data.Name +
            " さん　" +
            (index === 4 ? "登録しました" : actions[index] + "　" + data.Time) +
            "　カードを離してください",
      });
      if (!data.Error) {
        edit(false);
        setName("");
      }
      const ctx = audio.current;
      if (ctx && ctx.state === "running") {
        const osc = ctx.createOscillator(),
          gain = ctx.createGain();
        gain.gain.value = 0.08;
        osc.frequency.value = data.Error ? 230 : 820;
        osc.connect(gain).connect(ctx.destination);
        osc.start();
        osc.stop(ctx.currentTime + 0.22);
      }
    } catch {
      show({
        error: true,
        text: ctrl.signal.aborted
          ? "キャンセルしました"
          : "接続を確認してください。記録の有無は未確認です",
      });
    } finally {
      request.current = null;
      wait(null);
    }
  }
  if (admin) return <Admin close={() => setAdmin(false)} />;
  const time = clock(now);
  return (
    <>
      <header>
        <div className="brand">
          <ClockCheck />
          Dakoku
        </div>
        <span className="mode">RC-S300 試用版 {DAKOKU_VERSION}</span>
        <button
          disabled={busy !== null}
          onClick={() => {
            edit(!register);
            show(null);
            setName("");
          }}
        >
          {register ? "打刻に戻る" : "カード登録"}
        </button>
        <button
          disabled={busy !== null}
          onClick={() => {
            edit(false);
            setName("");
            show(null);
            setAdmin(true);
          }}
        >
          管理者
        </button>
      </header>
      <section className="hero">
        <Scenery />
        <div className="date">{date.format(now)}</div>
        <div className="clock">
          {time.slice(0, 5)}
          <span>{time.slice(6)}</span>
        </div>
      </section>
      <main>
        <section className="panel">
          {register ? (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                tap(4);
              }}
            >
              <h1>カード登録（テスト用）</h1>
              <input
                placeholder="テスト用の名前"
                aria-label="テスト用の名前"
                maxLength={32}
                required
                disabled={busy !== null}
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
              <button
                className="touch"
                disabled={!name.trim() || busy !== null}
              >
                登録を開始
              </button>
            </form>
          ) : (
            <>
              <h1>① ボタンを押してください</h1>
              <div className="actions">
                {[LogIn, LogOut, Coffee, Play].map((Icon, i) => (
                  <button
                    key={i}
                    className={"a" + i}
                    aria-pressed={busy === i}
                    disabled={busy !== null}
                    onClick={() => tap(i)}
                  >
                    <Icon size={34} />
                    {actions[i]}
                  </button>
                ))}
              </div>
            </>
          )}
          <div
            role="status"
            className={"prompt " + (result?.error ? "bad" : "")}
          >
            {busy !== null ? (
              <>
                <Nfc size={35} />
                {busy === 4 ? "登録" : actions[busy]}
                　カードをタッチしてください
                <button onClick={() => request.current?.abort()}>取消</button>
              </>
            ) : result ? (
              <>
                {result.error ? <CircleAlert /> : <CheckCircle2 />}
                {result.employee ? (
                  <div className="named-error">
                    <strong>{result.employee} さん</strong>
                    {result.text}
                  </div>
                ) : (
                  result.text
                )}
              </>
            ) : register ? (
              "カードを離した状態で開始してください"
            ) : (
              "② ICカードをタッチしてください"
            )}
          </div>
        </section>
      </main>
    </>
  );
}
createRoot(document.getElementById("app")).render(<Terminal />);
