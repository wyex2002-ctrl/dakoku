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

import { api, Operation, Staff, Alerts, Monthly, Backups } from "./Tools";
const states = ["勤務中", "休憩中", "退勤済み", "未打刻"];
const icons = [ClockCheck, Coffee, LogOut, Clock3];
const formatJST = (value) =>
  new Date(Date.parse(value) + 9 * 3600000)
    .toISOString()
    .slice(0, 19)
    .replace("T", " ");
function Editor({ record, session, cancel, saved }) {
  const dialog = React.useRef(null);
  const [error, show] = useState(""),
    [busy, wait] = useState(false);
  useEffect(() => {
    dialog.current.showModal();
  }, []);
  async function submit(e) {
    e.preventDefault();
    const values = Object.fromEntries(new FormData(e.currentTarget));
    wait(true);
    try {
      await api({
        Op: "correct",
        Token: session,
        Index: record.Index,
        Revision: record.Revision,
        ...values,
      });
      saved(values.Date);
    } catch (err) {
      show(err.status ? err.message : "通信エラー。修正履歴を確認してください");
      wait(false);
    }
  }
  return (
    <dialog
      ref={dialog}
      className="editor"
      aria-labelledby="edit-title"
      onCancel={(e) => {
        e.preventDefault();
        if (!busy) cancel();
      }}
    >
      <h2 id="edit-title">打刻時刻の修正</h2>
      <h3>
        {record.Name} さん　{record.Action}
      </h3>
      <div className="prior">
        修正前　{record.Day}　{record.Time}
      </div>
      <form onSubmit={submit}>
        <div className="fields">
          <label>
            日付
            <input
              name="Date"
              type="date"
              max={record.Today}
              defaultValue={record.Day}
              required
            />
          </label>
          <label>
            時刻（日本時間）
            <input
              name="Time"
              type="time"
              step="1"
              required
              defaultValue={record.Time}
            />
          </label>
        </div>
        <label>
          修正理由（必須）
          <input
            name="Reason"
            required
            maxLength={100}
            placeholder="例：出勤時刻の訂正"
          />
        </label>
        {error && <p role="alert">{error}</p>}
        <div className="fields">
          <button type="button" disabled={busy} onClick={cancel}>
            キャンセル
          </button>
          <button className="touch" disabled={busy}>
            修正を保存
          </button>
        </div>
      </form>
      {record.History?.length > 0 && (
        <section>
          <h3>修正履歴</h3>
          {record.History.slice()
            .reverse()
            .map((c, i) => (
              <div key={i} className="prior">
                {c.Manual ? "手動追加" : formatJST(c.Before)} →{" "}
                {formatJST(c.After)}
                <br />
                {c.Reason}
                <br />
                <small>管理者 ・ {formatJST(c.Changed)}</small>
              </div>
            ))}
        </section>
      )}
    </dialog>
  );
}

export default function Admin({ close }) {
  const [tab, setTab] = useState(0);
  const [editing, edit] = useState(null),
    [message, notify] = useState("");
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
    if (!session || editing) return;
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
  }, [day, version, session, editing]);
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
  useEffect(() => {
    if (message) {
      const timer = setTimeout(() => notify(""), 3500);
      return () => clearTimeout(timer);
    }
  }, [message]);
  const people = (report?.People ?? []).filter(
    (p) => p.Status !== "退職" || p.Events.length || p.Notice,
  );
  function open(op, person) {
    edit({ op, person, day: report.Day, today: report.Today });
  }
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
          <nav>
            {["勤務状況", "社員・カード", "月次集計", "バックアップ"].map(
              (label, i) => (
                <button
                  key={i}
                  aria-pressed={tab === i}
                  onClick={() => {
                    setTab(i);
                    notify("");
                    refresh((v) => v + 1);
                  }}
                >
                  {label}
                </button>
              ),
            )}
          </nav>
          {editing?.op && (
            <Operation
              item={editing}
              session={session}
              cancel={() => edit(null)}
              saved={(msg, newDay) => {
                notify(msg);
                edit(null);
                if (newDay) change(newDay);
                else update(null);
              }}
            />
          )}
          {editing && !editing.op && (
            <Editor
              record={editing}
              session={session}
              cancel={() => edit(null)}
              saved={(newDay) => {
                edit(null);
                change(newDay);
                notify("打刻時刻を修正しました");
              }}
            />
          )}
          {message && (
            <div role="status" className="saved">
              {message}
            </div>
          )}
          {report?.Backup.startsWith("バックアップ失敗") && (
            <p role="alert">{report.Backup}</p>
          )}
          {tab !== 0 && error && <p role="alert">{error}</p>}
          {tab === 1 && report && <Staff report={report} open={open} />}
          {tab === 2 && report && (
            <Monthly today={report.Today} session={session} />
          )}
          {tab === 3 && report && <Backups report={report} session={session} />}
          {tab === 0 && (
            <>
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
                  {report.Day === report.Today && (
                    <Alerts people={people} open={open} />
                  )}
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
                            <small>
                              {p.Last ? "最終 " + p.Last : "打刻なし"}
                            </small>
                          </div>
                          <b className={"state s" + states.indexOf(p.State)}>
                            {p.State}
                          </b>
                          <div className="events">
                            {p.Events.length
                              ? p.Events.map((ev) => (
                                  <button
                                    key={ev.Index}
                                    onClick={() => {
                                      notify("");
                                      edit({
                                        ...ev,
                                        Name: p.Name,
                                        Day: report.Day,
                                        Today: report.Today,
                                      });
                                    }}
                                  >
                                    {ev.Action}
                                    <time>{ev.Time}</time>
                                    <b>
                                      {ev.History?.length
                                        ? "修正済み・履歴"
                                        : "修正"}
                                    </b>
                                  </button>
                                ))
                              : "この日の打刻はありません"}
                            <button
                              className="add"
                              onClick={() => open("add", p)}
                            >
                              ＋ 打刻追加
                            </button>
                          </div>
                        </article>
                      ))
                    )}
                  </section>
                </>
              )}
            </>
          )}
          <footer>
            {tab === 0 ? "5秒ごとに更新 ・ " : ""}ログインから5分で自動ロック
          </footer>
        </div>
      )}
    </div>
  );
}
