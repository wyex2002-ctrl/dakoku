export const cards = [
  { id: "DEMO-001", name: "山田 太郎" },
  { id: "DEMO-002", name: "佐藤 花子" },
  { id: "DEMO-003", name: "鈴木 健太" },
];
export const actions = ["出勤", "退勤", "休憩開始", "休憩終了"];
export type Punch = { card: string; action: number; time: number };
export function dateKey(time: number) {
  return new Date(time + 9 * 3600000).toISOString().slice(0, 10);
}
export function clock(time: number) {
  return new Date(time + 9 * 3600000).toISOString().slice(11, 19);
}
