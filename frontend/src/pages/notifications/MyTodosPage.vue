<template>
  <a-space direction="vertical" size="large" style="display: flex">
    <div>
      <h1 class="page-title">我的待办</h1>
      <p class="page-subtitle">集中处理实名问卷待填写任务和系统内通知，一期先实现新问卷提醒与已读状态。</p>
    </div>

    <a-alert v-if="todoError" type="error" show-icon :message="todoError" />
    <a-alert v-if="notificationError" type="error" show-icon :message="notificationError" />

    <a-row :gutter="16">
      <a-col :xs="24" :xl="12">
        <a-card class="page-card" :bordered="false" title="待填写问卷">
          <a-spin :spinning="todoLoading">
            <a-empty v-if="todoItems.length === 0" description="当前没有待填写的实名问卷" />
            <a-list v-else :data-source="todoItems" bordered>
              <template #renderItem="{ item }">
                <a-list-item>
                  <template #actions>
                    <a-button type="primary" size="small" @click="$router.push(`/surveys/${item.surveyId}/fill`)">
                      去填写
                    </a-button>
                  </template>
                  <a-list-item-meta :title="item.surveyTitle" :description="`状态：${item.status}`" />
                </a-list-item>
              </template>
            </a-list>
          </a-spin>
        </a-card>
      </a-col>

      <a-col :xs="24" :xl="12">
        <a-card class="page-card" :bordered="false" title="系统通知">
          <a-spin :spinning="notificationLoading">
            <a-empty v-if="notificationItems.length === 0" description="当前没有系统通知" />
            <a-list v-else :data-source="notificationItems" bordered>
              <template #renderItem="{ item }">
                <a-list-item>
                  <template #actions>
                    <a-button
                      v-if="!item.isRead"
                      size="small"
                      @click="markRead(item.id)"
                    >
                      标记已读
                    </a-button>
                    <a-button size="small" type="link" @click="$router.push(`/surveys/${item.surveyId}/fill`)">
                      查看
                    </a-button>
                  </template>
                  <a-list-item-meta :title="item.title" :description="item.content" />
                  <a-tag :color="item.isRead ? 'default' : 'red'">{{ item.isRead ? "已读" : "未读" }}</a-tag>
                </a-list-item>
              </template>
            </a-list>
          </a-spin>
        </a-card>
      </a-col>
    </a-row>
  </a-space>
</template>

<script setup lang="ts">
import { onMounted } from "vue";
import { useMyNotifications } from "./useMyNotifications";
import { useMyTodos } from "./useMyTodos";

const { error: todoError, items: todoItems, load: loadTodos, loading: todoLoading } = useMyTodos();
const {
  error: notificationError,
  items: notificationItems,
  load: loadNotifications,
  loading: notificationLoading,
  markRead
} = useMyNotifications();

onMounted(() => {
  void loadTodos();
  void loadNotifications();
});
</script>
