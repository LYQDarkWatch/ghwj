import { describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import * as currentUserStore from "@/stores/currentUser";
import { useMyNotifications } from "./useMyNotifications";

describe("useMyNotifications", () => {
  it("loads notifications and marks one as read", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 9527,
      name: "测试用户",
      orgId: "org-east"
    });
    vi.spyOn(surveysApi, "getMyNotifications").mockResolvedValue({
      items: [
        {
          id: 9,
          surveyId: 3,
          type: "new_survey",
          title: "新问卷待填写",
          content: "Pending Named Survey",
          isRead: false
        }
      ]
    });
    vi.spyOn(surveysApi, "markNotificationRead").mockResolvedValue({
      id: 9,
      isRead: true
    });

    const model = useMyNotifications();
    await model.load();
    await nextTick();

    expect(surveysApi.getMyNotifications).toHaveBeenCalledWith(9527);
    expect(model.items.value[0].isRead).toBe(false);

    await model.markRead(9);
    await nextTick();

    expect(surveysApi.markNotificationRead).toHaveBeenCalledWith(9527, 9);
    expect(model.items.value[0].isRead).toBe(true);
  });
});
