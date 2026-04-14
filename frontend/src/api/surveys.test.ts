import { afterEach, describe, expect, it, vi } from "vitest";
import {
  closeSurvey,
  copySurvey,
  createSurvey,
  getSurveyDetail,
  getSurveyForm,
  getMySubmissions,
  getMyNotifications,
  getMyTodos,
  getSurveyResults,
  listSurveys,
  publishSurvey,
  markNotificationRead,
  submitSurvey,
  updateSurvey
} from "./surveys";

describe("surveys api", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("loads survey list from backend response", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({
          items: [
            {
              id: 1,
              title: "Employee Pulse",
              type: "anonymous",
              status: "draft",
              shareToken: "abc123"
            }
          ],
          page: {
            current: 1,
            pageSize: 20,
            total: 1
          }
        })
      })
    );

    const response = await listSurveys();

    expect(response.items).toHaveLength(1);
    expect(response.items[0]).toMatchObject({
      id: 1,
      title: "Employee Pulse",
      type: "anonymous",
      status: "draft",
      shareToken: "abc123"
    });
  });

  it("posts survey creation payload to backend", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        id: 2,
        title: "Training Feedback",
        type: "named",
        status: "draft",
        shareToken: "new-token"
      })
    });
    vi.stubGlobal("fetch", fetchMock);

    const created = await createSurvey({
      actorId: 1001,
      title: "Training Feedback",
      description: "Create route",
      type: "named",
      audienceRules: [
        { type: "all_named_users" },
        { type: "named_user", targetUserId: 2001 },
        { type: "named_org", targetOrgId: "org-east" }
      ],
      accessGrants: [
        { userId: 3001, type: "collaborator" },
        { userId: 3002, type: "viewer" }
      ],
      questions: [{ title: "Question 1", type: "single", isRequired: true, options: [] }]
    });

    expect(fetchMock).toHaveBeenCalledWith(
      "http://localhost:8080/api/v1/surveys",
      expect.objectContaining({
        method: "POST"
      })
    );
    expect(created.title).toBe("Training Feedback");
  });

  it("posts publish, copy, and close actions to backend", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({ id: 2, status: "published" })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({ id: 3, status: "draft" })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({ id: 2, status: "closed" })
      });
    vi.stubGlobal("fetch", fetchMock);

    await publishSurvey(2, "2026-04-13T16:00:00+08:00");
    await copySurvey(2, 1001);
    await closeSurvey(2, "2026-04-13T18:00:00+08:00", "manual_close");

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      "http://localhost:8080/api/v1/surveys/2/publish",
      expect.objectContaining({ method: "POST" })
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "http://localhost:8080/api/v1/surveys/2/copy",
      expect.objectContaining({ method: "POST" })
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      "http://localhost:8080/api/v1/surveys/2/close",
      expect.objectContaining({ method: "POST" })
    );
  });

  it("loads survey detail and results from backend", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          id: 2,
          title: "Training Feedback",
          description: "Detail route",
          type: "named",
          status: "published",
          shareToken: "token-2",
          createdBy: 1001,
          questionCount: 3,
          audienceRuleCount: 0,
          accessGrantCount: 0,
          questions: [],
          audienceRules: [],
          accessGrants: []
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          surveyId: 2,
          surveyTitle: "Training Feedback",
          surveyType: "named",
          status: "published",
          targetCount: 12,
          submittedCount: 5,
          pendingCount: 7,
          questionCount: 3
        })
      });
    vi.stubGlobal("fetch", fetchMock);

    const detail = await getSurveyDetail(2);
    const results = await getSurveyResults(2);

    expect(detail.title).toBe("Training Feedback");
    expect(results.submittedCount).toBe(5);
    expect(fetchMock).toHaveBeenNthCalledWith(1, "http://localhost:8080/api/v1/surveys/2");
    expect(fetchMock).toHaveBeenNthCalledWith(2, "http://localhost:8080/api/v1/surveys/2/results");
  });

  it("puts survey metadata update to backend", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        id: 2,
        title: "Training Feedback Updated",
        description: "Updated metadata",
        status: "published",
        audienceRuleCount: 2,
        accessGrantCount: 1
      })
    });
    vi.stubGlobal("fetch", fetchMock);

    const updated = await updateSurvey(2, {
      actorId: 1001,
      title: "Training Feedback Updated",
      description: "Updated metadata",
      audienceRules: [{ type: "all_named_users" }],
      accessGrants: [{ userId: 3002, type: "viewer" }]
    });

    expect(updated.title).toBe("Training Feedback Updated");
    expect(fetchMock).toHaveBeenCalledWith(
      "http://localhost:8080/api/v1/surveys/2",
      expect.objectContaining({
        method: "PUT"
      })
    );
  });

  it("loads survey form and posts a submission", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          surveyId: 5,
          title: "Answer Flow Survey",
          description: "Fill and submit",
          type: "anonymous",
          questions: [
            {
              title: "How clear was the page?",
              type: "single",
              isRequired: true,
              options: [{ content: "Clear" }, { content: "Needs work" }]
            }
          ]
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          submissionId: 7,
          surveyId: 5,
          surveyTitle: "Answer Flow Survey",
          status: "submitted",
          submittedAt: "2026-04-14T10:30:00+08:00",
          answers: [{ questionTitle: "How clear was the page?", value: "Clear" }]
        })
      });
    vi.stubGlobal("fetch", fetchMock);

    const form = await getSurveyForm(5);
    const receipt = await submitSurvey(5, {
      submitterName: "Anonymous",
      answers: [{ questionTitle: "How clear was the page?", questionType: "single", value: "Clear" }]
    });

    expect(form.title).toBe("Answer Flow Survey");
    expect(receipt.status).toBe("submitted");
    expect(fetchMock).toHaveBeenNthCalledWith(1, "http://localhost:8080/api/v1/surveys/5/form");
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "http://localhost:8080/api/v1/surveys/5/submissions",
      expect.objectContaining({ method: "POST" })
    );
  });

  it("loads named survey form with refill answers for current user", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        surveyId: 6,
        title: "Named Refill Survey",
        description: "Refill flow",
        type: "named",
        questions: [
          {
            title: "Question 1",
            type: "single",
            isRequired: true,
            options: [{ content: "A" }, { content: "B" }]
          }
        ],
        existingAnswers: [{ questionTitle: "Question 1", value: "A" }]
      })
    });
    vi.stubGlobal("fetch", fetchMock);

    const form = await getSurveyForm(6, 2001);

    expect(form.existingAnswers?.[0].value).toBe("A");
    expect(fetchMock).toHaveBeenCalledWith("http://localhost:8080/api/v1/surveys/6/form?userId=2001");
  });

  it("loads my todos and my submissions", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          items: [
            {
              surveyId: 3,
              surveyTitle: "Pending Named Survey",
              status: "pending"
            }
          ]
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          items: [
            {
              surveyId: 4,
              surveyTitle: "Submitted Named Survey",
              status: "submitted"
            }
          ]
        })
      });
    vi.stubGlobal("fetch", fetchMock);

    const todos = await getMyTodos(2001);
    const submissions = await getMySubmissions(2001);

    expect(todos.items[0].surveyTitle).toBe("Pending Named Survey");
    expect(submissions.items[0].status).toBe("submitted");
    expect(fetchMock).toHaveBeenNthCalledWith(1, "http://localhost:8080/api/v1/me/todos?userId=2001");
    expect(fetchMock).toHaveBeenNthCalledWith(2, "http://localhost:8080/api/v1/me/submissions?userId=2001");
  });

  it("loads notifications and marks them as read", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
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
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          id: 9,
          isRead: true
        })
      });
    vi.stubGlobal("fetch", fetchMock);

    const notifications = await getMyNotifications(2001);
    const updated = await markNotificationRead(2001, 9);

    expect(notifications.items[0].type).toBe("new_survey");
    expect(updated.isRead).toBe(true);
    expect(fetchMock).toHaveBeenNthCalledWith(1, "http://localhost:8080/api/v1/me/notifications?userId=2001");
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "http://localhost:8080/api/v1/me/notifications/9/read?userId=2001",
      expect.objectContaining({ method: "POST" })
    );
  });
});
