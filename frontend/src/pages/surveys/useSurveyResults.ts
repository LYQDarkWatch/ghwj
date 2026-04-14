import { ref } from "vue";
import { getSurveyResults, type SurveyResults } from "@/api/surveys";

export function useSurveyResults() {
  const results = ref<SurveyResults | null>(null);
  const loading = ref(false);
  const error = ref("");

  async function load(id: number) {
    loading.value = true;
    error.value = "";

    try {
      results.value = await getSurveyResults(id);
    } catch {
      results.value = null;
      error.value = "问卷结果加载失败，请稍后重试。";
    } finally {
      loading.value = false;
    }
  }

  return {
    error,
    load,
    loading,
    results
  };
}
