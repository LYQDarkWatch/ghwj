import { computed, reactive, ref } from "vue";
import {
  createSurvey,
  getSurveyDetail,
  type CreateSurveyPayload,
  type QuestionType,
  type SurveyQuestion,
  type SurveyStatus,
  type SurveyType,
  type TextInputMode,
  updateSurvey
} from "@/api/surveys";

interface QuestionOptionForm {
  content: string;
}

interface QuestionForm {
  title: string;
  type: QuestionType;
  isRequired: boolean;
  options: QuestionOptionForm[];
  textInputMode: TextInputMode;
  textMinLength?: number;
  textMaxLength?: number;
}

interface SurveyEditorForm {
  title: string;
  description: string;
  type: SurveyType;
  audienceMode: "none" | "all_named_users";
  namedUserIds: string;
  namedOrgIds: string;
  collaboratorIds: string;
  viewerIds: string;
  questions: QuestionForm[];
}

function createEmptyOption(): QuestionOptionForm {
  return { content: "" };
}

function createQuestion(type: QuestionType = "single"): QuestionForm {
  return {
    title: "",
    type,
    isRequired: false,
    options: type === "single" || type === "multiple" ? [createEmptyOption(), createEmptyOption()] : [],
    textInputMode: "single_line",
    textMinLength: undefined,
    textMaxLength: undefined
  };
}

function parseIdList(input: string): number[] {
  return input
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean)
    .map((item) => Number(item))
    .filter((item) => Number.isFinite(item) && item > 0);
}

function parseTextList(input: string): string[] {
  return input
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
}

function uniqueValues(values: string[]): string[] {
  return values.filter((value, index) => values.indexOf(value) === index);
}

function serializeIDList(values: Array<number | string>): string {
  return values.join(",");
}

function removeValueFromList(input: string, value: string): string {
  return uniqueValues(parseTextList(input).filter((item) => item !== value)).join(",");
}

function buildAudienceRules(form: SurveyEditorForm): CreateSurveyPayload["audienceRules"] {
  const audienceRules: CreateSurveyPayload["audienceRules"] = [];

  if (form.type === "named" && form.audienceMode === "all_named_users") {
    audienceRules.push({ type: "all_named_users" });
  }

  for (const userId of parseIdList(form.namedUserIds)) {
    audienceRules.push({ type: "named_user", targetUserId: userId });
  }

  for (const orgId of parseTextList(form.namedOrgIds)) {
    audienceRules.push({ type: "named_org", targetOrgId: orgId });
  }

  return audienceRules;
}

function buildAccessGrants(form: SurveyEditorForm): CreateSurveyPayload["accessGrants"] {
  return [
    ...parseIdList(form.collaboratorIds).map((userId) => ({ userId, type: "collaborator" as const })),
    ...parseIdList(form.viewerIds).map((userId) => ({ userId, type: "viewer" as const }))
  ];
}

function buildQuestions(form: SurveyEditorForm): SurveyQuestion[] {
  return form.questions
    .filter((question) => question.title.trim().length > 0)
    .map((question) => {
      const normalized: SurveyQuestion = {
        title: question.title.trim(),
        type: question.type,
        isRequired: question.isRequired,
        options: []
      };

      if (question.type === "single" || question.type === "multiple") {
        normalized.options = question.options
          .map((option) => ({ content: option.content.trim() }))
          .filter((option) => option.content.length > 0);
      }

      if (question.type === "text") {
        normalized.textInputMode = question.textInputMode;
        if (typeof question.textMinLength === "number") {
          normalized.textMinLength = question.textMinLength;
        }
        if (typeof question.textMaxLength === "number") {
          normalized.textMaxLength = question.textMaxLength;
        }
      }

      return normalized;
    });
}

function fillNamedScope(form: SurveyEditorForm, audienceRules: CreateSurveyPayload["audienceRules"]) {
  const namedUserIds: number[] = [];
  const namedOrgIds: string[] = [];
  let audienceMode: SurveyEditorForm["audienceMode"] = "none";

  for (const rule of audienceRules) {
    if (rule.type === "all_named_users") {
      audienceMode = "all_named_users";
    }
    if (rule.type === "named_user" && rule.targetUserId) {
      namedUserIds.push(rule.targetUserId);
    }
    if (rule.type === "named_org" && rule.targetOrgId) {
      namedOrgIds.push(rule.targetOrgId);
    }
  }

  form.audienceMode = audienceMode;
  form.namedUserIds = serializeIDList(namedUserIds);
  form.namedOrgIds = serializeIDList(namedOrgIds);
}

function fillAccessGrants(form: SurveyEditorForm, accessGrants: CreateSurveyPayload["accessGrants"]) {
  const collaboratorIDs: number[] = [];
  const viewerIDs: number[] = [];

  for (const grant of accessGrants) {
    if (grant.type === "collaborator") {
      collaboratorIDs.push(grant.userId);
    } else {
      viewerIDs.push(grant.userId);
    }
  }

  form.collaboratorIds = serializeIDList(collaboratorIDs);
  form.viewerIds = serializeIDList(viewerIDs);
}

function fillQuestions(form: SurveyEditorForm, questions: SurveyQuestion[]) {
  form.questions = questions.length
    ? questions.map((question) => ({
        title: question.title,
        type: question.type,
        isRequired: question.isRequired,
        options:
          question.type === "single" || question.type === "multiple"
            ? (question.options.length ? question.options : [createEmptyOption(), createEmptyOption()]).map((option) => ({
                content: option.content
              }))
            : [],
        textInputMode: question.textInputMode ?? "single_line",
        textMinLength: question.textMinLength,
        textMaxLength: question.textMaxLength
      }))
    : [createQuestion()];
}

export function useSurveyEditor() {
  const form = reactive<SurveyEditorForm>({
    title: "",
    description: "",
    type: "anonymous",
    audienceMode: "none",
    namedUserIds: "",
    namedOrgIds: "",
    collaboratorIds: "",
    viewerIds: "",
    questions: [createQuestion()]
  });

  const surveyID = ref<number | null>(null);
  const mode = ref<"create" | "edit">("create");
  const status = ref<SurveyStatus>("draft");
  const loading = ref(false);
  const errorMessage = ref("");
  const successMessage = ref("");

  const structureLocked = computed(() => mode.value === "edit" && !["draft", "scheduled"].includes(status.value));
  const namedUserTags = computed(() => uniqueValues(parseIdList(form.namedUserIds).map(String)));
  const namedOrgTags = computed(() => uniqueValues(parseTextList(form.namedOrgIds)));
  const collaboratorTags = computed(() => uniqueValues(parseIdList(form.collaboratorIds).map(String)));
  const viewerTags = computed(() => uniqueValues(parseIdList(form.viewerIds).map(String)));

  function addQuestion(type: QuestionType = "single") {
    form.questions.push(createQuestion(type));
  }

  function removeQuestion(index: number) {
    if (form.questions.length === 1) {
      form.questions[0] = createQuestion();
      return;
    }
    form.questions.splice(index, 1);
  }

  function addOption(questionIndex: number) {
    form.questions[questionIndex].options.push(createEmptyOption());
  }

  function removeOption(questionIndex: number, optionIndex: number) {
    const options = form.questions[questionIndex].options;
    if (options.length <= 2) {
      return;
    }
    options.splice(optionIndex, 1);
  }

  function updateQuestionType(questionIndex: number, nextType: QuestionType) {
    const nextQuestion = createQuestion(nextType);
    const currentQuestion = form.questions[questionIndex];
    currentQuestion.type = nextType;
    currentQuestion.options = nextQuestion.options;
    currentQuestion.textInputMode = nextQuestion.textInputMode;
    currentQuestion.textMinLength = nextQuestion.textMinLength;
    currentQuestion.textMaxLength = nextQuestion.textMaxLength;
  }

  function removeNamedUserTag(value: string) {
    form.namedUserIds = removeValueFromList(form.namedUserIds, value);
  }

  function removeNamedOrgTag(value: string) {
    form.namedOrgIds = removeValueFromList(form.namedOrgIds, value);
  }

  function removeCollaboratorTag(value: string) {
    form.collaboratorIds = removeValueFromList(form.collaboratorIds, value);
  }

  function removeViewerTag(value: string) {
    form.viewerIds = removeValueFromList(form.viewerIds, value);
  }

  async function load(id: number) {
    loading.value = true;
    errorMessage.value = "";
    successMessage.value = "";

    try {
      const detail = await getSurveyDetail(id);
      surveyID.value = id;
      mode.value = "edit";
      status.value = detail.status;
      form.title = detail.title;
      form.description = detail.description;
      form.type = detail.type;
      fillNamedScope(form, detail.audienceRules ?? []);
      fillAccessGrants(form, detail.accessGrants ?? []);
      fillQuestions(form, detail.questions ?? []);
    } catch {
      errorMessage.value = "Failed to load survey detail.";
    } finally {
      loading.value = false;
    }
  }

  async function submit() {
    loading.value = true;
    errorMessage.value = "";
    successMessage.value = "";

    try {
      if (mode.value === "edit" && surveyID.value !== null) {
        await updateSurvey(surveyID.value, {
          actorId: 1001,
          title: form.title,
          description: form.description,
          audienceRules: buildAudienceRules(form),
          accessGrants: buildAccessGrants(form),
          ...(structureLocked.value ? {} : { questions: buildQuestions(form) })
        });
        successMessage.value = "Survey metadata updated.";
      } else {
        await createSurvey({
          actorId: 1001,
          title: form.title,
          description: form.description,
          type: form.type,
          audienceRules: buildAudienceRules(form),
          accessGrants: buildAccessGrants(form),
          questions: buildQuestions(form)
        });
        successMessage.value = "Survey draft saved.";
      }
    } catch {
      errorMessage.value = mode.value === "edit" ? "Failed to update survey." : "Failed to save survey.";
    } finally {
      loading.value = false;
    }
  }

  return {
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
  };
}
