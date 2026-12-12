import React, { useState, useEffect, useRef } from "react";
import { actions } from "../app/model";
import {
  FileSpreadsheet,
  UserPlus,
  DatabaseBackup,
  TriangleAlert,
} from "lucide-react";

export async function api(body, signal) {
  const download = ["excel", "backup"].includes(body.Op);
  const r = await fetch("/admin", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
    signal: signal || AbortSignal.timeout(30000),
  });
  if (r.ok && download) {
    const link = document.createElement("a");
    link.href = URL.createObjectURL(await r.blob());
    link.download =
      body.Op === "excel"
        ? "Dakoku-" + body.Month + ".xlsx"
        : "Dakoku-backup-" + body.Day + ".json";
    link.click();
    setTimeout(() => URL.revokeObjectURL(link.href), 30000);
    return;
  }
  const data = await r.json();
  if (!r.ok) throw Object.assign(new Error(data.Error), { status: r.status });
  return data;
}

const titles = {
  rename: "氏名変更",
  lost: "紛失・利用停止",
  retire: "退職",
  resume: "利用再開",
  replace: "カード交換",
  register: "カード登録",
  add: "打刻追加",
};
const notes = {
  lost: "このカードの利用を停止します。勤務記録は残ります。",
  retire: "カードを停止し、勤務記録は残します。",
  resume:
    "現在のカードを再び利用可能にします。紛失したカードの場合は、先に回収してください。",
  replace:
    "未登録の新しいカードを使用してください。交換後、古いカードは使用できません。",
  register: "社員名を入力し、カードを離した状態で開始してください。",
  rename: "過去の記録にも変更後の氏名が表示されます。",
};
export function Operation({ item, session, cancel, saved }) {
  const { op, person, day, today } = item;
  const [busy, wait] = useState(false),
    [error, alert] = useState(""),
    [pair, toggle] = useState(false);
  const ref = useRef(null),
    scan = useRef(null);
  const card = op === "register" || op === "replace";
  useEffect(() => {
    ref.current.showModal();
    return () => scan.current?.abort();
  }, []);
  async function submit(e) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const body = {
      Op: op,
      Token: session,
      Name: person?.Name,
      NewName: form.get("newName") || "",
    };
    if (op === "add") {
      body.Reason = form.get("reason");
      body.Items = (pair ? [0, 1] : [0]).map((i) => ({
        Action: Number(form.get("type" + i)),
        Time: form.get("time" + i),
        Date: form.get("date" + i),
      }));
    }
    if (card) scan.current = new AbortController();
    wait(true);
    alert("");
    try {
      await api(body, scan.current?.signal);
      saved(titles[op] + "が完了しました", body.Items?.[0].Date);
    } catch (err) {
      alert(
        err.status
          ? err.message
          : err.name === "AbortError"
            ? "キャンセルしました"
            : "接続を確認して、登録状況をご確認ください",
      );
      wait(false);
    }
  }
  return (
    <dialog
      ref={ref}
      className="editor"
      aria-label={titles[op]}
      onCancel={(e) => {
        e.preventDefault();
        if (!busy) cancel();
      }}
    >
      <h2>{titles[op]}</h2>
      {person && <h3>{person.Name} さん</h3>}
      {notes[op] && <div className="prior">{notes[op]}</div>}
      <form onSubmit={submit}>
        {(op === "register" || op === "rename") && (
          <label>
            氏名
            <input
              name="newName"
              maxLength={32}
              required
              defaultValue={person?.Name}
            />
          </label>
        )}
        {op === "add" && (
          <>
            {(pair ? [0, 1] : [0]).map((i) => (
              <div key={i} className="add-row">
                <label>
                  種別
                  <select name={"type" + i} defaultValue={i}>
                    {actions.map((a, n) => (
                      <option value={n} key={a}>
                        {a}
                      </option>
                    ))}
                  </select>
                </label>
                <label>
                  日付
                  <input
                    name={"date" + i}
                    type="date"
                    defaultValue={day}
                    max={today}
                    required
                  />
                </label>
                <label>
                  時刻
                  <input type="time" step="1" name={"time" + i} required />
                </label>
              </div>
            ))}
            <button
              type="button"
              className="pair"
              onClick={() => toggle(!pair)}
            >
              {pair
                ? "2件目を取り消す"
                : "＋ もう1件追加（勤務・休憩の開始と終了）"}
            </button>
            <label>
              追加理由（必須）
              <input
                required
                name="reason"
                maxLength={100}
                placeholder="例：退勤の打刻忘れ"
              />
            </label>
          </>
        )}
        {busy && card && (
          <div role="status" className="saved">
            ICカードをタッチしてください
          </div>
        )}
        {error && <p role="alert">{error}</p>}
        <div className="fields">
          <button
            type="button"
            disabled={busy && !card}
            onClick={() => (busy ? scan.current.abort() : cancel())}
          >
            キャンセル
          </button>
          <button className="touch" disabled={busy}>
            {busy ? "処理中…" : card ? "読み取り開始" : titles[op] + "を確定"}
          </button>
        </div>
      </form>
    </dialog>
  );
}

export function Staff({ report, open }) {
  return (
    <section className="panel list staff">
      <div className="bar">
        <h2>社員・カード管理</h2>
        <button onClick={() => open("register")}>
          <UserPlus size={20} />
          カード登録
        </button>
      </div>
      {report.People.map((p) => (
        <article key={p.Name}>
          <strong>{p.Name}</strong>
          <b className={p.Status === "有効" ? "state s0" : "state s1"}>
            {p.Status}
          </b>
          <div className="bar">
            {[
              "rename",
              ...(p.Status === "退職"
                ? ["resume"]
                : [
                    "replace",
                    p.Status === "紛失" ? "resume" : "lost",
                    "retire",
                  ]),
            ].map((op) => (
              <button key={op} onClick={() => open(op, p)}>
                {titles[op]}
              </button>
            ))}
          </div>
        </article>
      ))}
      {report.People.length === 0 && <p>カードを登録してください</p>}
    </section>
  );
}
export function Alerts({ people, open }) {
  const flags = people.filter((p) => p.Notice);
  if (!flags.length) return null;
  return (
    <section className="flags">
      <strong>
        <TriangleAlert size={20} />
        打刻漏れの可能性（現在）
      </strong>
      {flags.map((p) => (
        <div key={p.Name}>
          <b>{p.Name}</b>
          {p.Notice}
          <button onClick={() => open("add", p)}>打刻追加</button>
        </div>
      ))}
    </section>
  );
}
export function Monthly({ session, today }) {
  const [month, set] = useState(today.slice(0, 7)),
    [data, show] = useState(null),
    [error, alert] = useState(""),
    [filter, select] = useState("");
  useEffect(() => {
    if (!month) return;
    let active = true;
    show(null);
    select("");
    alert("");
    api({ Op: "month", Token: session, Month: month })
      .then((r) => {
        if (active) show(r);
      })
      .catch(() => {
        if (active) alert("再ログインしてお試しください");
      });
    return () => {
      active = false;
    };
  }, [month, session]);
  return (
    <section className="panel list monthly">
      <div className="bar">
        <h2>月次集計</h2>
        <input
          aria-label="対象月"
          type="month"
          value={month}
          max={today.slice(0, 7)}
          onChange={(e) => {
            if (e.target.value) set(e.target.value);
          }}
        />
        <button
          disabled={!data}
          onClick={() =>
            api({ Op: "excel", Token: session, Month: month }).catch(() =>
              alert("Excelを保存できません"),
            )
          }
        >
          <FileSpreadsheet size={20} />
          Excel出力
        </button>
      </div>
      <div className="sub">
        出勤日基準・日本時間 ｜
        退勤済みの勤務のみ集計。実働は休憩を除いた時間です。
      </div>
      {error && <p role="alert">{error}</p>}
      {data && (
        <>
          <div className="sheet">
            <table>
              <thead>
                <tr>
                  {["氏名", "出勤日数", "実働時間", "休憩時間", "未退勤"].map(
                    (x) => (
                      <th key={x}>{x}</th>
                    ),
                  )}
                </tr>
              </thead>
              <tbody>
                {data.People.map((p) => (
                  <tr key={p.Name}>
                    <td>
                      <button onClick={() => select(p.Name)}>{p.Name}</button>
                    </td>
                    <td>{p.Days} 日</td>
                    <td>{p.Work}</td>
                    <td>{p.Break}</td>
                    <td>{p.Pending} 件</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div className="bar">
            <h3>{filter || "全員"}の勤務明細</h3>
            {filter && <button onClick={() => select("")}>全員を表示</button>}
          </div>
          <div className="sheet">
            <table>
              <thead>
                <tr>
                  {["出勤日", "氏名", "出勤", "退勤日時", "実働", "休憩"].map(
                    (x) => (
                      <th key={x}>{x}</th>
                    ),
                  )}
                </tr>
              </thead>
              <tbody>
                {data.Shifts.filter((s) => !filter || s.Name === filter).map(
                  (s, i) => (
                    <tr key={i}>
                      <td>{s.Day}</td>
                      <td>{s.Name}</td>
                      <td>{s.Start}</td>
                      <td>{s.End || s.Note}</td>
                      <td>{s.Work || "—"}</td>
                      <td>{s.Break || "—"}</td>
                    </tr>
                  ),
                )}
              </tbody>
            </table>
          </div>
          {!data.Shifts.some((s) => !filter || s.Name === filter) && (
            <p>勤務記録はありません</p>
          )}
        </>
      )}
    </section>
  );
}

export function Backups({ session, report }) {
  const [error, alert] = useState("");
  return (
    <section className="panel list backup">
      <h2>バックアップ</h2>
      <div className="saved">
        {report.Backup || "初回のデータ保存後に自動で作成されます"}
      </div>
      <div>
        変更のたびに当日分を更新し、直近30日分をこのパソコンに保存します。故障に備えて別の安全なドライブにも保存してください。
      </div>
      <code>%LOCALAPPDATA%\Dakoku-Trial\backups</code>
      <button
        className="touch"
        onClick={() =>
          api({ Op: "backup", Token: session, Day: report.Today }).catch(() =>
            alert("保存できません。再ログインしてください"),
          )
        }
      >
        <DatabaseBackup />
        バックアップをダウンロード
      </button>
      {error && <p role="alert">{error}</p>}
      <small>
        社員名・カードの照合情報・勤怠記録が含まれます。管理者PINは含まれません。
      </small>
    </section>
  );
}
