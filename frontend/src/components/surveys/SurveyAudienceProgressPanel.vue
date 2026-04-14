<template>
  <a-card class="page-card" :bordered="false" title="实名发放进度">
    <a-alert v-if="error" type="error" show-icon :message="error" />
    <div v-else-if="surveyType === 'anonymous'" class="panel-note">匿名问卷不展示实名发放名单进度</div>
    <a-empty v-else-if="items.length === 0 && !loading" description="当前还没有实名发放名单进度" />
    <a-list v-else :data-source="items" item-layout="horizontal">
      <template #renderItem="{ item }">
        <a-list-item>
          <a-space style="display: flex; width: 100%; justify-content: space-between">
            <div class="audience-meta">
              <strong>{{ item.userId }}</strong>
              <span>{{ item.orgId }}</span>
            </div>
            <a-space>
              <span v-if="item.submittedAt" class="submitted-time">{{ formatTime(item.submittedAt) }}</span>
              <a-tag :color="item.submitted ? 'green' : 'default'">
                {{ item.submitted ? "已提交" : "待提交" }}
              </a-tag>
            </a-space>
          </a-space>
        </a-list-item>
      </template>
    </a-list>
  </a-card>
</template>

<script setup lang="ts">
import type { SurveyAudienceProgressItem, SurveyType } from "@/api/surveys";

defineProps<{
  error: string;
  items: SurveyAudienceProgressItem[];
  loading: boolean;
  surveyType: SurveyType;
}>();

function formatTime(value: string) {
  return value.replace("T", " ").slice(0, 16);
}
</script>

<style scoped>
.panel-note,
.submitted-time,
.audience-meta span {
  color: #52627a;
}

.audience-meta {
  display: flex;
  gap: 8px;
}
</style>
