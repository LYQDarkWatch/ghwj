<template>
  <a-card class="page-card" :bordered="false" title="按题统计">
    <a-alert v-if="error" type="error" show-icon :message="error" />
    <a-empty v-else-if="items.length === 0 && !loading" description="当前还没有按题统计数据" />
    <a-list v-else :data-source="items" item-layout="vertical">
      <template #renderItem="{ item }">
        <a-list-item>
          <a-space direction="vertical" size="small" style="display: flex">
            <div class="summary-head">
              <strong>{{ item.questionTitle }}</strong>
              <a-tag>{{ questionTypeLabel(item.questionType) }}</a-tag>
            </div>
            <div class="summary-meta">有效回答 {{ item.responseCount }} 份</div>
            <template v-if="item.questionType === 'text'">
              <div v-for="answer in item.sampleAnswers" :key="`${item.questionTitle}-${answer}`" class="sample-answer">
                {{ answer }}
              </div>
            </template>
            <template v-else>
              <div v-for="option in item.optionCounts" :key="`${item.questionTitle}-${option.option}`" class="option-row">
                <span>{{ option.option }}</span>
                <strong>{{ option.count }}</strong>
              </div>
            </template>
          </a-space>
        </a-list-item>
      </template>
    </a-list>
  </a-card>
</template>

<script setup lang="ts">
import type { QuestionType, SurveyQuestionSummary } from "@/api/surveys";

defineProps<{
  error: string;
  items: SurveyQuestionSummary[];
  loading: boolean;
}>();

function questionTypeLabel(type: QuestionType) {
  switch (type) {
    case "single":
      return "单选题";
    case "multiple":
      return "多选题";
    case "boolean":
      return "判断题";
    case "text":
      return "文本题";
    default:
      return type;
  }
}
</script>

<style scoped>
.summary-head,
.option-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.summary-meta,
.sample-answer {
  color: #52627a;
}
</style>
