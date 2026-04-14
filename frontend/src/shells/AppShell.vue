<template>
  <a-layout style="min-height: 100vh">
    <a-layout-sider :width="240" theme="light" style="border-right: 1px solid #edf1f7">
      <div style="padding: 24px 20px 12px">
        <div style="font-size: 12px; letter-spacing: 0.08em; color: #7e8ca3">QUESTIONNAIRE</div>
        <div style="margin-top: 6px; font-size: 22px; font-weight: 700; color: #10294d">管理控制台</div>
      </div>
      <a-menu mode="inline" :selected-keys="[selectedKey]" @click="onNavigate">
        <a-menu-item key="/surveys">问卷管理</a-menu-item>
        <a-menu-item key="/todos">我的待办</a-menu-item>
        <a-menu-item key="/submissions">我的提交</a-menu-item>
      </a-menu>
    </a-layout-sider>
    <a-layout>
      <a-layout-content class="page-shell">
        <RouterView />
      </a-layout-content>
    </a-layout>
  </a-layout>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";

const route = useRoute();
const router = useRouter();

const selectedKey = computed(() => {
  if (route.path.startsWith("/todos")) return "/todos";
  if (route.path.startsWith("/submissions")) return "/submissions";
  return "/surveys";
});

function onNavigate({ key }: { key: string }) {
  router.push(key);
}
</script>

