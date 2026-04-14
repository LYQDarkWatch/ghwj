import { computed, ref } from "vue";
import { getSurveyDetail, type AudienceRule, type SurveyDetail, type SurveyQuestion } from "@/api/surveys";
import { mapSurveyErrorState } from "@/components/surveys/ErrorState";

function summarizeAudience(rules: AudienceRule[]): string[] {
  const summaries: string[] = [];
  const namedUsers = rules.filter((rule) => rule.type === "named_user" && rule.targetUserId).map((rule) => rule.targetUserId);
  const namedOrgs = rules.filter((rule) => rule.type === "named_org" && rule.targetOrgId).map((rule) => rule.targetOrgId);

  if (rules.some((rule) => rule.type === "all_named_users")) {
    summaries.push("All logged-in users");
  }
  if (namedUsers.length) {
    summaries.push(`Named users: ${namedUsers.join(", ")}`);
  }
  if (namedOrgs.length) {
    summaries.push(`Named orgs: ${namedOrgs.join(", ")}`);
  }

  return summaries.length ? summaries : ["No named audience rules"];
}

function summarizeAccess(detail: SurveyDetail | null): string[] {
  if (!detail) {
    return [];
  }

  const collaborators = detail.accessGrants.filter((grant) => grant.type === "collaborator").map((grant) => grant.userId);
  const viewers = detail.accessGrants.filter((grant) => grant.type === "viewer").map((grant) => grant.userId);
  const summaries: string[] = [];

  if (collaborators.length) {
    summaries.push(`Collaborators: ${collaborators.join(", ")}`);
  }
  if (viewers.length) {
    summaries.push(`Viewers: ${viewers.join(", ")}`);
  }

  return summaries.length ? summaries : ["No survey-level access grants"];
}

function questionTypeLabel(type: SurveyQuestion["type"]): string {
  switch (type) {
    case "single":
      return "Single Choice";
    case "multiple":
      return "Multiple Choice";
    case "boolean":
      return "True / False";
    case "text":
      return "Text";
    default:
      return type;
  }
}

function summarizeQuestion(question: SurveyQuestion, index: number): string {
  const prefix = `${index + 1}. [${questionTypeLabel(question.type)}] ${question.title}`;
  const required = question.isRequired ? " (required)" : "";

  if (question.type === "single" || question.type === "multiple" || question.type === "boolean") {
    const optionText = question.options.length ? ` Options: ${question.options.map((option) => option.content).join(" / ")}` : "";
    return `${prefix}${required}${optionText}`;
  }

  if (question.type === "text") {
    const mode = question.textInputMode === "multi_line" ? "Multi line" : "Single line";
    const lengthText =
      typeof question.textMinLength === "number" && typeof question.textMaxLength === "number"
        ? `, ${question.textMinLength}-${question.textMaxLength} chars`
        : "";
    return `${prefix}${required} ${mode}${lengthText}`.trim();
  }

  return `${prefix}${required}`;
}

export function useSurveyDetail() {
  const detail = ref<SurveyDetail | null>(null);
  const loading = ref(false);
  const error = ref("");
  const errorState = ref<ReturnType<typeof mapSurveyErrorState> | null>(null);

  const audienceSummary = computed(() => summarizeAudience(detail.value?.audienceRules ?? []));
  const accessSummary = computed(() => summarizeAccess(detail.value));
  const questionSummaries = computed(() => (detail.value?.questions ?? []).map((question, index) => summarizeQuestion(question, index)));

  async function load(id: number) {
    loading.value = true;
    error.value = "";
    errorState.value = null;

    try {
      detail.value = await getSurveyDetail(id);
    } catch (caughtError) {
      detail.value = null;
      errorState.value = mapSurveyErrorState(caughtError);
      error.value = errorState.value.message;
    } finally {
      loading.value = false;
    }
  }

  return {
    accessSummary,
    audienceSummary,
    detail,
    error,
    errorState,
    load,
    loading,
    questionSummaries
  };
}
