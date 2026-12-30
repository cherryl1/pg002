<script setup lang="ts">
import { ref, onMounted, watch, nextTick } from "vue";
import {
  Layers,
  LayoutDashboard,
  ReceiptText,
  Shapes,
  BookOpen,
  Settings,
  ChevronsUpDown,
  ChevronLeft,
  ChevronRight,
  CalendarDays,
  Plus,
  X,
  Pencil,
  Trash2,
  Check,
  BookMarked,
} from "lucide-vue-next";
import {
  api,
  isDemo,
  message,
  user,
  book,
  bills,
  month,
  offset,
  init,
  notice,
  toast,
  iso,
  type Bill,
} from "./api";
import Overview from "./Overview.vue";
import Details from "./Details.vue";
import Entry from "./Entry.vue";
import Badge from "./Badge.vue";
import Account from "./Account.vue";
const pages = ["数据概览", "账单明细", "分类管理", "账本管理", "个人设置"];
const page = ref(0),
  ready = ref(false),
  failed = ref(""),
  busy = ref(false),
  menu = ref(false),
  monthly = ref(false),
  type = ref(2);
const modal = ref(""),
  dialog = ref<HTMLDialogElement>(),
  editing = ref<Bill>(),
  name = ref(""),
  target = ref(0),
  ids = ref<number[]>([]),
  category = ref(0),
  picker = ref<HTMLInputElement>();
async function start() {
  failed.value = "";
  try {
    await init();
    ready.value = true;
  } catch (e) {
    failed.value = isDemo
      ? "本地数据读取失败，请检查浏览器存储权限"
      : message(e);
  }
}
onMounted(start);
watch(
  () => user.value?.id,
  () => {
    page.value = 0;
    close();
    menu.value = monthly.value = false;
    editing.value = undefined;
    ids.value = [];
    month.value = iso().slice(0, 7);
  },
);
function go(i: number, limit = false) {
  monthly.value = limit;
  page.value = i;
  menu.value = false;
  window.scrollTo(0, 0);
}
function show(title: string) {
  modal.value = title;
  nextTick(() => dialog.value?.showModal());
}
function close() {
  dialog.value?.close();
  modal.value = "";
}
function entry(b?: Bill) {
  editing.value = b;
  show(b ? "编辑账单" : "记一笔");
}
function manage(id = 0, n = "", remove = false) {
  name.value = n;
  target.value = id;
  show(
    (remove ? "删除" : id ? "重命名" : "新增") +
      (page.value === 3 ? "账本" : "分类"),
  );
}
function batch(list: number[], remove = false) {
  if (!isDemo && (!remove || list.length !== 1)) return;
  ids.value = list;
  if (!remove) {
    const rows = bills.value.filter((b) => list.includes(b.id));
    if (new Set(rows.map((b) => b.type)).size !== 1)
      return toast("请选择相同收支类型的账单");
    type.value = rows[0]!.type;
    category.value = rows[0]!.category_id;
  }
  show(remove ? "删除账单" : "批量修改分类");
}
async function submit() {
  if (busy.value) return;
  busy.value = true;
  try {
    const remove = modal.value.startsWith("删除"),
      isBook = page.value === 3;
    const ok = await (page.value === 1
      ? api.batch(ids.value, remove ? undefined : category.value)
      : remove
        ? api.remove(isBook, target.value)
        : api.rename(isBook, target.value, name.value, type.value));
    if (ok) {
      close();
      toast(remove ? "已删除" : "已保存");
    }
  } catch (e) {
    toast(message(e));
  } finally {
    busy.value = false;
  }
}
function switchTo(id: number) {
  if (api.switchBook(id)) {
    menu.value = false;
    monthly.value = false;
    toast("已切换至" + book.value.name);
  }
}
</script>
<template>
  <div v-if="failed" class="empty">
    <p role="alert">{{ failed }}</p>
    <div class="flex justify-center items-center gap-4 mt-5">
      <button class="primary" @click="start">重新连接</button>
      <a class="link" :href="isDemo ? './' : '?demo=1'">{{
        isDemo ? "返回在线版" : "打开本地演示"
      }}</a>
    </div>
  </div>
  <div v-else-if="!ready" class="empty">正在加载账本…</div>
  <div v-else-if="!user" class="grid place-items-center min-h-screen">
    <Account />
  </div>
  <template v-else>
    <aside>
      <div class="flex items-center gap-3 text-[23px] font-bold px-3 mb-8">
        <span class="logo"><Layers :size="23" /></span>轻账
        <a v-if="isDemo" class="link text-xs" href="./">演示中 · 返回在线版</a>
      </div>
      <div class="relative mb-7">
        <button class="btn w-full !justify-start !py-3" @click="menu = !menu">
          <BookMarked :size="18" class="text-emerald-700" /><b
            class="truncate"
            >{{ book.name }}</b
          ><ChevronsUpDown class="ml-auto" :size="16" />
        </button>
        <template v-if="menu"
          ><div class="fixed inset-0 z-10" @click="menu = false" />
          <section
            class="absolute top-full mt-1 w-full z-20 p-1 !shadow-lg max-h-80 overflow-auto"
          >
            <button class="nav" v-for="b in user.books" @click="switchTo(b.id)">
              <span class="truncate">{{ b.name }}</span><Check
                v-if="b.id === book.id"
                :size="16"
              /></button
            ><button class="nav" @click="go(3)">
              <BookOpen :size="17" />管理账本
            </button>
          </section></template
        >
      </div>
      <button
        v-for="(icon, i) in [LayoutDashboard, ReceiptText, Shapes, BookOpen]"
        class="nav"
        :class="{ active: page === i }"
        @click="go(i)"
      >
        <component :is="icon" :size="19" />{{ pages[i] }}
      </button>
      <button
        class="mt-auto border-t border-gray-100 pt-5 !justify-start px-1"
        @click="go(4)"
        title="个人设置"
      >
        <span class="avatar">{{ user.nickname.slice(-1) }}</span><span
          class="text-left min-w-0"
          ><b class="block truncate">{{ user.nickname }}</b
          ><small class="block text-gray-500 truncate">{{
            user.email
          }}</small></span
        ><Settings :size="18" class="ml-auto text-gray-500" />
      </button>
    </aside>
    <main>
      <header class="bar mb-6 h-10">
        <div class="flex items-center gap-6">
          <h1>{{ pages[page] }}</h1>
          <div class="flex items-center date" v-if="page === 0">
            <button title="上个月" @click="month = offset(month, -1)">
              <ChevronLeft :size="16" /></button
            ><button @click="picker?.showPicker()">
              <CalendarDays :size="16" />{{ month.slice(0, 4) }}年{{
                +month.slice(5)
              }}月</button
            ><input
              class="absolute opacity-0 pointer-events-none !w-1"
              type="month"
              ref="picker"
              :value="month"
              @change="month = picker?.value || month"
            /><button title="下个月" @click="month = offset(month, 1)">
              <ChevronRight :size="16" />
            </button>
          </div>
        </div>
        <button
          v-if="page < 4"
          class="primary"
          @click="page < 2 ? entry() : manage()"
        >
          <Plus :size="19" />{{
            page < 2 ? "记一笔" : page === 2 ? "新增分类" : "新增账本"
          }}
        </button>
      </header>
      <div :key="page" class="enter">
        <Overview v-if="page === 0" @edit="entry" @more="go(1, true)" />
        <Details
          v-else-if="page === 1"
          :key="book.id + String(monthly)"
          :monthly="monthly"
          @edit="entry"
          @batch="batch"
          @remove="batch($event, true)"
        />
        <section v-else-if="page === 2" class="p-6">
          <div class="tabs w-60 mb-5">
            <button
              v-for="t in [2, 1]"
              :class="{ active: type === t }"
              @click="type = t"
            >
              {{ t === 2 ? "支出" : "收入" }}分类
            </button>
          </div>
          <div class="grid grid-cols-3 gap-4">
            <div
              v-for="c in user.categories.filter((c) => c.type === type)"
              class="item"
            >
              <Badge :id="c.id" /><b>{{ c.name }}</b
              ><small class="ml-auto text-gray-500">{{
                c.user_id ? "自定义" : "预设"
              }}</small
              ><template v-if="c.user_id"
                ><button title="编辑" @click="manage(c.id, c.name)">
                  <Pencil :size="16" /></button
                ><button title="删除" @click="manage(c.id, c.name, true)">
                  <Trash2 :size="16" /></button
              ></template>
            </div>
          </div>
        </section>
        <section v-else-if="page === 3" class="p-6 grid gap-3">
          <div class="item" v-for="b in user.books">
            <BookMarked class="text-emerald-600" /><b>{{ b.name }}</b
            ><span v-if="isDemo" class="text-gray-500"
              >{{
                user.bills.filter((x) => x.book_id === b.id).length
              }}
              笔</span
            ><span class="ml-auto pill" v-if="b.id === book.id">当前账本</span
            ><button v-else class="ml-auto link" @click="switchTo(b.id)">
              切换</button
            ><button @click="manage(b.id, b.name)">重命名</button
            ><button @click="manage(b.id, b.name, true)">删除</button>
          </div>
        </section>
        <Account v-else />
      </div>
    </main>
    <dialog
      ref="dialog"
      @cancel.prevent="!busy && close()"
      @click.self="!busy && close()"
    >
      <div class="p-7" v-if="modal">
        <div class="bar mb-6">
          <h2>{{ modal }}</h2>
          <button :disabled="busy" @click="close"><X :size="20" /></button>
        </div>
        <Entry
          v-if="['记一笔', '编辑账单'].includes(modal)"
          :bill="editing"
          @busy="busy = $event"
          @close="close"
        />
        <form v-else class="grid gap-6" @submit.prevent="submit">
          <p v-if="modal.startsWith('删除')">
            确定删除{{
              page === 1 ? ids.length + " 笔账单" : "「" + name + "」"
            }}吗？此操作无法撤销。
          </p>
          <select v-else-if="page === 1" v-model="category">
            <option
              v-for="c in user.categories.filter((c) => c.type === type)"
              :value="c.id"
            >
              {{ c.name }}
            </option>
          </select>
          <input
            v-else
            required
            autofocus
            v-model="name"
            :maxlength="isDemo ? (page === 2 ? 6 : 16) : 100"
            placeholder="请输入名称"
          />
          <div class="flex justify-end gap-3">
            <button type="button" class="btn" :disabled="busy" @click="close">
              取消</button
            ><button
              :disabled="busy"
              class="primary"
              :class="{ '!bg-red-600': modal.startsWith('删除') }"
            >
              确认
            </button>
          </div>
        </form>
      </div>
      <div class="toast" v-if="notice">{{ notice }}</div>
    </dialog>
  </template>
  <div v-if="notice && !modal" class="toast">{{ notice }}</div>
</template>
