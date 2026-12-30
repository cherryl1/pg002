<script setup lang="ts">
import { ref } from "vue";
import { api, user, toast, isDemo, message } from "./api";
const register = ref(false),
  email = ref(""),
  name = ref(user.value?.nickname || ""),
  password = ref(""),
  old = ref(""),
  busy = ref(false);
async function submit() {
  if (busy.value) return;
  busy.value = true;
  try {
    if (user.value) {
      if (await api.profile(name.value, old.value, password.value)) {
        toast(
          !isDemo && password.value ? "密码已修改，请重新登录" : "设置已保存",
        );
        old.value = password.value = "";
      }
    } else
      await api.login(
        email.value,
        password.value,
        register.value ? name.value : undefined,
      );
  } catch (e) {
    toast(isDemo ? "请使用本机地址或安全连接" : message(e));
  } finally {
    busy.value = false;
  }
}
async function logout() {
  busy.value = true;
  try {
    await api.session(0);
  } catch (e) {
    toast(message(e));
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <section class="p-8 w-[440px]">
    <h2 class="mb-6">
      {{ user ? "账号信息" : register ? "注册轻账" : "登录轻账" }}
    </h2>
    <form class="grid gap-5" @submit.prevent="submit">
      <label
        >邮箱<input v-if="!user" type="email" required v-model="email" /><input
          v-else
          disabled
          :value="user.email"
      /></label>
      <label v-if="register || user"
        >昵称<input required maxlength="20" v-model="name"
      /></label>
      <template v-if="!isDemo || user?.id !== 1"
        ><label v-if="user"
          >原密码<input type="password" :required="!!password" v-model="old"
        /></label>
        <label
          >{{ user ? "新密码" : "密码"
          }}<input
            type="password"
            :required="!user || !!old"
            minlength="8"
            v-model="password"
            :placeholder="
              user ? '留空则不修改，至少 8 位' : '至少 8 位'
            " /></label
      ></template>
      <p v-if="isDemo" class="text-gray-500 text-xs">
        {{
          user?.id === 1 ? "演示账号仅支持修改昵称。" : ""
        }}数据保存在当前浏览器，请勿使用真实密码。
      </p>
      <p v-else-if="user" class="text-gray-500 text-xs">
        修改密码后，所有设备都需要重新登录。
      </p>
      <button class="primary" :disabled="busy">
        {{
          busy
            ? "处理中…"
            : user
              ? "保存设置"
              : register
                ? "注册并登录"
                : "登录"
        }}
      </button>
      <button type="button" v-if="user" :disabled="busy" @click="logout">
        退出登录
      </button>
      <div class="bar" v-else>
        <button
          type="button"
          class="link"
          :disabled="busy"
          @click="register = !register"
        >
          {{ register ? "返回登录" : "注册账号" }}</button><button
          v-if="isDemo"
          type="button"
          @click="api.session(1)"
        >
          体验演示账本
        </button>
        <a v-else class="link" href="?demo=1">体验本地演示</a>
      </div>
      <a v-if="isDemo" class="link" href="./">返回在线版</a>
    </form>
  </section>
</template>
