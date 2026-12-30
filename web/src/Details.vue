<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { Download, ChevronLeft, ChevronRight } from "lucide-vue-next";
import Rows from "./Rows.vue";
import {
  user,
  bills,
  cat,
  toast,
  month,
  isDemo,
  book,
  useResource,
  request,
  type BillPage,
} from "./api";
const props = defineProps<{ monthly: boolean }>();
const emit = defineEmits(["edit", "remove", "batch"]);
const blank = {
  start: "",
  end: "",
  type: 0,
  category: 0,
  min: "",
  max: "",
  q: "",
};
const f = reactive({ ...blank });
if (props.monthly) {
  f.start = month.value + "-01";
  f.end =
    month.value +
    "-" +
    new Date(+month.value.slice(0, 4), +month.value.slice(5), 0).getDate();
}
const page = ref(1),
  selected = ref<number[]>([]),
  sort = ref("date"),
  desc = ref(true);
const filtered = computed(() =>
  bills.value
    .filter(
      (b) =>
        (!f.start || b.date >= f.start) &&
        (!f.end || b.date <= f.end) &&
        (!f.type || f.type === b.type) &&
        (!f.category || f.category === b.category_id) &&
        b.amount >= Math.round(+f.min * 100) &&
        (f.max === "" || b.amount <= Math.round(+f.max * 100)) &&
        [b.remark, cat(b.category_id)?.name ?? ""].some((s) =>
          s.toLowerCase().includes(f.q.trim().toLowerCase()),
        ),
    )
    .sort(
      (a, b) =>
        (desc.value ? -1 : 1) *
        ((sort.value === "date"
          ? a.date.localeCompare(b.date)
          : a.amount - b.amount) || a.id - b.id),
    ),
);
const endpoint = computed(() => {
  if (isDemo || !book.value) return "";
  const params = new URLSearchParams({
    page: String(page.value),
    page_size: "10",
    sort: sort.value,
    order: desc.value ? "desc" : "asc",
  });
  if (f.start) params.set("start_date", f.start);
  if (f.end) params.set("end_date", f.end);
  if (f.type) params.set("type", String(f.type));
  if (f.category) params.set("category_id", String(f.category));
  if (f.min !== "") params.set("min_amount", String(Math.round(+f.min * 100)));
  if (f.max !== "") params.set("max_amount", String(Math.round(+f.max * 100)));
  if (f.q.trim()) params.set("keyword", f.q.trim());
  return "/books/" + book.value.id + "/bills?" + params.toString();
});
const {
  data: result,
  error,
  retry,
} = useResource(
  () => endpoint.value,
  (path, signal) => request<BillPage>(path, "GET", undefined, signal),
  180,
);
const total = computed(() =>
  isDemo ? filtered.value.length : (result.value?.total ?? 0),
);
const pages = computed(() => Math.max(1, Math.ceil(total.value / 10)));
watch(result, (value) => {
  if (value && page.value > pages.value) page.value = pages.value;
});
const rows = computed(() =>
  isDemo
    ? filtered.value.slice((page.value - 1) * 10, page.value * 10)
    : (result.value?.items ?? []),
);
watch(f, () => {
  page.value = 1;
  selected.value = [];
});
watch(bills, () => {
  selected.value = [];
  page.value = Math.min(page.value, pages.value);
});
function order(key: string) {
  desc.value = sort.value === key ? !desc.value : true;
  sort.value = key;
  page.value = 1;
}
function download() {
  if (!filtered.value.length) return toast("暂无可导出的账单");
  const data = filtered.value.map((b) =>
    [
      b.date,
      b.type === 1 ? "收入" : "支出",
      cat(b.category_id)?.name ?? "未知分类",
      (b.amount / 100).toFixed(2),
      b.remark,
    ]
      .map(
        (s) =>
          '"' + s.replace(/^([\s]*[=+@-])/, "'$1").replaceAll('"', '""') + '"',
      )
      .join(","),
  );
  const a = document.createElement("a");
  a.href = URL.createObjectURL(
    new Blob(["\uFEFF日期,类型,分类,金额（元）,备注\r\n" + data.join("\r\n")], {
      type: "text/csv;charset=utf-8",
    }),
  );
  a.download = "账单明细.csv";
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
}
</script>
<template>
  <section class="p-5 mb-5 grid gap-4">
    <div class="flex gap-3 items-center">
      日期<input type="date" v-model="f.start" />至<input
        type="date"
        v-model="f.end"
      />
      <select v-model="f.type" @change="f.category = 0">
        <option :value="0">全部类型</option>
        <option :value="1">收入</option>
        <option :value="2">支出</option>
      </select>
      <select v-model="f.category">
        <option :value="0">全部分类</option>
        <option
          v-for="c in user.categories.filter(
            (c) => !f.type || c.type === f.type,
          )"
          :value="c.id"
        >
          {{ c.name }}
        </option>
      </select>
    </div>
    <div class="flex gap-3 items-center">
      金额<input
        class="w-36"
        type="number"
        min="0"
        placeholder="最低金额"
        v-model="f.min"
      />至<input
        class="w-36"
        type="number"
        min="0"
        placeholder="最高金额"
        v-model="f.max"
      /><input v-model="f.q" placeholder="搜索分类或备注" /><button
        class="btn"
        @click="Object.assign(f, blank)"
      >
        重置
      </button>
    </div>
  </section>
  <section v-if="error" class="empty">
    {{ error }}<button class="link mx-auto" @click="retry">重试</button>
  </section>
  <section v-else-if="!isDemo && !result" class="empty">正在加载账单…</section>
  <section v-else>
    <div class="bar p-5">
      <b>共 {{ total }} 笔</b>
      <div v-if="isDemo" class="flex gap-4 items-center">
        <template v-if="selected.length"
          >已选 {{ selected.length }} 笔<button
            class="link"
            @click="emit('batch', selected)"
          >
            批量改分类</button
          ><button class="text-red-500" @click="emit('remove', selected)">
            批量删除
          </button></template
        ><button class="btn" @click="download">
          <Download :size="16" />导出 CSV
        </button>
      </div>
    </div>
    <Rows
      detail
      v-model="selected"
      :rows="rows"
      :sort="sort"
      :desc="desc"
      @sort="order"
      @edit="emit('edit', $event)"
      @remove="emit('remove', $event)"
    />
    <div class="flex justify-end items-center gap-4 p-4">
      <button :disabled="page === 1" @click="page--"><ChevronLeft /></button
      >{{ page }} / {{ pages
      }}<button :disabled="page === pages" @click="page++">
        <ChevronRight />
      </button>
    </div>
  </section>
</template>
