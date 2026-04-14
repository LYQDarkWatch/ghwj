import { ref } from "vue";
import { getSurveyResults, type SurveyResults } from "@/api/surveys";
import { mapSurveyErrorState } from "@/components/surveys/ErrorState";

export function useSurveyResults() {
  const results = ref<SurveyResults | null>(null);
  const loading = ref(false);
  const error = ref("");
  const errorState = ref<ReturnType<typeof mapSurveyErrorState> | null>(null);

  async function load(id: number) {
    loading.value = true;
    error.value = "";
    errorState.value = null;

    try {
      results.value = await getSurveyResults(id);
    } catch (caughtError) {
      results.value = null;
      errorState.value = mapSurveyErrorState(caughtError);
      error.value = errorState.value.message;
    } finally {
      loading.value = false;
    }
  }

  return {
    error,
    errorState,
    load,
    loading,
    results
  };
}
