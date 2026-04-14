export type SurveyErrorCode =
  | "NOT_PUBLISHED"
  | "SURVEY_CLOSED"
  | "SURVEY_ARCHIVED"
  | "SURVEY_DELETED"
  | "LOGIN_REQUIRED"
  | "NO_ACCESS"
  | "REMOVED_FROM_AUDIENCE"
  | "SUBMIT_FAILED"
  | "EXPORT_FAILED"
  | "UNKNOWN";

export interface SurveyErrorState {
  code: SurveyErrorCode;
  title: string;
  message: string;
}

export class SurveyApiError extends Error {
  code: SurveyErrorCode;

  constructor(code: SurveyErrorCode, message?: string) {
    super(message ?? code);
    this.name = "SurveyApiError";
    this.code = code;
  }
}

const ERROR_STATES: Record<SurveyErrorCode, SurveyErrorState> = {
  NOT_PUBLISHED: {
    code: "NOT_PUBLISHED",
    title: "问卷未发布",
    message: "该问卷尚未发布，暂时不能访问。"
  },
  SURVEY_CLOSED: {
    code: "SURVEY_CLOSED",
    title: "问卷已结束",
    message: "该问卷已结束，当前不能继续填写。"
  },
  SURVEY_ARCHIVED: {
    code: "SURVEY_ARCHIVED",
    title: "问卷已归档",
    message: "该问卷已归档，当前不能继续访问。"
  },
  SURVEY_DELETED: {
    code: "SURVEY_DELETED",
    title: "问卷已删除",
    message: "该问卷已删除，当前不能继续访问。"
  },
  LOGIN_REQUIRED: {
    code: "LOGIN_REQUIRED",
    title: "需要登录",
    message: "请先登录后再访问实名问卷。"
  },
  NO_ACCESS: {
    code: "NO_ACCESS",
    title: "无权访问",
    message: "你当前没有权限执行这个操作。"
  },
  REMOVED_FROM_AUDIENCE: {
    code: "REMOVED_FROM_AUDIENCE",
    title: "已不在发放范围内",
    message: "你已不在当前问卷的实名发放范围内。"
  },
  SUBMIT_FAILED: {
    code: "SUBMIT_FAILED",
    title: "提交失败",
    message: "提交问卷时出现问题，请稍后重试。"
  },
  EXPORT_FAILED: {
    code: "EXPORT_FAILED",
    title: "导出失败",
    message: "导出结果时出现问题，请稍后重试。"
  },
  UNKNOWN: {
    code: "UNKNOWN",
    title: "操作失败",
    message: "系统暂时无法完成当前操作，请稍后重试。"
  }
};

export function mapSurveyErrorState(error: unknown): SurveyErrorState {
  if (error instanceof SurveyApiError) {
    return ERROR_STATES[error.code] ?? ERROR_STATES.UNKNOWN;
  }

  return ERROR_STATES.UNKNOWN;
}
