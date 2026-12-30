<script setup lang="ts">
import { ref, computed } from "vue";
import {
  ArrowDownLeft,
  ArrowUpRight,
  Wallet,
  ReceiptText,
  ChevronRight,
  TrendingUp,
  TrendingDown,
} from "lucide-vue-next";
import {
  bills,
  month,
  offset,
  money,
  user,
  book,
  isDemo,
  request,
  useResource,
  type BillPage,
} from "./api";
import Chart from "./Chart.vue";
import Rows from "./Rows.vue";
defineEmits(["more", "edit"]);
const range = ref(6);
type Summary = {
  income: number;
  expense: number;
  balance: number;
  bill_count: number;
};
type TrendPoint = { date: string; income: number; expense: number };
type Group = { name: string; total: number };
const {
  data: overview,
  error,
  retry,
} = useResource(
  () =>
    !isDemo && book.value
      ? [book.value.id, month.value, range.value].join("/")
      : "",
  async (key, signal) => {
    const [id, m, months] = key.split("/");
    const last = new Date(+m.slice(0, 4), +m.slice(5), 0).getDate();
    const get = <T,>(path: string) =>
      request<T>("/books/" + id + path, "GET", undefined, signal);
    const [now, previous, points, groups, recent] = await Promise.all([
      get<Summary>("/statistics/monthly?month=" + m),
      get<Summary>("/statistics/monthly?month=" + offset(m, -1)),
      get<TrendPoint[]>("/statistics/trend?month=" + m + "&range=" + months),
      get<Group[]>("/statistics/categories?month=" + m),
      get<BillPage>(
        "/bills?start_date=" +
          m +
          "-01&end_date=" +
          m +
          "-" +
          last +
          "&page_size=5&sort=date&order=desc",
      ),
    ]);
    return { now, previous, points, groups, recent: recent.items };
  },
);
function values(s: Summary) {
  return [s.income, s.expense, s.balance, s.bill_count];
}
function stats(m: string) {
  const rows = bills.value.filter((b) => b.date.startsWith(m));
  const sum = (t: number) =>
    rows.reduce((n, b) => n + (b.type === t ? b.amount : 0), 0);
  return [sum(1), sum(2), sum(1) - sum(2), rows.length];
}
const current = computed(() =>
  bills.value.filter((b) => b.date.startsWith(month.value)),
);
const history = computed(() =>
  Array.from({ length: 13 }, (_, i) => {
    const m = offset(month.value, i - 12);
    return { m, data: stats(m) };
  }),
);
const colors = ["#14a67c", "#f18564", "#548bec", "#9574dd"];
const cards = computed(() =>
  ["本月收入", "本月支出", "本月结余", "记账笔数"].map((title, i) => {
    const remote = overview.value;
    const data = isDemo
      ? history.value.map((h) => h.data[i])
      : i === 3
        ? []
        : (remote?.points.map(
            (p) => [p.income, p.expense, p.income - p.expense][i],
          ) ?? []);
    const v = remote ? values(remote.now)[i] : (data.at(-1) ?? 0);
    const prev = remote ? values(remote.previous)[i] : (data.at(-2) ?? 0);
    return {
      title,
      icon: [ArrowDownLeft, ArrowUpRight, Wallet, ReceiptText][i],
      v,
      change: prev ? Math.abs(((v - prev) / prev) * 100).toFixed(1) + "%" : "—",
      up: v >= prev,
      color: colors[i],
      data,
    };
  }),
);
const trend = computed(() => {
  const daily = !range.value;
  const points = !isDemo
    ? (overview.value?.points ?? []).map((p) => ({
        m: daily
          ? Number(p.date.slice(8)) + "日"
          : Number(p.date.slice(5)) + "月",
        data: [p.income, p.expense],
      }))
    : daily
      ? Array.from(
          {
            length: new Date(
              +month.value.slice(0, 4),
              +month.value.slice(5),
              0,
            ).getDate(),
          },
          (_, i) => ({
            m: i + 1 + "日",
            data: stats(month.value + "-" + String(i + 1).padStart(2, "0")),
          }),
        )
      : history.value
          .slice(-range.value)
          .map((h) => ({ ...h, m: +h.m.slice(5) + "月" }));
  return {
    tooltip: {
      trigger: "axis",
      valueFormatter: (n: number) => "¥" + money(Math.round(n * 100)),
    },
    grid: { left: 6, right: 21, top: 18, bottom: 6, containLabel: true },
    xAxis: {
      type: "category",
      data: points.map((p) => p.m),
      boundaryGap: false,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: { color: "#889299", margin: 16 },
    },
    yAxis: {
      type: "value",
      splitNumber: 4,
      axisLabel: { color: "#889299", margin: 14 },
      splitLine: { lineStyle: { type: "dashed", color: "#e8ecee" } },
    },
    series: ["收入", "支出"].map((name, i) => ({
      name,
      type: "line",
      smooth: 0.34,
      symbol: "circle",
      symbolSize: daily ? 4 : 8,
      itemStyle: { color: "white", borderColor: colors[i], borderWidth: 2 },
      lineStyle: { color: colors[i], width: 2.6 },
      color: colors[i],
      areaStyle: { color: fade(colors[i]!) },
      data: points.map((p) => p.data[i]! / 100),
    })),
  };
});
function fade(c: string) {
  return {
    type: "linear",
    x: 0,
    y: 0,
    x2: 0,
    y2: 1,
    colorStops: [
      { offset: 0, color: c + "42" },
      { offset: 1, color: c + "00" },
    ],
  };
}
const palette = [
  "#22b18a",
  "#6399ef",
  "#ffb45c",
  "#9c87ea",
  "#fa8c81",
  "#c1cbd7",
];
const groups = computed(() => {
  let list = !isDemo
    ? (overview.value?.groups ?? []).map((g) => ({
        name: g.name,
        value: g.total,
      }))
    : user.value.categories
        .filter((c) => c.type === 2)
        .map((c) => ({
          name: c.name,
          value: current.value.reduce(
            (s, b) => s + (b.category_id === c.id ? b.amount : 0),
            0,
          ),
        }))
        .filter((x) => x.value)
        .sort((a, b) => b.value - a.value);
  if (list.length > 6)
    list = [
      ...list.slice(0, 5),
      { name: "其他", value: list.slice(5).reduce((v, x) => v + x.value, 0) },
    ];
  return list;
});
</script>
<template>
  <section v-if="error" class="empty">
    {{ error }}<button class="link mx-auto" @click="retry">重试</button>
  </section>
  <section v-else-if="!isDemo && !overview" class="empty">
    正在加载收支数据…
  </section>
  <template v-else>
    <div class="grid grid-cols-4 gap-5">
      <section v-for="(c, i) in cards" class="metric relative" :key="i">
        <div class="flex items-center gap-2.5 text-[#505c65] font-medium">
          <span class="badge" :style="{ color: c.color }"
            ><component :is="c.icon" :size="19" /></span
          >{{ c.title }}
        </div>
        <div
          class="text-[clamp(24px,1.9vw,34px)] tracking-tight font-semibold my-3 break-all leading-tight"
        >
          {{ i === 3 ? c.v : "¥" + money(c.v) }}
          <small v-if="i === 3" class="text-sm">笔</small>
        </div>
        <div class="flex items-center gap-1 text-xs text-slate-500">
          较上月
          <span
            class="flex items-center gap-1 font-medium"
            :style="{ color: c.up ? '#109873' : '#e97755' }"
            ><component
              v-if="c.change !== '—'"
              :is="c.up ? TrendingUp : TrendingDown"
              :size="15"
            />{{ c.change }}</span
          >
        </div>
        <Chart
          v-if="c.data.length"
          class="absolute right-5 bottom-4 w-[32%] h-10"
          :option="{
            grid: { left: 1, right: 1, bottom: 1, top: 4 },
            xAxis: { type: 'category', show: false, boundaryGap: false },
            yAxis: { show: false, scale: true },
            series: [
              {
                type: 'line',
                smooth: 0.35,
                symbol: 'none',
                color: c.color,
                areaStyle: { color: fade(c.color!) },
                data: c.data,
              },
            ],
          }"
        />
      </section>
    </div>
    <div class="grid grid-cols-[1.35fr_1fr] gap-5 my-5">
      <section class="p-6 min-w-0">
        <div class="bar">
          <h2>收支趋势</h2>
          <div class="flex items-center gap-5 text-[13px]">
            <span><i :style="{ background: colors[0] }" />收入</span
            ><span><i :style="{ background: colors[1] }" />支出</span
            ><select v-model="range">
              <option :value="6">近6个月</option>
              <option :value="12">近12个月</option>
              <option :value="0">本月每日</option>
            </select>
          </div>
        </div>
        <Chart class="h-[clamp(220px,17vw,310px)] mt-5" :option="trend" />
      </section>
      <section class="p-6">
        <h2 class="leading-8">支出分类占比</h2>
        <div
          v-if="groups.length"
          class="flex gap-[6%] items-center mt-5 h-[clamp(220px,17vw,310px)]"
        >
          <div class="relative w-[46%] h-full grid place-items-center">
            <Chart
              class="absolute inset-0"
              :option="{
                color: palette,
                tooltip: {
                  trigger: 'item',
                  renderMode: 'richText',
                  valueFormatter: money,
                },
                series: [
                  {
                    type: 'pie',
                    radius: ['68%', '94%'],
                    label: { show: false },
                    itemStyle: {
                      borderColor: '#fff',
                      borderWidth: 3,
                      borderRadius: 4,
                    },
                    data: groups,
                  },
                ],
              }"
            />
            <div
              class="text-center pointer-events-none z-10 text-gray-500 text-xs"
            >
              总支出<strong
                class="block text-gray-900 text-[clamp(15px,1.3vw,23px)] mt-2"
                >¥{{ money(cards[1]!.v) }}</strong
              >
            </div>
          </div>
          <div class="flex-1 grid gap-4 min-w-0">
            <div class="bar" v-for="(g, i) in groups">
              <span class="truncate"
                ><i :style="{ background: palette[i] }" />{{ g.name }}</span
              ><b>{{ ((100 * g.value) / cards[1]!.v).toFixed(1) }}%</b>
            </div>
          </div>
        </div>
        <div v-else class="empty">本月暂无支出</div>
      </section>
    </div>
    <section>
      <div class="bar px-6 py-4">
        <h2>最近账单</h2>
        <button class="link" @click="$emit('more')">
          查看全部 <ChevronRight :size="15" />
        </button>
      </div>
      <Rows
        :rows="isDemo ? current.slice(0, 5) : (overview?.recent ?? [])"
        @edit="$emit('edit', $event)"
      />
    </section>
  </template>
</template>
