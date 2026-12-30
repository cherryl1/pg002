import { computed, ref, shallowRef, watch } from "vue";
import { type Account, type Bill, type Category, toast } from "./shared";
import * as local from "./demo";
export { iso, month, offset, money, notice, toast, type Bill } from "./shared";

type Identity = Pick<Account, "id" | "email" | "nickname">;
type Book = Account["books"][number];
export type BillPage = {
  items: Bill[];
  total: number;
  page: number;
  page_size: number;
};
export const isDemo = new URLSearchParams(location.search).get("demo") === "1";
const online = ref<Account>();
export const user = computed(() => (isDemo ? local.user.value : online.value!));
export const book = computed(() =>
  user.value?.books.find((b) => b.id === user.value.current)!,
);
// 仅本地演示保留完整账单集，在线明细和统计分别向后端查询。
export const bills = computed(() =>
  isDemo && user.value ? local.bills.value : [],
);
export const cat = (id: number) =>
  user.value?.categories.find((c) => c.id === id);
const revision = ref(0);

class HttpError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}
export function message(error: unknown) {
  return error instanceof HttpError
    ? error.message
    : "请求失败，请检查后端服务和网络连接";
}

export async function request<T>(
  path: string,
  method = "GET",
  body?: object,
  signal?: AbortSignal,
): Promise<T> {
  const owner = online.value;
  const res = await fetch("/api/v1" + path, {
    method,
    signal,
    credentials: "same-origin",
    cache: "no-store",
    ...(body && {
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
  });
  if (!res.ok) {
    const detail = await res.json().catch(() => null);
    if (
      res.status === 401 &&
      owner &&
      online.value === owner &&
      !signal?.aborted
    ) {
      online.value = undefined;
      toast("登录已过期，请重新登录");
    }
    throw new HttpError(
      res.status,
      detail?.message || detail?.error || "服务暂时不可用，请检查 Go API",
    );
  }
  if (res.status === 204) return undefined as T;
  return res.json();
}

async function loadAccount(identity: Identity) {
  const [books, categories] = await Promise.all([
    request<Book[]>("/books"),
    request<Category[]>("/categories"),
  ]);
  if (!books.length) throw new HttpError(500, "没有可用账本，请重新加载");
  let current = books[0].id;
  try {
    const selected = Number(
      sessionStorage.getItem("qingzhang.book." + identity.id),
    );
    if (books.some((b) => b.id === selected)) current = selected;
  } catch {
    // 禁用浏览器存储时仍可使用在线账本。
  }
  online.value = {
    ...identity,
    books,
    categories,
    current,
    bills: [],
  };
}
export async function init() {
  if (isDemo) return local.init();
  try {
    await loadAccount(await request<Identity>("/me"));
  } catch (e) {
    if (!(e instanceof HttpError && e.status === 401)) throw e;
    online.value = undefined;
  }
}

// 账本、月份、筛选条件或页码改变时取消旧请求，防止旧响应覆盖当前页面。
export function useResource<T>(
  key: () => string,
  load: (key: string, signal: AbortSignal) => Promise<T>,
  delay = 0,
) {
  const data = shallowRef<T>();
  const error = ref("");
  const reload = ref(0);
  watch(
    [key, revision, reload],
    ([value], _, cleanup) => {
      if (isDemo || !value) return;
      const controller = new AbortController();
      data.value = undefined;
      error.value = "";
      const timer = window.setTimeout(async () => {
        try {
          const result = await load(value, controller.signal);
          if (!controller.signal.aborted) data.value = result;
        } catch (e) {
          if (!controller.signal.aborted) error.value = message(e);
        }
      }, delay);
      cleanup(() => {
        clearTimeout(timer);
        controller.abort();
      });
    },
    { immediate: true },
  );
  return { data, error, retry: () => reload.value++ };
}

const remote = {
  async login(email: string, password: string, nickname?: string) {
    const credentials = { email: email.trim(), password };
    if (nickname !== undefined) {
      await request("/register", "POST", { ...credentials, nickname });
    }
    try {
      await loadAccount(await request<Identity>("/login", "POST", credentials));
    } catch (e) {
      if (nickname !== undefined)
        throw new HttpError(500, "账号已创建，请切换到登录或刷新页面重试");
      throw e;
    }
    return true;
  },
  async session(id: 0 | 1) {
    if (id === 1) return false;
    await request("/logout", "POST");
    online.value = undefined;
    return true;
  },
  async profile(name: string, old: string, password: string) {
    const current = user.value;
    const renamed = name.trim() !== current.nickname;
    if (renamed) {
      await request("/me", "PATCH", { nickname: name.trim() });
      current.nickname = name.trim();
    }
    if (password) {
      try {
        await request("/password", "PUT", {
          old_password: old,
          new_password: password,
        });
      } catch (e) {
        if (renamed)
          throw new HttpError(400, "昵称已保存，修改密码失败。" + message(e));
        throw e;
      }
      online.value = undefined;
    }
    return true;
  },
  switchBook(id: number) {
    if (!user.value.books.some((b) => b.id === id)) return false;
    user.value.current = id;
    try {
      sessionStorage.setItem("qingzhang.book." + user.value.id, String(id));
    } catch {
      // 记忆当前选择失败不影响本次切换。
    }
    return true;
  },
  async save(b: Bill) {
    const { id, ...body } = b;
    await request(id ? "/bills/" + id : "/bills", id ? "PUT" : "POST", body);
    revision.value++;
    return true;
  },
  async batch(ids: number[], category?: number) {
    if (ids.length !== 1 || category !== undefined)
      throw new HttpError(400, "暂不支持批量操作");
    await request("/bills/" + ids[0], "DELETE");
    revision.value++;
    return true;
  },
  async rename(isBook: boolean, id: number, name: string, type: number) {
    const owner = user.value;
    const path = isBook ? "/books" : "/categories";
    name = name.trim();
    if (id) {
      await request(path + "/" + id, "PATCH", { name });
      const target = (isBook ? owner.books : owner.categories).find(
        (item) => item.id === id,
      );
      if (target) target.name = name;
    } else if (isBook) {
      owner.books.push(await request<Book>(path, "POST", { name }));
    } else {
      owner.categories.push(
        await request<Category>(path, "POST", { name, type }),
      );
    }
    return true;
  },
  async remove(isBook: boolean, id: number) {
    const owner = user.value;
    await request((isBook ? "/books/" : "/categories/") + id, "DELETE");
    if (isBook) {
      owner.books = owner.books.filter((b) => b.id !== id);
      if (owner.current === id) owner.current = owner.books[0].id;
    } else {
      owner.categories = owner.categories.filter((c) => c.id !== id);
    }
    return true;
  },
};

export const api = isDemo ? local.api : remote;
