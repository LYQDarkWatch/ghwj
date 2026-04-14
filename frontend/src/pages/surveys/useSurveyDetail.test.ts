import { describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import { SurveyApiError } from "@/components/surveys/ErrorState";
import { useSurveyDetail } from "./useSurveyDetail";

describe("useSurveyDetail", () => {
  it("loads survey detail by id", async () => {
    vi.spyOn(surveysApi, "getSurveyDetail").mockResolvedValue({
      id: 2,
      title: "Training Feedback",
      description: "Detail load",
      type: "named",
      status: "published",
      shareToken: "token-2",
      createdBy: 1001,
      questionCount: 3,
      audienceRuleCount: 4,
      accessGrantCount: 2,
      questions: [],
      audienceRules: [],
      accessGrants: []
    });

    const model = useSurveyDetail();
    await model.load(2);
    await nextTick();

    expect(model.detail.value?.title).toBe("Training Feedback");
    expect(model.error.value).toBe("");
  });

  it("builds question, audience, and access summaries for the detail page", async () => {
    vi.spyOn(surveysApi, "getSurveyDetail").mockResolvedValue({
      id: 8,
      title: "Manager Enablement",
      description: "Detail summary",
      type: "named",
      status: "draft",
      shareToken: "token-8",
      createdBy: 1001,
      questionCount: 2,
      audienceRuleCount: 3,
      accessGrantCount: 2,
      audienceRules: [
        { type: "all_named_users" },
        { type: "named_user", targetUserId: 2001 },
        { type: "named_org", targetOrgId: "org-east" }
      ],
      accessGrants: [
        { userId: 3001, type: "collaborator" },
        { userId: 3002, type: "viewer" }
      ],
      questions: [
        {
          id: 11,
          title: "How clear was the brief?",
          type: "single",
          isRequired: true,
          options: [{ content: "Clear" }, { content: "Needs work" }]
        },
        {
          id: 12,
          title: "What should improve next?",
          type: "text",
          isRequired: false,
          textInputMode: "multi_line",
          textMinLength: 10,
          textMaxLength: 200,
          options: []
        }
      ]
    });

    const model = useSurveyDetail();
    await model.load(8);
    await nextTick();

    expect(model.audienceSummary.value).toEqual([
      "All logged-in users",
      "Named users: 2001",
      "Named orgs: org-east"
    ]);
    expect(model.accessSummary.value).toEqual([
      "Collaborators: 3001",
      "Viewers: 3002"
    ]);
    expect(model.questionSummaries.value).toEqual([
      "1. [Single Choice] How clear was the brief? (required) Options: Clear / Needs work",
      "2. [Text] What should improve next? Multi line, 10-200 chars"
    ]);
  });

  it("maps typed survey api errors into user-friendly detail error state", async () => {
    vi.spyOn(surveysApi, "getSurveyDetail").mockRejectedValue(new SurveyApiError("SURVEY_ARCHIVED"));

    const model = useSurveyDetail();
    await model.load(9);
    await nextTick();

    expect(model.detail.value).toBeNull();
    expect(model.error.value).toBe("该问卷已归档，当前不能继续访问。");
    expect(model.errorState.value).toMatchObject({
      code: "SURVEY_ARCHIVED",
      title: "问卷已归档"
    });
  });
});
