import React, { useState, useEffect } from "react";
import {
  ShieldCheck,
  RefreshCw,
  ClockCheck,
  ChevronLeft,
  Users,
  LogOut,
  Coffee,
  Clock3,
} from "lucide-react";

async function api(body) {
  const r = await fetch("/admin", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
    signal: AbortSignal.timeout(6000),
  });
  const data = await r.json();
  if (!r.ok) throw Object.assign(new Error(data.Error), { status: r.status });
  return data;
}
const states = ["勤務中", "休憩中", "退勤済み", "未打刻"];
const icons = [ClockCheck, Coffee, LogOut, Clock3];
export default function Admin({ close }) {
  const [setup, setSetup] = useState(null),
    [session, login] = useState(""),
    [error, alert] = useState(""),
    [busy, wait] = useState(false);
  const [day, date] = useState(""),
    [report, update] = useState(null),
    [filter, select] = useState(""),
    [version, refresh] = useState(0);
  useEffect(() => {
    api({ Op: "check" })
      .then((r) => setSetup(r.Setup))
      .catch(() => alert("管理設定を確認できません。画面を開き直してください"));
  }, []);
  function exit() {
    if (session) api({ Op: "logout", Token: session }).catch(() => {});
    close();
  }
  useEffect(() => {
    if (!session) return;
    const lock = setTimeout(exit, 300000);
    window.addEventListener("pagehide", exit);
    return () => {
      clearTimeout(lock);
      window.removeEventListener("pagehide", exit);
    };
  }, [session]);
  useEffect(() => {
    if (!session) return;
    let live = true,
      timer;
    async function load() {
      try {
        const result = await api({ Op: "report", Token: session, Day: day });
        if (live) {
          update(result);
          alert("");
        }
      } catch (e) {
        if (!live) return;
        update(null);
        if (e.status === 401) {
          login("");
          setSetup(false);
          alert("再ログインしてください");
          return;
        }
        alert(e.status ? e.message : "接続できません。再試行中です");
      }
      if (live) timer = setTimeout(load, 5000);
    }
    load();
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [day, version, session]);
  async function auth(e) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    if (setup && f.get("pin") !== f.get("confirm")) {
      alert("確認用PINが一致しません");
      return;
    }
    wait(true);
    try {
      const r = await api({ Op: setup ? "setup" : "login", Pin: f.get("pin") });
      alert("");
      setSetup(false);
      login(r.Token);
    } catch (err) {
      alert(err.status ? err.message : "接続できません");
    } finally {
      wait(false);
    }
  }
  const people = report?.People ?? [];
  const change = (value) => {
    date(value);
    update(null);
    select("");
  };
  const visible = people.filter((p) => !filter || p.State === filter);
  return (
    <div className="admin">
      <header>
        <div className="brand">
          <ClockCheck />
          Dakoku
        </div>
        <strong>管理者</strong>
        <button disabled={busy} onClick={exit}>
          <ChevronLeft size={20} />
          {session ? "ログアウトして打刻に戻る" : "打刻に戻る"}
        </button>
      </header>
      {!session ? (
        <section className="panel login">
          <ShieldCheck size={48} />
          <h1>
            {setup === null
              ? "管理者"
              : setup
                ? "管理者PINの初期設定"
                : "管理者ログイン"}
          </h1>
          {setup !== null && (
            <form onSubmit={auth}>
              <label>
                管理者PIN（数字6桁）
                <input
                  required
                  autoFocus
                  type="password"
                  name="pin"
                  pattern="[0-9]{6}"
                  inputMode="numeric"
                  maxLength={6}
                  autoComplete="off"
                />
              </label>
              {setup && (
                <label>
                  確認のためもう一度
                  <input
                    required
                    type="password"
                    name="confirm"
                    pattern="[0-9]{6}"
                    inputMode="numeric"
                    maxLength={6}
                    autoComplete="off"
                  />
                </label>
              )}
              <button className="touch" disabled={busy}>
                {setup ? "設定して開く" : "ログイン"}
              </button>
            </form>
          )}
          {error && <p role="alert">{error}</p>}
        </section>
      ) : (
        <div className="overview">
          <div className="bar">
            <h1>勤務状況</h1>
            <button onClick={() => change("")}>今日</button>
            <input
              aria-label="表示日"
              type="date"
              value={day || report?.Day || ""}
              max={report?.Today}
              onChange={(e) => change(e.target.value)}
            />
            <button aria-label="更新" onClick={() => refresh((v) => v + 1)}>
              <RefreshCw size={19} />
            </button>
          </div>
          {error && <p role="alert">{error}</p>}
          {report && (
            <>
              <div className="sub">
                <Users size={18} /> 登録 {people.length} 名　 ·　
                {report.Day === report.Today
                  ? "現在の状況"
                  : "選択日の終了時点"}
                <span>日本時間 {report.Updated} 更新</span>
              </div>
              <div className="counts">
                {states.map((s, i) => {
                  const Icon = icons[i];
                  return (
                    <button
                      key={s}
                      className={"state s" + i}
                      aria-pressed={s === filter}
                      onClick={() => select(filter === s ? "" : s)}
                    >
                      <Icon />
                      {s}
                      <b>{people.filter((p) => p.State === s).length}</b>
                    </button>
                  );
                })}
              </div>
              <section className="panel list">
                <div className="bar">
                  <h2>{filter || "全員"}の打刻履歴</h2>
                  {filter && (
                    <button onClick={() => select("")}>全員を表示</button>
                  )}
                </div>
                {visible.length === 0 ? (
                  <p>
                    {people.length
                      ? "該当者はいません"
                      : "登録されたカードはありません"}
                  </p>
                ) : (
                  visible.map((p) => (
                    <article key={p.Name}>
                      <div>
                        <strong>{p.Name}</strong>
                        <small>{p.Last ? "最終 " + p.Last : "打刻なし"}</small>
                      </div>
                      <b className={"state s" + states.indexOf(p.State)}>
                        {p.State}
                      </b>
                      <div className="events">
                        {p.Events.length
                          ? p.Events.map((ev, i) => (
                              <span key={i}>
                                {ev.Action} <time>{ev.Time}</time>
                              </span>
                            ))
                          : "この日の打刻はありません"}
                      </div>
                    </article>
                  ))
                )}
              </section>
              <footer>5秒ごとに更新 ・ ログインから5分で自動ロック</footer>
            </>
          )}
        </div>
      )}
    </div>
  );
}
