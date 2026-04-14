<template>
  <a-space direction="vertical" size="large" style="display: flex">
    <div>
      <h1 class="page-title">{{ pageTitle }}</h1>
      <p class="page-subtitle">
        Build the survey structure first, then configure named audience and collaborators.
      </p>
    </div>

    <a-alert v-if="successMessage" type="success" show-icon :message="successMessage" />
    <a-alert v-if="errorMessage" type="error" show-icon :message="errorMessage" />

    <a-card class="page-card" :bordered="false" title="Basic Information">
      <a-form layout="vertical" @finish="submit">
        <a-row :gutter="16">
          <a-col :xs="24" :lg="12">
            <a-form-item label="Survey Title">
              <a-input v-model:value="form.title" placeholder="Enter survey title" />
            </a-form-item>
          </a-col>
          <a-col :xs="24" :lg="12">
            <a-form-item label="Survey Type">
              <a-select v-model:value="form.type" :disabled="mode === 'edit'" :options="surveyTypes" />
            </a-form-item>
          </a-col>
        </a-row>

        <a-form-item label="Description">
          <a-textarea v-model:value="form.description" :rows="4" placeholder="Enter survey description" />
        </a-form-item>

        <a-divider orientation="left">Questions</a-divider>

        <a-space direction="vertical" size="middle" style="display: flex">
          <a-card
            v-for="(question, questionIndex) in form.questions"
            :key="questionIndex"
            size="small"
            :title="`Question ${questionIndex + 1}`"
          >
            <template #extra>
              <a-button danger type="link" :disabled="structureLocked" @click="removeQuestion(questionIndex)">
                Remove
              </a-button>
            </template>

            <a-form-item label="Question Title">
              <a-input
                v-model:value="question.title"
                :disabled="structureLocked"
                placeholder="Enter question title"
              />
            </a-form-item>

            <a-row :gutter="16">
              <a-col :xs="24" :lg="8">
                <a-form-item label="Question Type">
                  <a-select
                    v-model:value="question.type"
                    :disabled="structureLocked"
                    :options="questionTypes"
                    @change="handleQuestionTypeChange(questionIndex, $event)"
                  />
                </a-form-item>
              </a-col>
              <a-col :xs="24" :lg="8">
                <a-form-item label="Required">
                  <a-switch v-model:checked="question.isRequired" :disabled="structureLocked" />
                </a-form-item>
              </a-col>
            </a-row>

            <template v-if="question.type === 'single' || question.type === 'multiple'">
              <a-space direction="vertical" size="small" style="display: flex">
                <div
                  v-for="(option, optionIndex) in question.options"
                  :key="`${questionIndex}-${optionIndex}`"
                  class="option-row"
                >
                  <a-input
                    v-model:value="option.content"
                    :disabled="structureLocked"
                    :placeholder="`Option ${optionIndex + 1}`"
                  />
                  <a-button
                    danger
                    :disabled="structureLocked || question.options.length <= 2"
                    @click="removeOption(questionIndex, optionIndex)"
                  >
                    Remove
                  </a-button>
                </div>
                <a-button :disabled="structureLocked" @click="addOption(questionIndex)">Add Option</a-button>
              </a-space>
            </template>

            <template v-if="question.type === 'text'">
              <a-row :gutter="16">
                <a-col :xs="24" :lg="8">
                  <a-form-item label="Input Mode">
                    <a-select
                      v-model:value="question.textInputMode"
                      :disabled="structureLocked"
                      :options="textInputModes"
                    />
                  </a-form-item>
                </a-col>
                <a-col :xs="24" :lg="8">
                  <a-form-item label="Min Length">
                    <a-input-number v-model:value="question.textMinLength" :disabled="structureLocked" :min="0" />
                  </a-form-item>
                </a-col>
                <a-col :xs="24" :lg="8">
                  <a-form-item label="Max Length">
                    <a-input-number v-model:value="question.textMaxLength" :disabled="structureLocked" :min="1" />
                  </a-form-item>
                </a-col>
              </a-row>
            </template>
          </a-card>

          <a-button :disabled="structureLocked" @click="addQuestion()">Add Question</a-button>
        </a-space>

        <template v-if="form.type === 'named'">
          <a-divider orientation="left">Named Audience</a-divider>
          <a-row :gutter="16">
            <a-col :xs="24" :lg="12">
              <a-form-item label="Audience Mode">
                <a-select v-model:value="form.audienceMode" :options="audienceModes" />
              </a-form-item>
            </a-col>
            <a-col :xs="24" :lg="12">
              <a-form-item label="Named User IDs">
                <a-input v-model:value="form.namedUserIds" placeholder="Example: 2001,2002" />
              </a-form-item>
            </a-col>
          </a-row>
          <a-form-item label="Named Org IDs">
            <a-input v-model:value="form.namedOrgIds" placeholder="Example: org-east,org-south" />
          </a-form-item>
          <a-space wrap>
            <a-tag v-for="tag in namedUserTags" :key="`user-${tag}`" closable @close.prevent="removeNamedUserTag(tag)">
              User {{ tag }}
            </a-tag>
            <a-tag v-for="tag in namedOrgTags" :key="`org-${tag}`" color="blue" closable @close.prevent="removeNamedOrgTag(tag)">
              Org {{ tag }}
            </a-tag>
          </a-space>
        </template>

        <a-divider orientation="left">Access Grants</a-divider>
        <a-row :gutter="16">
          <a-col :xs="24" :lg="12">
            <a-form-item label="Collaborator IDs">
              <a-input v-model:value="form.collaboratorIds" placeholder="Example: 3001,3002" />
            </a-form-item>
          </a-col>
          <a-col :xs="24" :lg="12">
            <a-form-item label="Viewer IDs">
              <a-input v-model:value="form.viewerIds" placeholder="Example: 4001,4002" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-space wrap>
          <a-tag
            v-for="tag in collaboratorTags"
            :key="`collaborator-${tag}`"
            color="green"
            closable
            @close.prevent="removeCollaboratorTag(tag)"
          >
            Collaborator {{ tag }}
          </a-tag>
          <a-tag
            v-for="tag in viewerTags"
            :key="`viewer-${tag}`"
            color="purple"
            closable
            @close.prevent="removeViewerTag(tag)"
          >
            Viewer {{ tag }}
          </a-tag>
        </a-space>

        <a-space>
          <a-button type="primary" html-type="submit" :loading="loading">
            {{ mode === "edit" ? "Save Changes" : "Save Draft" }}
          </a-button>
          <a-button @click="$router.push('/surveys')">Back to List</a-button>
        </a-space>
      </a-form>
    </a-card>
  </a-space>
</template>

<script setup lang="ts">
import { computed, onMounted } from "vue";
import { useRoute } from "vue-router";
import type { QuestionType } from "@/api/surveys";
import { useSurveyEditor } from "./useSurveyEditor";

const surveyTypes = [
  { label: "Anonymous Survey", value: "anonymous" },
  { label: "Named Survey", value: "named" }
];

const audienceModes = [
  { label: "No default audience", value: "none" },
  { label: "All logged-in users", value: "all_named_users" }
];

const questionTypes = [
  { label: "Single Choice", value: "single" },
  { label: "Multiple Choice", value: "multiple" },
  { label: "True / False", value: "boolean" },
  { label: "Text", value: "text" }
];

const textInputModes = [
  { label: "Single Line", value: "single_line" },
  { label: "Multi Line", value: "multi_line" }
];

const route = useRoute();
const {
  addOption,
  addQuestion,
  collaboratorTags,
  errorMessage,
  form,
  load,
  loading,
  mode,
  namedOrgTags,
  namedUserTags,
  removeCollaboratorTag,
  removeNamedOrgTag,
  removeNamedUserTag,
  removeOption,
  removeQuestion,
  removeViewerTag,
  structureLocked,
  submit,
  successMessage,
  updateQuestionType,
  viewerTags
} = useSurveyEditor();

const pageTitle = computed(() => (mode.value === "edit" ? "Edit Survey" : "Create Survey"));

function handleQuestionTypeChange(questionIndex: number, value: string | number) {
  updateQuestionType(questionIndex, value as QuestionType);
}

onMounted(() => {
  if (route.params.id) {
    void load(Number(route.params.id));
  }
});
</script>

<style scoped>
.option-row {
  display: flex;
  gap: 12px;
}
</style>
