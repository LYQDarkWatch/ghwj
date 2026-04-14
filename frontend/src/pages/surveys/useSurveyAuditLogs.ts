import { ref } from "vue";
import { getSurveyAuditLogs, type SurveyAuditLogItem } from "@/api/surveys";
import { mapSurveyErrorState } from "@/components/surveys/ErrorState";
import { useCurrentUser } from "@/stores/currentUser";

export function useSurveyAuditLogs() {
  const currentUser = useCurrentUser();
  const items = ref<SurveyAuditLogItem[]>([]);
  const loading = ref(false);
  const error = ref("");
  const errorState = ref<ReturnType<typeof mapSurveyErrorState> | null>(null);

  async function load(id: number) {
    loading.value = true;
    error.value = "";
    errorState.value = null;

    try {
      const response = await getSurveyAuditLogs(id, currentUser.id);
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
