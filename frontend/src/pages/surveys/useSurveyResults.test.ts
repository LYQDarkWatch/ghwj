import { describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import { SurveyApiError } from "@/components/surveys/ErrorState";
import * as currentUserStore from "@/stores/currentUser";
import { useSurveyResults } from "./useSurveyResults";

describe("useSurveyResults", () => {
  it("loads survey results by id", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 4001,
      name: "部门负责人",
      orgId: "org-east",
      role: "department_leader"
    });
    vi.spyOn(surveysApi, "getSurveyResults").mockResolvedValue({
      surveyId: 2,
      surveyTitle: "培训反馈问卷",
      surveyType: "named",
      status: "published",
      targetCount: 12,
      submittedCount: 5,
      pendingCount: 7,
      questionCount: 3
    });

    const model = useSurveyResults();
    await model.load(2);
    await nextTick();

    expect(surveysApi.getSurveyResults).toHaveBeenCalledWith(2, {
      userId: 4001,
      role: "department_leader",
      orgId: "org-east"
    });
    expect(model.results.value?.surveyTitle).toBe("培训反馈问卷");
    expect(model.error.value).toBe("");
  });

  it("maps typed survey api errors into user-friendly result error state", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 2001,
      name: "演示用户",
      orgId: "org-east",
      role: "survey_admin"
    });
    vi.spyOn(surveysApi, "getSurveyResults").mockRejectedValue(new SurveyApiError("NO_ACCESS"));

    const model = useSurveyResults();
    await model.load(5);
    await nextTick();

    expect(model.results.value).toBeNull();
    expect(model.error.value).toBe("你当前没有权限执行这个操作。");
    expect(model.errorState.value).toMatchObject({
      code: "NO_ACCESS",
      title: "无权访问"
    });
  });
});
