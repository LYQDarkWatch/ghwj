<template>
  <a-space direction="vertical" size="large" style="display: flex">
    <div>
      <h1 class="page-title">问卷结果</h1>
      <p class="page-subtitle">先展示一期基础统计总览，后续再继续扩展名单、明细和导出。</p>
    </div>

    <a-alert v-if="error" type="error" show-icon :message="error" />
    <a-alert v-if="exportMessage" type="success" show-icon :message="exportMessage" />

    <a-spin :spinning="pageLoading">
      <template v-if="results">
        <a-space direction="vertical" size="large" style="display: flex">
          <SurveyStatsPanel
            :results="results"
            :exporting="exporting"
            :export-error="exportError"
            @export="void exportWorkbook(results.surveyId)"
          />
          <SurveyQuestionSummaryPanel
            :items="questionSummaryItems"
            :loading="questionSummaryLoading"
            :error="questionSummaryError"
          />
          <SurveyAudienceProgressPanel
            :items="audienceProgressItems"
            :loading="audienceProgressLoading"
            :error="audienceProgressError"
            :survey-type="results.surveyType"
          />
          <SurveySubmissionPanel :items="submissionItems" :loading="submissionLoading" :error="submissionError" />
          <SurveyAuditLogPanel :items="auditLogs" :loading="auditLoading" :error="auditError" />
        </a-space>
      </template>
    </a-spin>
  </a-space>
</template>

<script setup lang="ts">
import { computed, onMounted } from "vue";
import { useRoute } from "vue-router";
import SurveyAuditLogPanel from "@/components/surveys/SurveyAuditLogPanel.vue";
import SurveyAudienceProgressPanel from "@/components/surveys/SurveyAudienceProgressPanel.vue";
import SurveyQuestionSummaryPanel from "@/components/surveys/SurveyQuestionSummaryPanel.vue";
import SurveyStatsPanel from "@/components/surveys/SurveyStatsPanel.vue";
import SurveySubmissionPanel from "@/components/surveys/SurveySubmissionPanel.vue";
import { useSurveyAudienceProgress } from "./useSurveyAudienceProgress";
import { useSurveyAuditLogs } from "./useSurveyAuditLogs";
import { useSurveyResultsExport } from "./useSurveyResultsExport";
import { useSurveyQuestionSummaries } from "./useSurveyQuestionSummaries";
import { useSurveyResultSubmissions } from "./useSurveyResultSubmissions";
import { useSurveyResults } from "./useSurveyResults";

const route = useRoute();
const { error, load, loading, results } = useSurveyResults();
const { error: auditError, items: auditLogs, load: loadAuditLogs, loading: auditLoading } = useSurveyAuditLogs();
const { error: exportError, exportWorkbook, exporting, message: exportMessage } = useSurveyResultsExport();
const { error: audienceProgressError, items: audienceProgressItems, load: loadAudienceProgress, loading: audienceProgressLoading } =
  useSurveyAudienceProgress();
const { error: questionSummaryError, items: questionSummaryItems, load: loadQuestionSummaries, loading: questionSummaryLoading } =
  useSurveyQuestionSummaries();
const { error: submissionError, items: submissionItems, load: loadSubmissions, loading: submissionLoading } =
  useSurveyResultSubmissions();
const pageLoading = computed(
  () =>
    loading.value ||
    questionSummaryLoading.value ||
    audienceProgressLoading.value ||
    submissionLoading.value ||
    auditLoading.value
);

onMounted(() => {
  void loadPage();
});

async function loadPage() {
  const surveyId = Number(route.params.id);

  await load(surveyId);

  const detailLoads = [loadQuestionSummaries(surveyId), loadSubmissions(surveyId), loadAuditLogs(surveyId)];
  if (results.value?.surveyType === "named") {
    detailLoads.push(loadAudienceProgress(surveyId));
  }

  await Promise.all(detailLoads);
}
</script>
