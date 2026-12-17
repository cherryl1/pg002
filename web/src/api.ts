import { computed, ref } from "vue";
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
interface Account {
  id: number;
  email: string;
  nickname: string;
  hash: string;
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
function account(
  id: number,
  email: string,
  nickname: string,
  hash: string,
): Account {
  return {
    id,
    email,
    nickname,
    hash,
    current: 1,
    books: [{ id: 1, name: "日常账本", remark: "" }],
    categories:
      "餐饮美食 购物消费 交通出行 居家生活 休闲娱乐 医疗健康 其他支出 工资薪金 兼职副业 投资收益 其他收入"
        .split(" ")
        .map((name, i) => ({
          id: i + 1,
          name,
          user_id: null,
          type: i < 7 ? 2 : 1,
        })),
    bills: [],
  };
}
function demo() {
  const a = account(1, "demo@example.com", "林小满", "");
  a.books.push({ id: 2, name: "旅行账本", remark: "" });
  const notes = [
    "工作餐",
    "换季添衣",
    "地铁充值",
    "水电燃气费",
    "周末电影",
    "药店购药",
    "朋友生日礼物",
    "月度工资",
    "设计稿费",
    "基金分红",
  ];
  for (let k = 12; k >= 0; k--) {
    const m = offset(month.value, -k),
      last = k ? 28 : new Date().getDate();
    function add(day: number, c: number, v: number, r = notes[c - 1]!) {
      a.bills.push({
        id: a.bills.length + 1,
        book_id: 1,
        type: c >= 8 ? 1 : 2,
        category_id: c,
        date: m + "-" + String(Math.max(1, day)).padStart(2, "0"),
        amount: Math.round(v * 100),
        remark: r,
      });
    }
    const income = [15860, 12700, 16900, 10300, 14100, 9600, 11800],
      expense = [1, 0.72, 1.34, 0.85, 1.12, 0.54, 0.94];
    add(Math.min(last, 5), 8, income[k % 7]! - 2360);
    add(Math.min(last, 11), 9, 2360);
    for (let i = 0; i < 39 + (k % 6); i++) {
      const c = [1, 2, 3, 1, 4, 1, 5, 2, 3, 1, 6, 4, 1, 7][i % 14]!;
      add(
        1 + (i % Math.max(1, last - 2)),
        c,
        ([98, 175, 119, 154, 128, 79, 48][c - 1]! + ((i * 13) % 67)) *
          expense[k % 7]!,
        c === 1 ? ["超市采购", "同事聚餐", "家庭晚餐"][i % 3] : undefined,
      );
    }
    add(last - 1, 5, 68, "电影票");
    add(last - 1, 2, 299, "运动鞋");
    add(last, 9, 820, "插画稿费");
    add(last, 3, 26.5, "打车上班");
    add(last, 1, 38, "午餐 · 日式拉面");
  }
  return a;
}
const key = "qingzhang.v1";
const db = ref<{ session: number; users: Account[] }>({
  session: 0,
  users: [],
});
export const user = computed(() =>
  db.value.users.find((a) => a.id === db.value.session)!,
);
export const book = computed(() =>
  user.value.books.find((b) => b.id === user.value.current)!,
);
export const bills = computed(() =>
  user.value.bills
    .filter((b) => b.book_id === book.value.id)
    .sort((a, b) => b.date.localeCompare(a.date) || b.id - a.id),
);
export const cat = (id: number) =>
  user.value.categories.find((c) => c.id === id)!;
export const notice = ref("");
let timer: number;
export function toast(s: string) {
  notice.value = s;
  clearTimeout(timer);
  timer = window.setTimeout(() => (notice.value = ""), 2800);
}
export function init() {
  const data = localStorage.getItem(key);
  db.value = data ? JSON.parse(data) : { session: 1, users: [demo()] };
}
function commit(edit: (a: Account) => void) {
  const before = JSON.stringify(db.value);
  try {
    edit(user.value);
    localStorage.setItem(key, JSON.stringify(db.value));
    return true;
  } catch (e) {
    db.value = JSON.parse(before);
    toast(
      e instanceof Error && !(e instanceof DOMException)
        ? e.message
        : "无法保存，请检查浏览器存储空间",
    );
    return false;
  }
}
const next = (list: { id: number }[]) =>
  list.reduce((n, b) => Math.max(n, b.id + 1), 1);
function check(ok: unknown, message: string) {
  if (!ok) throw Error(message);
}
async function digest(s: string) {
  return Array.from(
    new Uint8Array(
      await crypto.subtle.digest("SHA-256", new TextEncoder().encode(s)),
    ),
  ).join("-");
}
export const api = {
  async login(email: string, password: string, nickname?: string) {
    email = email.trim().toLowerCase();
    const hash = await digest(email + password);
    return commit(() => {
      let a = db.value.users.find((u) => u.email === email);
      if (nickname !== undefined) {
        check(!a, "邮箱已注册");
        check(nickname.trim(), "请输入昵称");
        a = account(next(db.value.users), email, nickname.trim(), hash);
        db.value.users.push(a);
      } else check(a && a.hash === hash, "邮箱或密码错误");
      db.value.session = a!.id;
    });
  },
  session: (id: 0 | 1) => commit(() => (db.value.session = id)),
  async profile(name: string, old: string, password: string) {
    const current = await digest(user.value.email + old),
      hash = await digest(user.value.email + password);
    return commit((a) => {
      check(name.trim(), "请输入昵称");
      if (password) {
        check(a.hash === current, "原密码错误");
        a.hash = hash;
      }
      a.nickname = name.trim();
    });
  },
  switchBook: (id: number) =>
    commit((a) => {
      check(
        a.books.some((b) => b.id === id),
        "账本不存在",
      );
      a.current = id;
    }),
  save: (b: Bill) =>
    commit((a) => {
      check(
        b.amount > 0 &&
          Number.isSafeInteger(b.amount) &&
          b.date &&
          cat(b.category_id)?.type === b.type &&
          b.book_id === a.current,
        "请检查金额、日期和分类",
      );
      if (b.id) {
        const old = bills.value.find((v) => v.id === b.id);
        check(old, "账单不存在");
        Object.assign(old!, b);
      } else a.bills.push({ ...b, id: next(a.bills) });
    }),
  batch: (ids: number[], category?: number) =>
    commit((a) => {
      const rows = bills.value.filter((b) => ids.includes(b.id));
      check(rows.length === ids.length && ids.length, "账单不存在");
      if (category) {
        check(
          rows.every((b) => b.type === cat(category)?.type),
          "请选择相同收支类型的账单",
        );
        rows.forEach((b) => (b.category_id = category));
      } else a.bills = a.bills.filter((b) => !ids.includes(b.id));
    }),
  rename: (isBook: boolean, id: number, name: string, type: number) =>
    commit((a) => {
      name = name.trim();
      const list = isBook
        ? a.books
        : a.categories.filter((c) => c.type === type);
      check(
        name && !list.some((x) => x.name === name && x.id !== id),
        "名称不能为空或重复",
      );
      if (id) {
        const item = list.find((x) => x.id === id);
        check(
          item && (!("user_id" in item) || item.user_id),
          "仅可修改自定义分类或已有账本",
        );
        item!.name = name;
      } else if (isBook) a.books.push({ id: next(a.books), name, remark: "" });
      else
        a.categories.push({
          id: next(a.categories),
          type,
          name,
          user_id: a.id,
        });
    }),
  remove: (isBook: boolean, id: number) =>
    commit((a) => {
      if (isBook) {
        check(a.books.length > 1, "请至少保留一个账本");
        check(!a.bills.some((b) => b.book_id === id), "仅可删除空账本");
        a.books = a.books.filter((b) => b.id !== id);
        if (a.current === id) a.current = a.books[0]!.id;
      } else {
        check(cat(id)?.user_id, "预设分类不可删除");
        check(!a.bills.some((b) => b.category_id === id), "已有账单使用该分类");
        a.categories = a.categories.filter((c) => c.id !== id);
      }
    }),
};
