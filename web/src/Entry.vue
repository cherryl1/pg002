<script setup lang="ts">
import { ref, reactive, computed } from "vue";
import { user, api, book, iso, toast, month, message, type Bill } from "./api";
import Badge from "./Badge.vue";
const props = defineProps<{ bill?: Bill }>(),
  emit = defineEmits(["close", "busy"]);
const saving = ref(false);
const b = reactive(
  props.bill
    ? { ...props.bill }
    : {
        id: 0,
        type: 2,
        book_id: book.value.id,
        category_id: user.value.categories.find((c) => c.type === 2)?.id ?? 0,
        amount: 0,
        date: iso(),
        remark: "",
      },
);
const amount = ref(b.amount ? (b.amount / 100).toFixed(2) : ""),
  field = ref<HTMLInputElement>();
const choices = computed(() =>
  user.value.categories.filter((c) => c.type === b.type),
);
async function save(more: boolean) {
  if (saving.value) return;
  if (!choices.value.some((c) => c.id === b.category_id))
    return toast("请选择有效分类");
  if (!/^\d{1,10}(\.\d{1,2})?$/.test(amount.value) || +amount.value <= 0)
    return toast("请输入有效金额，最多两位小数");
  b.amount = Math.round(+amount.value * 100);
  saving.value = true;
  emit("busy", true);
  try {
    if (await api.save({ ...b })) {
      month.value = b.date.slice(0, 7);
      toast("账单已保存");
      if (!more) emit("close");
      else {
        amount.value = "";
        b.remark = "";
        field.value?.focus();
      }
    }
  } catch (e) {
    toast(message(e));
  } finally {
    saving.value = false;
    emit("busy", false);
  }
}
</script>
<template>
  <form @submit.prevent="save(false)" class="grid gap-5">
    <div class="tabs">
      <button
        type="button"
        v-for="t in [2, 1]"
        :class="{ active: b.type === t }"
        @click="
          b.type = t;
          b.category_id = choices[0]?.id ?? 0;
        "
      >
        {{ t === 1 ? "收入" : "支出" }}
      </button>
    </div>
    <div
      class="flex items-center gap-2 text-3xl font-semibold border-b border-gray-200 pb-2"
    >
      ¥<input
        ref="field"
        class="flex-1 !border-0 !text-4xl min-w-0 w-0 !shadow-none"
        autofocus
        v-model.trim="amount"
        placeholder="0.00"
        inputmode="decimal"
      />
    </div>
    <div class="grid grid-cols-4 gap-2 max-h-52 overflow-auto">
      <button
        type="button"
        v-for="c in choices"
        class="flex-col p-2 rounded-lg hover:bg-gray-50 text-[13px]"
        :class="{ active: c.id === b.category_id }"
        @click="b.category_id = c.id"
      >
        <Badge :id="c.id" />{{ c.name }}
      </button>
    </div>
    <label
      >日期<input
        type="date"
        required
        v-model="b.date"
        min="1000-01-01"
        max="9999-12-31"
    /></label>
    <label
      >备注<input
        v-model="b.remark"
        maxlength="120"
        placeholder="添加备注（选填）"
    /></label>
    <div class="flex justify-end gap-3">
      <button
        class="btn"
        v-if="!b.id"
        :disabled="saving"
        type="button"
        @click="save(true)"
      >
        保存并继续</button
      ><button class="primary" :disabled="saving">保存</button>
    </div>
  </form>
</template>
