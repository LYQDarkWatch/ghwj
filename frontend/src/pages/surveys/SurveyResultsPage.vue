<template>
  <a-space direction="vertical" size="large" style="display: flex">
    <div>
      <h1 class="page-title">问卷结果</h1>
      <p class="page-subtitle">先展示一期基础统计总览，后续再继续扩展名单、明细和导出。</p>
    </div>

    <a-alert v-if="error" type="error" show-icon :message="error" />

    <a-spin :spinning="loading">
      <template v-if="results">
        <a-card class="page-card" :bordered="false">
          <a-space direction="vertical" size="small">
            <h2 style="margin: 0">{{ results.surveyTitle }}</h2>
            <div style="color: #7e8ca3">
              {{ results.surveyType === "anonymous" ? "匿名问卷" : "实名问卷" }} · {{ results.status }}
            </div>
          </a-space>
        </a-card>

        <a-row :gutter="[16, 16]">
          <a-col :xs="24" :lg="6">
            <a-card class="page-card" :bordered="false" title="应答人数">{{ results.targetCount }}</a-card>
          </a-col>
          <a-col :xs="24" :lg="6">
            <a-card class="page-card" :bordered="false" title="已提交">{{ results.submittedCount }}</a-card>
          </a-col>
          <a-col :xs="24" :lg="6">
            <a-card class="page-card" :bordered="false" title="未提交">{{ results.pendingCount }}</a-card>
          </a-col>
          <a-col :xs="24" :lg="6">
            <a-card class="page-card" :bordered="false" title="题目数">{{ results.questionCount }}</a-card>
          </a-col>
        </a-row>
      </template>
    </a-spin>
  </a-space>
</template>

<script setup lang="ts">
import { onMounted } from "vue";
import { useRoute } from "vue-router";
import { useSurveyResults } from "./useSurveyResults";

const route = useRoute();
const { error, load, loading, results } = useSurveyResults();

onMounted(() => {
  void load(Number(route.params.id));
});
</script>
