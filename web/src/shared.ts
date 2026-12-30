import { ref } from "vue";
export interface Bill {
  id: number;
  book_id: number;
  category_id: number;
  type: number;
  amount: number;
  date: string;
  remark: string;
}
export interface Category {
  id: number;
  name: string;
  type: number;
  user_id: number | null;
}
export interface Account {
  id: number;
  email: string;
  nickname: string;
  current: number;
  books: { id: number; name: string; remark: string }[];
  categories: Category[];
  bills: Bill[];
}
export const iso = (d = new Date()) =>
  [
    d.getFullYear(),
    String(d.getMonth() + 1).padStart(2, "0"),
    String(d.getDate()).padStart(2, "0"),
  ].join("-");
export const offset = (m: string, n: number) =>
  iso(new Date(+m.slice(0, 4), +m.slice(5) - 1 + n, 1)).slice(0, 7);
export const money = (v: number) =>
  (v / 100).toLocaleString("zh-CN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
export const month = ref(iso().slice(0, 7));
export const notice = ref("");
let timer: number;
export function toast(s: string) {
  notice.value = s;
  clearTimeout(timer);
  timer = window.setTimeout(() => (notice.value = ""), 2800);
}
