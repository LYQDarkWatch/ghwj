import { describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import { SurveyApiError } from "@/components/surveys/ErrorState";
import * as currentUserStore from "@/stores/currentUser";
import { useSurveyForm } from "./useSurveyForm";

describe("useSurveyForm", () => {
  it("loads survey form and submits answers", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 9527,
      name: "测试用户",
      orgId: "org-east"
    });
    vi.spyOn(surveysApi, "getSurveyForm").mockResolvedValue({
      surveyId: 5,
      title: "Answer Flow Survey",
      description: "Fill and submit",
      type: "anonymous",
      existingAnswers: [],
      questions: [
        {
          title: "How clear was the page?",
          type: "single",
          isRequired: true,
          options: [{ content: "Clear" }, { content: "Needs work" }]
        },
        {
          title: "What should improve next?",
          type: "text",
          isRequired: false,
          textInputMode: "multi_line",
          textMinLength: 5,
          textMaxLength: 200,
          options: []
        }
      ]
    });
    const submitSpy = vi.spyOn(surveysApi, "submitSurvey").mockResolvedValue({
      submissionId: 7,
      surveyId: 5,
      surveyTitle: "Answer Flow Survey",
      status: "submitted",
      submittedAt: "2026-04-14T10:30:00+08:00",
      answers: [
        { questionTitle: "How clear was the page?", value: "Clear" },
        { questionTitle: "What should improve next?", value: "More examples" }
      ]
    });

    const model = useSurveyForm();
    await model.load(5);
    await nextTick();

    model.answers[0].value = "Clear";
    model.answers[1].value = "More examples";

    await model.submit();
    await nextTick();

    expect(surveysApi.getSurveyForm).toHaveBeenCalledWith(5, 9527);
    expect(model.form.value?.title).toBe("Answer Flow Survey");
    expect(submitSpy).toHaveBeenCalledWith(5, {
      submitterName: "Anonymous",
      answers: [
        { questionTitle: "How clear was the page?", questionType: "single", value: "Clear" },
        { questionTitle: "What should improve next?", questionType: "text", value: "More examples" }
      ]
    });
    expect(model.receipt.value?.status).toBe("submitted");
  });

  it("refills existing answers for named surveys and sends named submitter id", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 9527,
      name: "测试用户",
      orgId: "org-east"
    });
    vi.spyOn(surveysApi, "getSurveyForm").mockResolvedValue({
      surveyId: 6,
      title: "Named Refill Survey",
      description: "Refill flow",
      type: "named",
      existingAnswers: [
        { questionTitle: "Question 1", value: "A" },
        { questionTitle: "Question 2", value: "first" }
      ],
      questions: [
        {
          title: "Question 1",
          type: "single",
          isRequired: true,
          options: [{ content: "A" }, { content: "B" }]
        },
        {
          title: "Question 2",
          type: "text",
          isRequired: false,
          textInputMode: "multi_line",
          textMinLength: 5,
          textMaxLength: 200,
          options: []
        }
      ]
    });
    const submitSpy = vi.spyOn(surveysApi, "submitSurvey").mockResolvedValue({
      submissionId: 8,
      surveyId: 6,
      surveyTitle: "Named Refill Survey",
      status: "submitted",
      submittedAt: "2026-04-14T11:30:00+08:00",
      answers: [
        { questionTitle: "Question 1", value: "B" },
        { questionTitle: "Question 2", value: "second" }
      ]
    });

    const model = useSurveyForm();
    await model.load(6);
    await nextTick();

    expect(model.answers[0].value).toBe("A");
    expect(model.answers[1].value).toBe("first");

    model.answers[0].value = "B";
    model.answers[1].value = "second";

    await model.submit();
    await nextTick();

    expect(submitSpy).toHaveBeenCalledWith(6, {
      submitterId: 9527,
      submitterName: "Named User",
      answers: [
        { questionTitle: "Question 1", questionType: "single", value: "B" },
        { questionTitle: "Question 2", questionType: "text", value: "second" }
      ]
    });
  });

  it("maps typed survey api errors for load and submit flows", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 9527,
      name: "测试用户",
      orgId: "org-east"
    });
    vi.spyOn(surveysApi, "getSurveyForm").mockRejectedValueOnce(new SurveyApiError("LOGIN_REQUIRED"));

    const model = useSurveyForm();
    await model.load(10);
    await nextTick();

    expect(model.error.value).toBe("请先登录后再访问实名问卷。");
    expect(model.errorState.value).toMatchObject({
      code: "LOGIN_REQUIRED"
    });

    vi.spyOn(surveysApi, "getSurveyForm").mockResolvedValueOnce({
      surveyId: 10,
      title: "Submit Error Survey",
      description: "Submit",
      type: "named",
      existingAnswers: [],
      questions: [
        {
          title: "Question 1",
          type: "single",
          isRequired: true,
          options: [{ content: "A" }, { content: "B" }]
        }
      ]
    });
    vi.spyOn(surveysApi, "submitSurvey").mockRejectedValueOnce(new SurveyApiError("REMOVED_FROM_AUDIENCE"));

    await model.load(10);
    await nextTick();
    model.answers[0].value = "A";

    await model.submit();
    await nextTick();

    expect(model.error.value).toBe("你已不在当前问卷的实名发放范围内。");
    expect(model.errorState.value).toMatchObject({
      code: "REMOVED_FROM_AUDIENCE"
    });
  });
});
