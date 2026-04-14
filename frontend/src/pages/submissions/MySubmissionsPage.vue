<template>
  <a-space direction="vertical" size="large" style="display: flex">
    <div>
      <h1 class="page-title">我的提交</h1>
      <p class="page-subtitle">查看当前演示用户的实名问卷记录，包括未提交、已提交和截止未提交状态。</p>
    </div>

    <a-alert v-if="error" type="error" show-icon :message="error" />

    <a-spin :spinning="loading">
      <a-card class="page-card" :bordered="false">
        <a-empty v-if="items.length === 0" description="当前没有实名问卷记录" />
        <a-list v-else :data-source="items" bordered>
          <template #renderItem="{ item }">
            <a-list-item>
              <template #actions>
                <a-button
                  v-if="item.status === 'pending' || item.status === 'submitted'"
                  size="small"
                  @click="$router.push(`/surveys/${item.surveyId}/fill`)"
                >
                  {{ item.status === "submitted" ? "查看/继续修改" : "继续填写" }}
                </a-button>
              </template>
              <a-list-item-meta :title="item.surveyTitle" :description="statusLabelMap[item.status]" />
            </a-list-item>
          </template>
        </a-list>
      </a-card>
    </a-spin>
  </a-space>
</template>

<script setup lang="ts">
import { onMounted } from "vue";
import { useMySubmissions } from "./useMySubmissions";

const statusLabelMap: Record<string, string> = {
  pending: "未提交",
  submitted: "已提交",
  expired_unsubmitted: "未提交（已截止）"
};

const { error, items, load, loading } = useMySubmissions();

onMounted(() => {
  void load();
});
</script>
