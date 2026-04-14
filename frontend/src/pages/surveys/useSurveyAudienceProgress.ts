import { ref } from "vue";
import { getSurveyAudienceProgress, type SurveyAudienceProgressItem } from "@/api/surveys";
import { mapSurveyErrorState } from "@/components/surveys/ErrorState";

export function useSurveyAudienceProgress() {
  const items = ref<SurveyAudienceProgressItem[]>([]);
  const loading = ref(false);
  const error = ref("");
  const errorState = ref<ReturnType<typeof mapSurveyErrorState> | null>(null);

  async function load(id: number) {
    loading.value = true;
    error.value = "";
    errorState.value = null;

    try {
      const response = await getSurveyAudienceProgress(id);
      items.value = response.items;
    } catch (caughtError) {
      items.value = [];
      errorState.value = mapSurveyErrorState(caughtError);
      error.value = errorState.value.message;
    } finally {
      loading.value = false;
    }
  }

  return {
    error,
    errorState,
    items,
    load,
    loading
  };
}
