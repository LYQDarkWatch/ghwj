import { describe, expect, it } from "vitest";
import { SurveyApiError, mapSurveyErrorState } from "./ErrorState";

describe("survey error state", () => {
  it("maps explicit backend survey codes to friendly UI states", () => {
    expect(mapSurveyErrorState(new SurveyApiError("LOGIN_REQUIRED"))).toMatchObject({
      code: "LOGIN_REQUIRED",
      title: "需要登录",
      message: "请先登录后再访问实名问卷。"
    });

    expect(mapSurveyErrorState(new SurveyApiError("REMOVED_FROM_AUDIENCE"))).toMatchObject({
      code: "REMOVED_FROM_AUDIENCE",
      title: "已不在发放范围内",
      message: "你已不在当前问卷的实名发放范围内。"
    });

    expect(mapSurveyErrorState(new SurveyApiError("SURVEY_CLOSED"))).toMatchObject({
      code: "SURVEY_CLOSED",
      title: "问卷已结束",
      message: "该问卷已结束，当前不能继续填写。"
    });
  });

  it("falls back to a generic state for unknown errors", () => {
    expect(mapSurveyErrorState(new Error("boom"))).toMatchObject({
      code: "UNKNOWN",
      title: "操作失败",
      message: "系统暂时无法完成当前操作，请稍后重试。"
    });
  });
});
