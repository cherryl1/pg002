<script setup lang="ts">
import {
  Utensils,
  ShoppingBag,
  Car,
  House,
  Gamepad2,
  HeartPulse,
  Gift,
  BriefcaseBusiness,
  Laptop,
  ChartNoAxesCombined,
  Tag,
} from "lucide-vue-next";
import { computed } from "vue";
import { cat } from "./api";
const props = defineProps<{ id: number }>();
const presets =
  "餐饮美食 购物消费 交通出行 居家生活 休闲娱乐 医疗健康 其他支出 工资薪金 兼职副业 投资收益".split(
    " ",
  );
const index = computed(() => {
  const category = cat(props.id);
  return category?.user_id === null ? presets.indexOf(category.name) : -1;
});
const icons = [
  Utensils,
  ShoppingBag,
  Car,
  House,
  Gamepad2,
  HeartPulse,
  Gift,
  BriefcaseBusiness,
  Laptop,
  ChartNoAxesCombined,
];
const colors = [
  "#ed9140",
  "#9670dc",
  "#508fe7",
  "#20a884",
  "#df739b",
  "#e46765",
  "#66859c",
  "#169c72",
  "#169c72",
  "#169c72",
];
</script>
<template>
  <span class="badge" :style="{ color: colors[index] || '#64748b' }"
    ><component :is="icons[index] || Tag" :size="17"
  /></span>
</template>
