import { reactive, ref } from "vue";
import { getSurveyForm, submitSurvey, type SurveyForm, type SurveySubmissionReceipt } from "@/api/surveys";
import { useCurrentUser } from "@/stores/currentUser";

interface AnswerFormItem {
  questionTitle: string;
  questionType: "single" | "multiple" | "boolean" | "text";
  value: string;
}

export function useSurveyForm() {
  const currentUser = useCurrentUser();
  const form = ref<SurveyForm | null>(null);
  const receipt = ref<SurveySubmissionReceipt | null>(null);
  const loading = ref(false);
  const submitting = ref(false);
  const error = ref("");
  const answers = reactive<AnswerFormItem[]>([]);

  async function load(id: number) {
    loading.value = true;
    error.value = "";
    receipt.value = null;
    answers.splice(0, answers.length);

    try {
      const loaded = await getSurveyForm(id, currentUser.id);
      form.value = loaded;
      for (const question of loaded.questions) {
        const existingAnswer = loaded.existingAnswers?.find((answer) => answer.questionTitle === question.title);
        answers.push({
          questionTitle: question.title,
          questionType: question.type,
          value: existingAnswer?.value ?? ""
        });
      }
    } catch {
      form.value = null;
      error.value = "Failed to load survey form.";
    } finally {
      loading.value = false;
    }
  }

  async function submit() {
    if (!form.value) {
      return;
    }

    submitting.value = true;
    error.value = "";

    try {
      receipt.value = await submitSurvey(form.value.surveyId, {
        ...(form.value.type === "named" ? { submitterId: currentUser.id } : {}),
        submitterName: form.value.type === "anonymous" ? "Anonymous" : "Named User",
        answers: answers.map((answer) => ({
          questionTitle: answer.questionTitle,
          questionType: answer.questionType,
          value: answer.value
        }))
      });
    } catch {
      error.value = "Failed to submit survey.";
    } finally {
      submitting.value = false;
    }
  }

  return {
    answers,
    error,
    form,
    load,
    loading,
    receipt,
    submit,
    submitting
  };
}
