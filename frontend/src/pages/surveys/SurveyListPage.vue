<template>
  <a-space direction="vertical" size="large" style="display: flex">
    <div>
      <h1 class="page-title">问卷管理</h1>
      <p class="page-subtitle">统一查看草稿、待发布、进行中、已截止和已归档问卷。</p>
    </div>

    <a-card class="page-card" :bordered="false">
      <a-space direction="vertical" size="middle" style="display: flex">
        <a-tabs :items="tabItems" :active-key="activeTab" @change="onTabChange" />
        <a-row :gutter="[16, 16]">
          <a-col :xs="24" :lg="8">
            <a-input :value="keyword" placeholder="搜索问卷标题" @update:value="onKeywordChange" />
          </a-col>
          <a-col :xs="24" :lg="6">
            <a-select style="width: 100%" placeholder="创建人" :options="creatorOptions" />
          </a-col>
          <a-col :xs="24" :lg="6">
            <a-range-picker style="width: 100%" />
          </a-col>
          <a-col :xs="24" :lg="4">
            <a-button type="primary" block @click="$router.push('/surveys/new')">创建问卷</a-button>
          </a-col>
        </a-row>
      </a-space>
    </a-card>

    <a-alert v-if="error" type="error" show-icon :message="error" />
    <a-alert v-if="actionMessage" type="success" show-icon :message="actionMessage" />

    <a-spin :spinning="loading">
      <a-empty v-if="!cards.length && !loading" description="当前还没有问卷，先创建第一份吧。" />

      <a-row v-else :gutter="[16, 16]">
        <a-col v-for="card in cards" :key="card.id" :xs="24" :xl="12">
          <a-card class="page-card" :bordered="false">
            <template #title>
              <a-space>
                <span>{{ card.title }}</span>
                <a-tag :color="card.color">{{ card.status }}</a-tag>
                <a-tag>{{ card.role }}</a-tag>
              </a-space>
            </template>
            <a-descriptions :column="2" size="small">
              <a-descriptions-item label="类型">{{ card.type }}</a-descriptions-item>
              <a-descriptions-item label="截止时间">{{ card.deadline }}</a-descriptions-item>
              <a-descriptions-item label="进度">{{ card.progress }}</a-descriptions-item>
              <a-descriptions-item label="最近更新">{{ card.updatedAt }}</a-descriptions-item>
            </a-descriptions>
            <a-space style="margin-top: 16px">
              <a-button type="primary" @click="$router.push(`/surveys/${card.id}`)">查看详情</a-button>
              <a-button @click="publish(card.id)">立即发布</a-button>
              <a-button @click="$router.push(`/surveys/${card.id}/results`)">查看结果</a-button>
              <a-button @click="copy(card.id)">复制</a-button>
              <a-button danger @click="close(card.id)">提前截止</a-button>
            </a-space>
          </a-card>
        </a-col>
      </a-row>

      <a-pagination
        v-if="pagination.total > pagination.pageSize"
        style="margin-top: 24px"
        :current="pagination.current"
        :page-size="pagination.pageSize"
        :total="pagination.total"
        :page-size-options="pagination.pageSizeOptions"
        show-size-changer
        @change="onPageChange"
        @show-size-change="onPageSizeChange"
      />
    </a-spin>
  </a-space>
</template>

<script setup lang="ts">
import { onMounted } from "vue";
import { useSurveyList, type SurveyListTab } from "./useSurveyList";

const tabItems = [
  { key: "all", label: "全部" },
  { key: "draft", label: "草稿" },
  { key: "scheduled", label: "待发布" },
  { key: "active", label: "进行中" },
  { key: "closed", label: "已截止" },
  { key: "archived", label: "已归档" }
];

const creatorOptions = [
  { label: "全部创建人", value: "all" },
  { label: "我创建的", value: "me" }
];

const { actionMessage, activeTab, cards, close, copy, error, keyword, loading, load, pagination, publish, setActiveTab, setKeyword, setPage, setPageSize } =
  useSurveyList();

function onTabChange(key: string) {
  setActiveTab(key as SurveyListTab);
}

function onKeywordChange(value: string) {
  setKeyword(value);
}

function onPageChange(page: number) {
  setPage(page);
}

function onPageSizeChange(page: number, size: number) {
  setPage(page);
  setPageSize(size);
}

onMounted(() => {
  void load();
});
</script>
