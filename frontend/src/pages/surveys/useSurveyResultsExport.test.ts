// @vitest-environment jsdom

import { beforeEach, describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import { SurveyApiError } from "@/components/surveys/ErrorState";
import * as currentUserStore from "@/stores/currentUser";
import { useSurveyResultsExport } from "./useSurveyResultsExport";

describe("useSurveyResultsExport", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it("downloads survey result workbook and exposes success message", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 4001,
      name: "部门负责人",
      orgId: "org-east",
      role: "department_leader"
    });
    const blob = new Blob(["xlsx"], { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" });
    vi.spyOn(surveysApi, "exportSurveyResultsWorkbook").mockResolvedValue({
      blob,
      filename: "survey-2-results.xlsx"
    });

    const createObjectURL = vi.fn().mockReturnValue("blob:survey-results");
    const revokeObjectURL = vi.fn();
    vi.stubGlobal("URL", { createObjectURL, revokeObjectURL });

    const anchor = {
      click: vi.fn(),
      href: "",
      download: ""
    };
    vi.spyOn(document, "createElement").mockReturnValue(anchor as unknown as HTMLAnchorElement);

    const model = useSurveyResultsExport();
    await model.exportWorkbook(2);
    await nextTick();

    expect(surveysApi.exportSurveyResultsWorkbook).toHaveBeenCalledWith(2, {
      userId: 4001,
      role: "department_leader",
      orgId: "org-east"
    });
    expect(createObjectURL).toHaveBeenCalledWith(blob);
    expect(anchor.download).toBe("survey-2-results.xlsx");
    expect(anchor.click).toHaveBeenCalled();
    expect(model.message.value).toBe("结果明细已开始导出。");
    expect(model.error.value).toBe("");
    expect(revokeObjectURL).toHaveBeenCalledWith("blob:survey-results");
  });

  it("maps typed survey api errors into user-friendly export error state", async () => {
    vi.spyOn(currentUserStore, "useCurrentUser").mockReturnValue({
      id: 2001,
      name: "演示用户",
      orgId: "org-east",
      role: "survey_admin"
    });
    vi.spyOn(surveysApi, "exportSurveyResultsWorkbook").mockRejectedValue(new SurveyApiError("EXPORT_FAILED"));

    const model = useSurveyResultsExport();
    await model.exportWorkbook(8);
    await nextTick();

    expect(model.message.value).toBe("");
    expect(model.error.value).toBe("系统暂时无法导出当前问卷结果，请稍后重试。");
    expect(model.errorState.value).toMatchObject({
      code: "EXPORT_FAILED"
    });
  });
});
