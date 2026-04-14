import { describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import { useSurveyResults } from "./useSurveyResults";

describe("useSurveyResults", () => {
  it("loads survey results by id", async () => {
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

    expect(model.results.value?.surveyTitle).toBe("培训反馈问卷");
    expect(model.error.value).toBe("");
  });
});
