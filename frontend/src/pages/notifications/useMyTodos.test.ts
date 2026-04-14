import { describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import * as currentUserStore from "@/stores/currentUser";
import { useMyTodos } from "./useMyTodos";

describe("useMyTodos", () => {
  it("loads named questionnaire todos for current user", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 9527,
      name: "测试用户",
      orgId: "org-east"
    });
    vi.spyOn(surveysApi, "getMyTodos").mockResolvedValue({
      items: [
        {
          surveyId: 3,
          surveyTitle: "Pending Named Survey",
          surveyType: "named",
          status: "pending"
        }
      ]
    });

    const model = useMyTodos();
    await model.load();
    await nextTick();

    expect(surveysApi.getMyTodos).toHaveBeenCalledWith(9527);
    expect(model.items.value).toHaveLength(1);
    expect(model.items.value[0].surveyTitle).toBe("Pending Named Survey");
  });
});
