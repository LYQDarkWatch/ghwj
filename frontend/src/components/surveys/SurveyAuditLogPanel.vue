<template>
  <a-card class="page-card" :bordered="false" title="审计日志">
    <a-alert v-if="error" type="error" show-icon :message="error" />
    <a-empty v-else-if="items.length === 0 && !loading" description="当前还没有可展示的审计记录" />
    <a-list v-else :data-source="items" item-layout="vertical">
      <template #renderItem="{ item }">
        <a-list-item>
          <a-space direction="vertical" size="small" style="display: flex">
            <a-space>
              <a-tag color="blue">{{ item.actionType }}</a-tag>
              <span class="audit-summary">{{ item.actionSummary }}</span>
            </a-space>
            <div class="audit-meta">
              操作人 {{ item.actorUserId }} · {{ formatAuditTime(item.createdAt) }}
            </div>
          </a-space>
        </a-list-item>
      </template>
    </a-list>
  </a-card>
</template>

<script setup lang="ts">
import type { SurveyAuditLogItem } from "@/api/surveys";

defineProps<{
  error: string;
  items: SurveyAuditLogItem[];
  loading: boolean;
}>();

function formatAuditTime(value: string) {
  return value.replace("T", " ").slice(0, 16);
}
</script>

<style scoped>
.audit-summary {
  color: #1f2d3d;
  font-weight: 500;
}

.audit-meta {
  color: #7e8ca3;
  font-size: 13px;
}
</style>
