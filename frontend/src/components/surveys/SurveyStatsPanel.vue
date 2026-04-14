<template>
  <a-space direction="vertical" size="large" style="display: flex">
    <a-card class="page-card" :bordered="false">
      <template #extra>
        <a-button type="primary" :loading="exporting" @click="emit('export')">导出 Excel</a-button>
      </template>
      <a-space direction="vertical" size="small">
        <a-space>
          <h2 class="panel-title">{{ results.surveyTitle }}</h2>
          <a-tag :color="results.surveyType === 'anonymous' ? 'default' : 'blue'">
            {{ results.surveyType === "anonymous" ? "匿名问卷" : "实名问卷" }}
          </a-tag>
          <a-tag color="processing">{{ statusLabel }}</a-tag>
        </a-space>
        <div class="panel-subtitle">
          一期先交付统计总览，后续再接实名应答名单、题目维度拆解和导出明细。
        </div>
        <a-alert v-if="exportError" type="error" show-icon :message="exportError" />
      </a-space>
    </a-card>

    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :sm="12" :xl="6" v-for="item in summaryItems" :key="item.label">
        <a-card class="page-card stat-card" :bordered="false">
          <div class="stat-label">{{ item.label }}</div>
          <div class="stat-value">{{ item.value }}</div>
          <div class="stat-helper">{{ item.helper }}</div>
        </a-card>
      </a-col>
    </a-row>

    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :xl="14">
        <a-card class="page-card" :bordered="false" title="提交进度">
          <a-space direction="vertical" size="middle" style="display: flex">
            <div class="progress-head">
              <div class="progress-rate">{{ progressLabel }}</div>
              <div class="progress-copy">{{ progressCopy }}</div>
            </div>
            <a-progress :percent="progressPercent" :show-info="false" status="active" />
            <div class="progress-footnote">
              {{ progressFootnote }}
            </div>
          </a-space>
        </a-card>
      </a-col>
      <a-col :xs="24" :xl="10">
        <a-card class="page-card" :bordered="false" title="进度说明">
          <template v-if="results.surveyType === 'named'">
            <a-list item-layout="horizontal">
              <a-list-item>
                <div class="detail-item">
                  <span class="detail-label">已提交</span>
                  <strong>{{ results.submittedCount }}</strong>
                </div>
              </a-list-item>
              <a-list-item>
                <div class="detail-item">
                  <span class="detail-label">待提交</span>
                  <strong>{{ results.pendingCount }}</strong>
                </div>
              </a-list-item>
              <a-list-item>
                <div class="detail-item detail-note">
                  一期先展示实名问卷的汇总进度，具体名单和催办轨迹后续接入。
                </div>
              </a-list-item>
            </a-list>
          </template>
          <template v-else>
            <a-space direction="vertical" size="small" style="display: flex">
              <div class="detail-item">
                <span class="detail-label">已提交</span>
                <strong>{{ results.submittedCount }}</strong>
              </div>
              <div class="detail-note">匿名问卷不展示实名应答进度列表</div>
              <div class="detail-note">当前先提供提交总量与题目规模概览，保证隐私边界清晰。</div>
            </a-space>
          </template>
        </a-card>
      </a-col>
    </a-row>
  </a-space>
</template>

<script setup lang="ts">
import { computed } from "vue";
import type { SurveyResults } from "@/api/surveys";

const props = defineProps<{
  exporting: boolean;
  exportError: string;
  results: SurveyResults;
}>();

const emit = defineEmits<{
  export: [];
}>();

const statusMap: Record<SurveyResults["status"], string> = {
  archived: "已归档",
  closed: "已关闭",
  deleted: "已删除",
  draft: "草稿",
  published: "进行中",
  scheduled: "待发布"
};

const statusLabel = computed(() => statusMap[props.results.status] ?? props.results.status);

const progressPercent = computed(() => {
  if (props.results.surveyType !== "named" || props.results.targetCount <= 0) {
    return 0;
  }

  return Math.min(100, Math.round((props.results.submittedCount / props.results.targetCount) * 100));
});

const progressLabel = computed(() => {
  if (props.results.surveyType !== "named") {
    return "匿名统计";
  }

  return `${progressPercent.value}%`;
});

const progressCopy = computed(() => {
  if (props.results.surveyType !== "named") {
    return `已回收 ${props.results.submittedCount} 份匿名答卷`;
  }

  return `${props.results.submittedCount} / ${props.results.targetCount} 已完成`;
});

const progressFootnote = computed(() => {
  if (props.results.surveyType !== "named") {
    return "匿名问卷按提交总量统计，不展示个人级别进度。";
  }

  return `还有 ${props.results.pendingCount} 人待提交，当前题目共 ${props.results.questionCount} 题。`;
});

const summaryItems = computed(() => [
  {
    label: "应答人数",
    value: props.results.targetCount,
    helper: props.results.surveyType === "named" ? "当前发放范围内人数" : "匿名问卷暂不统计实名范围"
  },
  {
    label: "已提交",
    value: props.results.submittedCount,
    helper: "已成功回收的答卷数量"
  },
  {
    label: "待提交",
    value: props.results.pendingCount,
    helper: props.results.surveyType === "named" ? "仍待催办或待填写" : "匿名问卷默认不展示个人待提交"
  },
  {
    label: "题目数",
    value: props.results.questionCount,
    helper: "当前问卷配置的题目数量"
  }
]);
</script>

<style scoped>
.panel-title {
  margin: 0;
}

.panel-subtitle {
  color: #7e8ca3;
}

.stat-card {
  min-height: 140px;
}

.stat-label {
  color: #7e8ca3;
  font-size: 13px;
}

.stat-value {
  margin-top: 10px;
  font-size: 32px;
  font-weight: 600;
  line-height: 1.1;
}

.stat-helper {
  margin-top: 10px;
  color: #7e8ca3;
  font-size: 13px;
}

.progress-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
}

.progress-rate {
  font-size: 36px;
  font-weight: 700;
  line-height: 1;
}

.progress-copy {
  color: #52627a;
  font-size: 14px;
}

.progress-footnote {
  color: #7e8ca3;
  font-size: 13px;
}

.detail-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
}

.detail-label {
  color: #52627a;
}

.detail-note {
  color: #7e8ca3;
  line-height: 1.6;
}
</style>
