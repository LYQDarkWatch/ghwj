import { describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import * as currentUserStore from "@/stores/currentUser";
import { useMySubmissions } from "./useMySubmissions";

describe("useMySubmissions", () => {
  it("loads personal questionnaire records for current user", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 9527,
      name: "测试用户",
      orgId: "org-east"
    });
    vi.spyOn(surveysApi, "getMySubmissions").mockResolvedValue({
      items: [
        {
          surveyId: 4,
          surveyTitle: "Submitted Named Survey",
          surveyType: "named",
          status: "submitted"
        },
        {
          surveyId: 5,
          surveyTitle: "Closed Named Survey",
          surveyType: "named",
          status: "expired_unsubmitted"
        }
      ]
    });

    const model = useMySubmissions();
    await model.load();
    await nextTick();

    expect(surveysApi.getMySubmissions).toHaveBeenCalledWith(9527);
    expect(model.items.value).toHaveLength(2);
    expect(model.items.value[0].status).toBe("submitted");
    expect(model.items.value[1].status).toBe("expired_unsubmitted");
  });
});
