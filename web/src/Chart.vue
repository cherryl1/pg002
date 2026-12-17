<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref, watchEffect } from "vue";
import { init, use } from "echarts/core";
import { LineChart, PieChart } from "echarts/charts";
import { TooltipComponent, GridComponent } from "echarts/components";
import { CanvasRenderer } from "echarts/renderers";
use([LineChart, PieChart, TooltipComponent, GridComponent, CanvasRenderer]);
const props = defineProps<{ option: Record<string, unknown> }>(),
  el = ref<HTMLElement>();
let dispose: () => void;
onMounted(() => {
  const chart = init(el.value!),
    observer = new ResizeObserver(() => chart.resize());
  observer.observe(el.value!);
  watchEffect(() => chart.setOption(props.option, true));
  dispose = () => {
    observer.disconnect();
    chart.dispose();
  };
});
onBeforeUnmount(() => dispose?.());
</script>
<template><div ref="el" class="min-w-0"></div></template>
