import { describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import { SurveyApiError } from "@/components/surveys/ErrorState";
import * as currentUserStore from "@/stores/currentUser";
import { useSurveyResultSubmissions } from "./useSurveyResultSubmissions";

describe("useSurveyResultSubmissions", () => {
  it("loads result submissions by survey id", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 4001,
      name: "部门负责人",
      orgId: "org-east",
      role: "department_leader"
    });
    vi.spyOn(surveysApi, "getSurveyResultSubmissions").mockResolvedValue({
      items: [
        {
          submissionId: 1,
          surveyId: 2,
          submitterId: 2001,
          submitterName: "Demo User",
          submittedAt: "2026-04-15T10:00:00+08:00",
          answers: [
            { questionTitle: "Question 1", value: "A" },
            { questionTitle: "Question 2", value: "first" }
          ]
        }
      ]
    });

    const model = useSurveyResultSubmissions();
    await model.load(2);
    await nextTick();

    expect(surveysApi.getSurveyResultSubmissions).toHaveBeenCalledWith(2, {
      userId: 4001,
      role: "department_leader",
      orgId: "org-east"
    });
    expect(model.items.value).toHaveLength(1);
    expect(model.items.value[0].submitterName).toBe("Demo User");
    expect(model.error.value).toBe("");
  });

  it("maps typed survey api errors into submission-list error state", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 2001,
      name: "演示用户",
      orgId: "org-east",
      role: "survey_admin"
    });
    vi.spyOn(surveysApi, "getSurveyResultSubmissions").mockRejectedValue(new SurveyApiError("NO_ACCESS"));

    const model = useSurveyResultSubmissions();
    await model.load(2);
    await nextTick();

    expect(model.items.value).toEqual([]);
    expect(model.error.value).toBe("你当前没有权限执行这个操作。");
  });
});
