<template>
  <a-space direction="vertical" size="large" style="display: flex">
    <div>
      <h1 class="page-title">问卷作答</h1>
      <p class="page-subtitle">支持匿名与实名问卷的统一填写流程，当前先完成一期最小提交流程。</p>
    </div>

    <a-alert v-if="error" type="error" show-icon :message="error" />

    <a-spin :spinning="loading">
      <template v-if="form">
        <a-card v-if="receipt" class="page-card" :bordered="false" title="提交成功">
          <a-descriptions :column="1" size="middle">
            <a-descriptions-item label="问卷标题">{{ receipt.surveyTitle }}</a-descriptions-item>
            <a-descriptions-item label="提交状态">{{ receipt.status }}</a-descriptions-item>
            <a-descriptions-item label="提交时间">{{ receipt.submittedAt }}</a-descriptions-item>
          </a-descriptions>

          <a-divider orientation="left">我的答案</a-divider>
          <a-list :data-source="receipt.answers" bordered>
            <template #renderItem="{ item }">
              <a-list-item>
                <div>
                  <div>{{ item.questionTitle }}</div>
                  <div class="answer-text">{{ item.value || "未填写" }}</div>
                </div>
              </a-list-item>
            </template>
          </a-list>
        </a-card>

        <a-card v-else class="page-card" :bordered="false" :title="form.title">
          <template #extra>
            <a-tag color="blue">{{ form.type === "anonymous" ? "匿名问卷" : "实名问卷" }}</a-tag>
          </template>

          <p class="page-subtitle">{{ form.description || "暂无说明" }}</p>

          <a-form layout="vertical" @finish="submit">
            <a-space direction="vertical" size="large" style="display: flex">
              <a-card
                v-for="(question, index) in form.questions"
                :key="`${question.title}-${index}`"
                size="small"
                :title="`第 ${index + 1} 题`"
              >
                <div class="question-title">
                  {{ question.title }}
                  <a-tag v-if="question.isRequired" color="red">必答</a-tag>
                </div>

                <template v-if="question.type === 'single' || question.type === 'boolean'">
                  <a-radio-group v-model:value="answers[index].value">
                    <a-space direction="vertical">
                      <a-radio
                        v-for="option in normalizeOptions(question)"
                        :key="option"
                        :value="option"
                      >
                        {{ option }}
                      </a-radio>
                    </a-space>
                  </a-radio-group>
                </template>

                <template v-else-if="question.type === 'multiple'">
                  <a-checkbox-group
                    :value="toCheckboxValues(answers[index].value)"
                    :options="normalizeOptions(question)"
                    @change="handleMultipleChange(index, $event)"
                  />
                </template>

                <template v-else>
                  <a-textarea
                    v-if="question.textInputMode === 'multi_line'"
                    v-model:value="answers[index].value"
                    :rows="4"
                    placeholder="请输入答案"
                  />
                  <a-input v-else v-model:value="answers[index].value" placeholder="请输入答案" />
                </template>
              </a-card>

              <a-space>
                <a-button type="primary" html-type="submit" :loading="submitting">提交问卷</a-button>
                <a-button @click="$router.push('/surveys')">返回问卷列表</a-button>
              </a-space>
            </a-space>
          </a-form>
        </a-card>
      </template>
    </a-spin>
  </a-space>
</template>

<script setup lang="ts">
import { onMounted } from "vue";
import { useRoute } from "vue-router";
import type { SurveyQuestion } from "@/api/surveys";
import { useSurveyForm } from "./useSurveyForm";

const route = useRoute();
const { answers, error, form, load, loading, receipt, submit, submitting } = useSurveyForm();

function normalizeOptions(question: SurveyQuestion): string[] {
  if (question.type === "boolean") {
    return ["是", "否"];
  }

  return question.options.map((option) => option.content);
}

function toCheckboxValues(value: string): string[] {
  return value ? value.split(",").map((item) => item.trim()).filter(Boolean) : [];
}

function updateMultipleAnswer(index: number, checkedValues: Array<string | number>) {
  answers[index].value = checkedValues.map(String).join(", ");
}

function handleMultipleChange(index: number, checkedValues: unknown) {
  updateMultipleAnswer(index, Array.isArray(checkedValues) ? checkedValues : []);
}

onMounted(() => {
  void load(Number(route.params.id));
});
</script>

<style scoped>
.question-title {
  margin-bottom: 12px;
  font-weight: 600;
}

.answer-text {
  margin-top: 4px;
  color: rgba(0, 0, 0, 0.65);
}
</style>
