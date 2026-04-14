import { afterEach, describe, expect, it, vi } from "vitest";
import {
  exportSurveyResultsWorkbook,
  getSurveyAudienceProgress,
  getSurveyAuditLogs,
  getSurveyForm,
  getSurveyQuestionSummaries,
  getSurveyResultSubmissions,
  getSurveyResults,
  submitSurvey,
  updateSurvey
} from "../../src/api/surveys";
import { SurveyApiError, mapSurveyErrorState } from "../../src/components/surveys/ErrorState";

describe("questionnaire phase1 regression", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("supports anonymous repeated submission and result refresh", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          submissionId: 11,
          surveyId: 5,
          surveyTitle: "Anonymous Survey",
          status: "submitted",
          submittedAt: "2026-04-15T10:00:00+08:00",
          answers: [{ questionTitle: "Q1", value: "A" }]
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          submissionId: 12,
          surveyId: 5,
          surveyTitle: "Anonymous Survey",
          status: "submitted",
          submittedAt: "2026-04-15T10:05:00+08:00",
          answers: [{ questionTitle: "Q1", value: "B" }]
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          surveyId: 5,
          surveyTitle: "Anonymous Survey",
          surveyType: "anonymous",
          status: "published",
          targetCount: 0,
          submittedCount: 2,
          pendingCount: 0,
          questionCount: 1
        })
      });
    vi.stubGlobal("fetch", fetchMock);

    const first = await submitSurvey(5, {
      submitterName: "Anonymous",
      answers: [{ questionTitle: "Q1", questionType: "single", value: "A" }]
    });
    const second = await submitSurvey(5, {
      submitterName: "Anonymous",
      answers: [{ questionTitle: "Q1", questionType: "single", value: "B" }]
    });
    const results = await getSurveyResults(5);

    expect(first.submissionId).not.toBe(second.submissionId);
    expect(results.submittedCount).toBe(2);
  });

  it("keeps named refill flow and metadata-only update behavior stable", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          surveyId: 6,
          title: "Named Survey",
          description: "Refill flow",
          type: "named",
          existingAnswers: [{ questionTitle: "Question 1", value: "first" }],
          questions: [
            {
              title: "Question 1",
              type: "text",
              isRequired: true,
              options: []
            }
          ]
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          id: 6,
          title: "Named Survey Updated",
          description: "Metadata updated",
          status: "published",
          audienceRuleCount: 1,
          accessGrantCount: 1
        })
      });
    vi.stubGlobal("fetch", fetchMock);

    const form = await getSurveyForm(6, 9527);
    const updated = await updateSurvey(6, {
      actorId: 1001,
      title: "Named Survey Updated",
      description: "Metadata updated",
      audienceRules: [{ type: "named_user", targetUserId: 9527 }],
      accessGrants: [{ userId: 3001, type: "viewer" }]
    });

    expect(form.existingAnswers?.[0].value).toBe("first");
    expect(updated.title).toBe("Named Survey Updated");
  });

  it("preserves explicit error states and audit visibility for release smoke", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({
        ok: false,
        json: async () => ({
          code: "REMOVED_FROM_AUDIENCE",
          message: "removed from audience"
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          items: [
            {
              id: 1,
              surveyId: 9,
              actorUserId: 1001,
              actionType: "publish",
              actionSummary: "publish survey",
              createdAt: "2026-04-15T10:00:00+08:00"
            }
          ]
        })
      });
    vi.stubGlobal("fetch", fetchMock);

    const loadPromise = getSurveyForm(9, 9527);
    await expect(loadPromise).rejects.toBeInstanceOf(SurveyApiError);
    await expect(loadPromise).rejects.toMatchObject({
      code: "REMOVED_FROM_AUDIENCE"
    });

    const auditLogs = await getSurveyAuditLogs(9, 1001);
    const errorState = mapSurveyErrorState(new SurveyApiError("NO_ACCESS"));

    expect(auditLogs.items[0].actionType).toBe("publish");
    expect(errorState.message).toBe("你当前没有权限执行这个操作。");
  });

  it("keeps result page summary, question stats, audience progress, detail list, and export aligned", async () => {
    const workbook = new Blob(["xlsx"], {
      type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
    });
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          surveyId: 12,
          surveyTitle: "Named Result Survey",
          surveyType: "named",
          status: "published",
          targetCount: 2,
          submittedCount: 1,
          pendingCount: 1,
          questionCount: 2
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          items: [
            {
              questionTitle: "Question 1",
              questionType: "single",
              responseCount: 1,
              optionCounts: [{ option: "A", count: 1 }],
              sampleAnswers: []
            }
          ]
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          items: [
            {
              userId: 2001,
              orgId: "org-east",
              submitted: true,
              submittedAt: "2026-04-15T10:00:00+08:00"
            },
            {
              userId: 2002,
              orgId: "org-south",
              submitted: false,
              submittedAt: null
            }
          ]
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          items: [
            {
              submissionId: 1,
              surveyId: 12,
              submitterId: 2001,
              submitterName: "Demo User",
              submittedAt: "2026-04-15T10:00:00+08:00",
              answers: [{ questionTitle: "Question 1", value: "A" }]
            }
          ]
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        blob: async () => workbook,
        headers: {
          get: (name: string) => (name === "Content-Disposition" ? 'attachment; filename="survey-12-results.xlsx"' : null)
        }
      });
    vi.stubGlobal("fetch", fetchMock);

    const results = await getSurveyResults(12);
    const questionSummaries = await getSurveyQuestionSummaries(12);
    const audienceProgress = await getSurveyAudienceProgress(12);
    const submissions = await getSurveyResultSubmissions(12);
    const exported = await exportSurveyResultsWorkbook(12);

    expect(results.pendingCount).toBe(1);
    expect(questionSummaries.items[0].questionTitle).toBe("Question 1");
    expect(audienceProgress.items[0].submitted).toBe(true);
    expect(audienceProgress.items[1].submitted).toBe(false);
    expect(submissions.items[0].submitterName).toBe("Demo User");
    expect(exported.filename).toBe("survey-12-results.xlsx");
  });
});
