<template>
  <a-card class="page-card" :bordered="false" title="答卷明细">
    <a-alert v-if="error" type="error" show-icon :message="error" />
    <a-empty v-else-if="items.length === 0 && !loading" description="当前还没有答卷明细" />
    <a-list v-else :data-source="items" item-layout="vertical">
      <template #renderItem="{ item }">
        <a-list-item>
          <a-space direction="vertical" size="small" style="display: flex">
            <div class="submission-head">
              <strong>{{ item.submitterName }}</strong>
              <span class="submission-time">{{ formatTime(item.submittedAt) }}</span>
            </div>
            <a-descriptions :column="1" size="small">
              <a-descriptions-item v-for="answer in item.answers" :key="`${item.submissionId}-${answer.questionTitle}`" :label="answer.questionTitle">
                <span class="answer-label">{{ answer.questionTitle }}</span>
                <span>{{ answer.value }}</span>
              </a-descriptions-item>
            </a-descriptions>
          </a-space>
        </a-list-item>
      </template>
    </a-list>
  </a-card>
</template>

<script setup lang="ts">
import type { SurveyResultSubmission } from "@/api/surveys";

defineProps<{
  error: string;
  items: SurveyResultSubmission[];
  loading: boolean;
}>();

function formatTime(value: string) {
  return value.replace("T", " ").slice(0, 16);
}
</script>

<style scoped>
.submission-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
}

.submission-time {
  color: #7e8ca3;
  font-size: 13px;
}

.answer-label {
  margin-right: 8px;
  color: #52627a;
}
</style>
