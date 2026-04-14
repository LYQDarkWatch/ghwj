import { describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import { SurveyApiError } from "@/components/surveys/ErrorState";
import * as currentUserStore from "@/stores/currentUser";
import { useSurveyAuditLogs } from "./useSurveyAuditLogs";

describe("useSurveyAuditLogs", () => {
  it("loads survey audit logs for the current user", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 9527,
      name: "测试用户",
      orgId: "org-east"
    });
    vi.spyOn(surveysApi, "getSurveyAuditLogs").mockResolvedValue({
      items: [
        {
          id: 1,
          surveyId: 2,
          actorUserId: 1001,
          actionType: "publish",
          actionSummary: "发布问卷",
          createdAt: "2026-04-15T10:00:00+08:00"
        }
      ]
    });

    const model = useSurveyAuditLogs();
    await model.load(2);
    await nextTick();

    expect(surveysApi.getSurveyAuditLogs).toHaveBeenCalledWith(2, 9527);
    expect(model.items.value).toHaveLength(1);
    expect(model.error.value).toBe("");
  });

  it("maps typed survey api errors into user-friendly audit-log error state", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 9527,
      name: "测试用户",
      orgId: "org-east"
    });
    vi.spyOn(surveysApi, "getSurveyAuditLogs").mockRejectedValue(new SurveyApiError("NO_ACCESS"));

    const model = useSurveyAuditLogs();
    await model.load(2);
    await nextTick();

    expect(model.items.value).toEqual([]);
    expect(model.error.value).toBe("你当前没有权限执行这个操作。");
    expect(model.errorState.value).toMatchObject({
      code: "NO_ACCESS",
      title: "无权访问"
    });
  });
});
