<template>
  <a-space direction="vertical" size="large" style="display: flex">
    <div>
      <h1 class="page-title">Survey Detail</h1>
      <p class="page-subtitle">Review the survey structure, named audience, and access grants before publishing.</p>
    </div>

    <a-alert v-if="error" type="error" show-icon :message="error" />

    <a-spin :spinning="loading">
      <template v-if="detail">
        <a-card class="page-card" :bordered="false" title="Overview">
          <a-descriptions :column="2" size="middle">
            <a-descriptions-item label="Title">{{ detail.title }}</a-descriptions-item>
            <a-descriptions-item label="Type">{{ detail.type === "anonymous" ? "Anonymous" : "Named" }}</a-descriptions-item>
            <a-descriptions-item label="Status">{{ detail.status }}</a-descriptions-item>
            <a-descriptions-item label="Question Count">{{ detail.questionCount }}</a-descriptions-item>
            <a-descriptions-item label="Share Token">{{ detail.shareToken }}</a-descriptions-item>
            <a-descriptions-item label="Created By">{{ detail.createdBy }}</a-descriptions-item>
            <a-descriptions-item label="Description" :span="2">{{ detail.description || "No description" }}</a-descriptions-item>
          </a-descriptions>
        </a-card>

        <a-card class="page-card" :bordered="false" title="Questions">
          <a-empty v-if="questionSummaries.length === 0" description="No questions configured yet" />
          <a-list v-else :data-source="questionSummaries" bordered>
            <template #renderItem="{ item }">
              <a-list-item>{{ item }}</a-list-item>
            </template>
          </a-list>
        </a-card>

        <a-row :gutter="16">
          <a-col :xs="24" :lg="12">
            <a-card class="page-card" :bordered="false" title="Named Audience">
              <a-list :data-source="audienceSummary" bordered>
                <template #renderItem="{ item }">
                  <a-list-item>{{ item }}</a-list-item>
                </template>
              </a-list>
            </a-card>
          </a-col>
          <a-col :xs="24" :lg="12">
            <a-card class="page-card" :bordered="false" title="Access Grants">
              <a-list :data-source="accessSummary" bordered>
                <template #renderItem="{ item }">
                  <a-list-item>{{ item }}</a-list-item>
                </template>
              </a-list>
            </a-card>
          </a-col>
        </a-row>

        <a-space>
          <a-button type="dashed" @click="$router.push(`/surveys/${detail.id}/fill`)">预览作答</a-button>
          <a-button @click="$router.push(`/surveys/${detail.id}/edit`)">Edit Metadata</a-button>
          <a-button type="primary" @click="$router.push(`/surveys/${detail.id}/results`)">View Results</a-button>
          <a-button @click="$router.push('/surveys')">Back to List</a-button>
        </a-space>
      </template>
    </a-spin>
  </a-space>
</template>

<script setup lang="ts">
import { onMounted } from "vue";
import { useRoute } from "vue-router";
import { useSurveyDetail } from "./useSurveyDetail";

const route = useRoute();
const { accessSummary, audienceSummary, detail, error, load, loading, questionSummaries } = useSurveyDetail();

onMounted(() => {
  void load(Number(route.params.id));
});
</script>
