import { ref } from "vue";
import { getMyNotifications, markNotificationRead, type MyNotificationItem } from "@/api/surveys";
import { useCurrentUser } from "@/stores/currentUser";

export function useMyNotifications() {
  const currentUser = useCurrentUser();
  const items = ref<MyNotificationItem[]>([]);
  const loading = ref(false);
  const error = ref("");

  async function load() {
    loading.value = true;
    error.value = "";

    try {
      const response = await getMyNotifications(currentUser.id);
      items.value = response.items;
    } catch {
      items.value = [];
      error.value = "通知列表加载失败，请稍后重试。";
    } finally {
      loading.value = false;
    }
  }

  async function markRead(notificationId: number) {
    await markNotificationRead(currentUser.id, notificationId);
    items.value = items.value.map((item) =>
      item.id === notificationId
        ? {
            ...item,
            isRead: true
          }
        : item
    );
  }

  return {
    error,
    items,
    load,
    loading,
    markRead
  };
}
