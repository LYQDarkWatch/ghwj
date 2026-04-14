import { ref } from "vue";
import { getMySubmissions, type MySubmissionItem } from "@/api/surveys";
import { useCurrentUser } from "@/stores/currentUser";

export function useMySubmissions() {
  const currentUser = useCurrentUser();
  const items = ref<MySubmissionItem[]>([]);
  const loading = ref(false);
  const error = ref("");

  async function load() {
    loading.value = true;
    error.value = "";

    try {
      const response = await getMySubmissions(currentUser.id);
      items.value = response.items;
    } catch {
      items.value = [];
      error.value = "提交记录加载失败，请稍后重试。";
    } finally {
      loading.value = false;
    }
  }

  return {
    error,
    items,
    load,
    loading
  };
}
