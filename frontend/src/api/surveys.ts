export type SurveyType = "anonymous" | "named";
export type SurveyStatus = "draft" | "scheduled" | "published" | "closed" | "archived" | "deleted";
export type QuestionType = "single" | "multiple" | "boolean" | "text";
export type TextInputMode = "single_line" | "multi_line";

export interface QuestionOption {
  id?: number;
  content: string;
}

export interface SurveyQuestion {
  id?: number;
  title: string;
  type: QuestionType;
  isRequired: boolean;
  options: QuestionOption[];
  textInputMode?: TextInputMode;
  textMinLength?: number;
  textMaxLength?: number;
}

export interface AudienceRule {
  type: "all_named_users" | "named_user" | "named_org";
  targetUserId?: number;
  targetOrgId?: string;
}

export interface AccessGrant {
  userId: number;
  type: "collaborator" | "viewer";
}

export interface SurveyListItem {
  id: number;
  title: string;
  type: SurveyType;
  status: SurveyStatus;
  shareToken: string;
}

export interface SurveyListResponse {
  items: SurveyListItem[];
  page: {
    current: number;
    pageSize: number;
    total: number;
  };
}

export interface SurveyDetail {
  id: number;
  title: string;
  description: string;
  type: SurveyType;
  status: SurveyStatus;
  shareToken: string;
  createdBy: number;
  questionCount: number;
  audienceRuleCount: number;
  accessGrantCount: number;
  questions: SurveyQuestion[];
  audienceRules: AudienceRule[];
  accessGrants: AccessGrant[];
}

export interface SurveyResults {
  surveyId: number;
  surveyTitle: string;
  surveyType: SurveyType;
  status: SurveyStatus;
  targetCount: number;
  submittedCount: number;
  pendingCount: number;
  questionCount: number;
}

export interface SurveyForm {
  surveyId: number;
  title: string;
  description: string;
  type: SurveyType;
  questions: SurveyQuestion[];
  existingAnswers?: Array<{
    questionTitle: string;
    value: string;
  }>;
}

export interface SurveySubmissionPayload {
  submitterId?: number;
  submitterName: string;
  answers: Array<{
    questionTitle: string;
    questionType: QuestionType;
    value: string;
  }>;
}

export interface SurveySubmissionReceipt {
  submissionId: number;
  surveyId: number;
  surveyTitle: string;
  status: "submitted";
  submittedAt: string;
  answers: Array<{
    questionTitle: string;
    value: string;
  }>;
}

export interface MyTodoItem {
  surveyId: number;
  surveyTitle: string;
  surveyType: SurveyType;
  status: "pending";
}

export interface MySubmissionItem {
  surveyId: number;
  surveyTitle: string;
  surveyType: SurveyType;
  status: "pending" | "submitted" | "expired_unsubmitted";
}

export interface MyNotificationItem {
  id: number;
  surveyId: number;
  type: "new_survey";
  title: string;
  content: string;
  isRead: boolean;
}

export interface UpdateSurveyPayload {
  actorId: number;
  title: string;
  description: string;
  publishAt?: string;
  deadlineAt?: string;
  deadlineReminderAt?: string;
  audienceRules: AudienceRule[];
  accessGrants: AccessGrant[];
  questions?: SurveyQuestion[];
}

export interface CreateSurveyPayload {
  actorId: number;
  title: string;
  description: string;
  type: SurveyType;
  audienceRules: AudienceRule[];
  accessGrants: AccessGrant[];
  questions: SurveyQuestion[];
}

export interface MyTodoResponse {
  items: MyTodoItem[];
}

export interface MySubmissionResponse {
  items: MySubmissionItem[];
}

export interface MyNotificationResponse {
  items: MyNotificationItem[];
}

const API_BASE_URL = "http://localhost:8080";

export async function listSurveys(): Promise<SurveyListResponse> {
  const response = await fetch(`${API_BASE_URL}/api/v1/surveys`);
  if (!response.ok) {
    throw new Error("load surveys failed");
  }

  return response.json();
}

export async function createSurvey(payload: CreateSurveyPayload): Promise<SurveyListItem> {
  const response = await fetch(`${API_BASE_URL}/api/v1/surveys`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify(payload)
  });

  if (!response.ok) {
    throw new Error("create survey failed");
  }

  return response.json();
}

export async function publishSurvey(id: number, publishedAt: string): Promise<{ id: number; status: SurveyStatus }> {
  const response = await fetch(`${API_BASE_URL}/api/v1/surveys/${id}/publish`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify({ publishedAt })
  });

  if (!response.ok) {
    throw new Error("publish survey failed");
  }

  return response.json();
}

export async function copySurvey(id: number, actorId: number): Promise<SurveyListItem> {
  const response = await fetch(`${API_BASE_URL}/api/v1/surveys/${id}/copy`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify({ actorId })
  });

  if (!response.ok) {
    throw new Error("copy survey failed");
  }

  return response.json();
}

export async function closeSurvey(
  id: number,
  closedAt: string,
  reason: string
): Promise<{ id: number; status: SurveyStatus }> {
  const response = await fetch(`${API_BASE_URL}/api/v1/surveys/${id}/close`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify({ closedAt, reason })
  });

  if (!response.ok) {
    throw new Error("close survey failed");
  }

  return response.json();
}

export async function getSurveyDetail(id: number): Promise<SurveyDetail> {
  const response = await fetch(`${API_BASE_URL}/api/v1/surveys/${id}`);
  if (!response.ok) {
    throw new Error("load survey detail failed");
  }

  return response.json();
}

export async function getSurveyResults(id: number): Promise<SurveyResults> {
  const response = await fetch(`${API_BASE_URL}/api/v1/surveys/${id}/results`);
  if (!response.ok) {
    throw new Error("load survey results failed");
  }

  return response.json();
}

export async function getSurveyForm(id: number, userId?: number): Promise<SurveyForm> {
  const query = userId ? `?userId=${userId}` : "";
  const response = await fetch(`${API_BASE_URL}/api/v1/surveys/${id}/form${query}`);
  if (!response.ok) {
    throw new Error("load survey form failed");
  }

  return response.json();
}

export async function submitSurvey(id: number, payload: SurveySubmissionPayload): Promise<SurveySubmissionReceipt> {
  const response = await fetch(`${API_BASE_URL}/api/v1/surveys/${id}/submissions`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify(payload)
  });

  if (!response.ok) {
    throw new Error("submit survey failed");
  }

  return response.json();
}

export async function getMyTodos(userId: number): Promise<MyTodoResponse> {
  const response = await fetch(`${API_BASE_URL}/api/v1/me/todos?userId=${userId}`);
  if (!response.ok) {
    throw new Error("load my todos failed");
  }

  return response.json();
}

export async function getMySubmissions(userId: number): Promise<MySubmissionResponse> {
  const response = await fetch(`${API_BASE_URL}/api/v1/me/submissions?userId=${userId}`);
  if (!response.ok) {
    throw new Error("load my submissions failed");
  }

  return response.json();
}

export async function getMyNotifications(userId: number): Promise<MyNotificationResponse> {
  const response = await fetch(`${API_BASE_URL}/api/v1/me/notifications?userId=${userId}`);
  if (!response.ok) {
    throw new Error("load my notifications failed");
  }

  return response.json();
}

export async function markNotificationRead(
  userId: number,
  notificationId: number
): Promise<{ id: number; isRead: boolean }> {
  const response = await fetch(`${API_BASE_URL}/api/v1/me/notifications/${notificationId}/read?userId=${userId}`, {
    method: "POST"
  });
  if (!response.ok) {
    throw new Error("mark notification read failed");
  }

  return response.json();
}

export async function updateSurvey(
  id: number,
  payload: UpdateSurveyPayload
): Promise<{
  id: number;
  title: string;
  description: string;
  status: SurveyStatus;
  audienceRuleCount: number;
  accessGrantCount: number;
}> {
  const response = await fetch(`${API_BASE_URL}/api/v1/surveys/${id}`, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify(payload)
  });

  if (!response.ok) {
    throw new Error("update survey failed");
  }

  return response.json();
}
