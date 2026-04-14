import { describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import { SurveyApiError } from "@/components/surveys/ErrorState";
import * as currentUserStore from "@/stores/currentUser";
import { useSurveyQuestionSummaries } from "./useSurveyQuestionSummaries";

describe("useSurveyQuestionSummaries", () => {
  it("loads question summaries by survey id", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 4001,
      name: "部门负责人",
      orgId: "org-east",
      role: "department_leader"
    });
    vi.spyOn(surveysApi, "getSurveyQuestionSummaries").mockResolvedValue({
      items: [
        {
          questionTitle: "Question 1",
          questionType: "single",
          responseCount: 2,
          optionCounts: [
            { option: "A", count: 1 },
            { option: "B", count: 1 }
          ],
          sampleAnswers: []
        }
      ]
    });

    const model = useSurveyQuestionSummaries();
    await model.load(2);
    await nextTick();

    expect(surveysApi.getSurveyQuestionSummaries).toHaveBeenCalledWith(2, {
      userId: 4001,
      role: "department_leader",
      orgId: "org-east"
    });
    expect(model.items.value).toHaveLength(1);
    expect(model.items.value[0].questionTitle).toBe("Question 1");
    expect(model.error.value).toBe("");
  });

  it("maps typed survey api errors into question-summary error state", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 2001,
      name: "演示用户",
      orgId: "org-east",
      role: "survey_admin"
    });
    vi.spyOn(surveysApi, "getSurveyQuestionSummaries").mockRejectedValue(new SurveyApiError("NO_ACCESS"));

    const model = useSurveyQuestionSummaries();
    await model.load(2);
    await nextTick();

    expect(model.items.value).toEqual([]);
    expect(model.error.value).toBe("你当前没有权限执行这个操作。");
  });
});
