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
defineProps<{ id: number }>();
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
  <span class="badge" :style="{ color: colors[id - 1] || '#64748b' }"
    ><component :is="icons[id - 1] || Tag" :size="17"
  /></span>
</template>
