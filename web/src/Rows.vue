<script setup lang="ts">
import { Pencil, Trash2, ArrowUpDown } from "lucide-vue-next";
import { cat, money, isDemo, type Bill } from "./api";
import Badge from "./Badge.vue";
defineProps<{
  rows: Bill[];
  detail?: boolean;
  sort?: string;
  desc?: boolean;
}>();
defineEmits(["edit", "remove", "sort"]);
const selected = defineModel<number[]>({ default: () => [] });
</script>
<template>
  <table>
    <thead>
      <tr>
        <th v-if="detail && isDemo" class="w-12">
          <input
            type="checkbox"
            aria-label="选择本页"
            :checked="
              !!rows.length && rows.every((b) => selected.includes(b.id))
            "
            @change="
              selected = rows.every((b) => selected.includes(b.id))
                ? selected.filter((id) => !rows.some((b) => b.id === id))
                : [...new Set([...selected, ...rows.map((b) => b.id)])]
            "
          />
        </th>
        <th class="w-[19%]">分类</th>
        <th class="w-[13%]">类型</th>
        <th class="w-[19%]">
          <button v-if="detail" @click="$emit('sort', 'date')">
            日期 {{ sort === "date" ? (desc ? "↓" : "↑") : ""
            }}<ArrowUpDown v-if="sort !== 'date'" :size="13" /></button
          ><template v-else>日期</template>
        </th>
        <th>备注</th>
        <th class="text-right w-[21%]">
          <button
            class="ml-auto"
            v-if="detail"
            @click="$emit('sort', 'amount')"
          >
            金额 {{ sort === "amount" ? (desc ? "↓" : "↑") : ""
            }}<ArrowUpDown v-if="sort !== 'amount'" :size="13" /></button
          ><template v-else>金额</template>
        </th>
        <th v-if="detail" class="w-28 text-center">操作</th>
      </tr>
    </thead>
    <tbody>
      <tr
        v-for="b in rows"
        :key="b.id"
        @click="$emit('edit', b)"
        class="cursor-pointer"
      >
        <td v-if="detail && isDemo" @click.stop>
          <input
            type="checkbox"
            v-model="selected"
            :value="b.id"
            aria-label="选择账单"
          />
        </td>
        <td>
          <div class="flex gap-3 items-center">
            <Badge :id="b.category_id" /><b class="truncate">{{
              cat(b.category_id)?.name ?? "未知分类"
            }}</b>
          </div>
        </td>
        <td>
          <span class="pill" :class="{ out: b.type === 2 }">{{
            b.type === 1 ? "收入" : "支出"
          }}</span>
        </td>
        <td class="text-gray-500">{{ b.date }}</td>
        <td class="truncate text-gray-600" :title="b.remark">
          {{ b.remark || "—" }}
        </td>
        <td
          class="text-right font-semibold"
          :class="b.type === 1 ? 'text-emerald-600' : 'text-[#eb7554]'"
        >
          {{ b.type === 1 ? "+" : "-" }}¥{{ money(b.amount) }}
        </td>
        <td v-if="detail">
          <div class="flex gap-4 justify-center">
            <button title="编辑账单"><Pencil :size="16" /></button
            ><button title="删除账单" @click.stop="$emit('remove', [b.id])">
              <Trash2 :size="16" />
            </button>
          </div>
        </td>
      </tr>
    </tbody>
  </table>
  <div v-if="!rows.length" class="empty">暂无符合条件的账单</div>
</template>
