import { ref } from "vue";
import { getMyTodos, type MyTodoItem } from "@/api/surveys";
import { useCurrentUser } from "@/stores/currentUser";

export function useMyTodos() {
  const currentUser = useCurrentUser();
  const items = ref<MyTodoItem[]>([]);
  const loading = ref(false);
  const error = ref("");

  async function load() {
    loading.value = true;
    error.value = "";

    try {
      const response = await getMyTodos(currentUser.id);
      items.value = response.items;
    } catch {
      items.value = [];
      error.value = "待办列表加载失败，请稍后重试。";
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
