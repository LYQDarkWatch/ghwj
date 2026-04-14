# Questionnaire System Phase 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build phase-1 of a general questionnaire system that supports anonymous/public surveys and named/targeted surveys, internal notifications, role-based access, organization-based visibility, and Excel export.

**Architecture:** Use a modular B/S architecture that separates questionnaire definition, audience authorization, submission handling, result aggregation, organization visibility, and internal notifications. Anonymous and named surveys share the same survey structure but use different access validation and submission semantics.

**Tech Stack:** Assumed web frontend, REST API backend, relational database, object/image storage, and Excel export capability.

---

## Assumed Repository Structure

If the actual project structure differs, keep the responsibility split but map it to the real modules.

- `frontend/src/pages/surveys/`
  - Survey creation, detail, answering, and result views.
- `frontend/src/components/surveys/`
  - Reusable survey editor, audience selector, question editor, statistics widgets.
- `backend/src/modules/surveys/`
  - Survey domain, publishing, access control, lifecycle, copy, and audit hooks.
- `backend/src/modules/submissions/`
  - Submission save, overwrite rules, draft save, statistics, and exports.
- `backend/src/modules/notifications/`
  - Internal todo and notification creation.
- `backend/src/modules/orgs/`
  - Organization tree lookup, active-user filtering, and visibility resolution.
- `backend/src/modules/audit/`
  - Audit log persistence and query support.
- `backend/db/migrations/`
  - Database migrations for surveys, audience scopes, submissions, drafts, visibility snapshots, and audit logs.
- `tests/`
  - API, service, and key UI flow tests.

## Delivery Milestones

1. Finish domain model, state model, and permission model.
2. Complete survey creation, copy, publishing, fixed-link sharing, and post-publish edit rules.
3. Complete answering flow, drafts, and audience-change behavior.
4. Complete result viewing, organization visibility, masking, and Excel export.
5. Complete internal notifications, audit logs, and release hardening.

### Task 1: Define Core Domain Model

**Files:**
- Create: `docs/domain/questionnaire-phase1-domain.md`
- Create: `backend/db/migrations/001_questionnaire_phase1.sql`
- Create: `backend/src/modules/surveys/domain.ts`
- Test: `tests/backend/questionnaire-domain.spec.ts`

- [ ] **Step 1: Write the domain baseline document**

Document the core entities and relationships:

```md
- Survey
- SurveyQuestion
- SurveyOption
- SurveyAudienceRule
- SurveyAccessGrant
- SurveyNotificationRule
- Submission
- SubmissionAnswer
- SubmissionDraft
- SubmissionOrgSnapshot
- InternalNotification
- AuditLog
```

- [ ] **Step 2: Write the failing domain tests**

Create test cases that assert:

```ts
it("treats anonymous survey submissions as independent records", () => {})
it("allows named survey resubmission to overwrite the latest record", () => {})
it("freezes organization attribution at submission time", () => {})
it("does not duplicate a named recipient counted by both person and org rules", () => {})
it("stores named survey drafts on the server and keeps anonymous drafts local only", () => {})
```

- [ ] **Step 3: Add the initial database migration**

Create core tables for surveys, questions, audience rules, submissions, answers, submission drafts, submission org snapshots, collaborators, viewers, notifications, and audit logs.

```sql
create table surveys (
  id bigint primary key,
  title varchar(100) not null,
  description text null,
  survey_type varchar(20) not null,
  status varchar(20) not null,
  publish_at datetime null,
  deadline_at datetime null,
  deadline_reminder_at datetime null,
  closed_at datetime null,
  closed_reason varchar(30) null,
  share_token varchar(100) not null,
  allow_named_resubmit boolean not null default false,
  archived_at datetime null,
  named_retry_policy varchar(20) not null default 'single',
  created_by bigint not null
);
```

- [ ] **Step 4: Extend the migration with related tables**

Add focused tables for options and grants so the model boundaries stay clear.

```sql
create table survey_questions (
  id bigint primary key,
  survey_id bigint not null,
  sort_order int not null,
  question_type varchar(20) not null,
  title text not null,
  is_required boolean not null default false,
  text_input_mode varchar(20) null,
  text_min_length int null,
  text_max_length int null,
  question_image_id bigint null
);
```

```sql
create table survey_options (
  id bigint primary key,
  question_id bigint not null,
  sort_order int not null,
  content text not null,
  option_image_id bigint null
);
```

- [ ] **Step 5: Run migration and domain tests**

Run: `npm test -- tests/backend/questionnaire-domain.spec.ts`
Expected: FAIL first, then PASS after the migration and model layer are added.

- [ ] **Step 6: Commit**

```bash
git add docs/domain/questionnaire-phase1-domain.md backend/db/migrations/001_questionnaire_phase1.sql backend/src/modules/surveys/domain.ts tests/backend/questionnaire-domain.spec.ts
git commit -m "feat: define questionnaire phase1 domain model"
```

### Task 2: Implement Role and Visibility Rules

**Files:**
- Create: `docs/domain/questionnaire-permission-matrix.md`
- Create: `backend/src/modules/surveys/permissions.ts`
- Create: `backend/src/modules/orgs/visibility.ts`
- Test: `tests/backend/questionnaire-permissions.spec.ts`

- [ ] **Step 1: Write the failing permission tests**

Cover the confirmed rules:

```ts
it("allows survey admins to publish across departments", () => {})
it("allows department leaders to view descendant department submissions", () => {})
it("blocks department leaders from editing surveys they do not own", () => {})
it("allows survey viewers to export but not edit", () => {})
```

- [ ] **Step 2: Write the permission matrix**

Document system roles and survey-level roles:

```md
| Action | Super Admin | Survey Admin | Collaborator | Viewer | Dept Leader | Member |
| --- | --- | --- | --- | --- | --- | --- |
| Create survey | Y | Y | N | N | N | N |
| Edit survey | Y | Y | Y | N | N | N |
| Publish survey | Y | Y | Y | N | N | N |
| Close survey early | Y | Y | Y | N | N | N |
| Archive survey | Y | Y | Y | N | N | N |
| Delete survey | Y | Y | N | N | N | N |
| View named results | Y | Y | Y | Y | Scoped | Self |
| Export results | Y | Y | Y | Y | Scoped | N |
```

- [ ] **Step 3: Implement permission evaluation**

Add central permission checks:

```ts
export function canEditSurvey(actor, survey) {}
export function canPublishSurvey(actor, survey) {}
export function canCloseSurvey(actor, survey) {}
export function canArchiveSurvey(actor, survey) {}
export function canDeleteSurvey(actor, survey) {}
export function canViewSurveyResults(actor, survey, scope) {}
export function canExportSurveyResults(actor, survey, scope) {}
```

- [ ] **Step 4: Implement organization visibility resolution**

Resolve descendant visibility and submission-time org snapshots:

```ts
export function resolveLeaderVisibleOrgIds(orgId: string, tree: OrgNode[]): string[] {}
export function isSubmissionVisibleToLeader(submission, visibleOrgIds: string[]): boolean {}
export function filterActiveAudienceMembers(users): AudienceUser[] {}
```

- [ ] **Step 5: Run tests and commit**

Run: `npm test -- tests/backend/questionnaire-permissions.spec.ts`
Expected: PASS

```bash
git add docs/domain/questionnaire-permission-matrix.md backend/src/modules/surveys/permissions.ts backend/src/modules/orgs/visibility.ts tests/backend/questionnaire-permissions.spec.ts
git commit -m "feat: add questionnaire permission and org visibility rules"
```

### Task 3: Implement Survey Authoring and Publishing

**Files:**
- Create: `frontend/src/pages/surveys/CreateSurveyPage.tsx`
- Create: `frontend/src/components/surveys/SurveyEditor.tsx`
- Create: `frontend/src/components/surveys/AudienceSelector.tsx`
- Create: `backend/src/modules/surveys/service.ts`
- Test: `tests/frontend/create-survey-page.spec.tsx`
- Test: `tests/backend/survey-publish.spec.ts`

- [ ] **Step 1: Write the failing authoring tests**

Cover these flows:

```ts
it("creates an anonymous survey with a public link", () => {})
it("creates a named survey with person-based audience rules", () => {})
it("creates a named survey with org-based audience rules", () => {})
it("assigns collaborators and viewers by person", () => {})
it("copies a survey into a new draft without copying submissions", () => {})
it("blocks structural edits after publish while allowing metadata edits", () => {})
it("blocks all time-configuration edits after publish", () => {})
it("keeps the same share link and qr payload after non-structural updates", () => {})
```

- [ ] **Step 2: Build the survey editor**

Fields to implement:

```ts
title
description
surveyType
publishAt
deadlineAt
namedRetryPolicy
deadlineReminderConfig
audienceMode
selectedUsers
selectedOrgs
collaborators
viewers
questions
```

- [ ] **Step 3: Implement backend save and publish APIs**

Support draft save, copy survey, publish now, scheduled publish, metadata-only post-publish edits, and audience persistence.

```ts
POST /api/surveys
PUT /api/surveys/:id
POST /api/surveys/:id/copy
POST /api/surveys/:id/publish
POST /api/surveys/:id/close
POST /api/surveys/:id/archive
DELETE /api/surveys/:id
GET /api/surveys/:id/share
```

- [ ] **Step 4: Add link and QR share payload**

Return a stable share URL and QR metadata for published surveys.

```ts
{
  "surveyId": 1001,
  "shareUrl": "https://example.com/surveys/1001/answer",
  "qrCodeUrl": "https://example.com/assets/qrcodes/1001.png"
}
```

Enforce:

```ts
// once published, publishAt/deadlineAt/deadlineReminderConfig cannot be edited
// shareUrl and qrCodeUrl remain stable for the life of the survey
```

- [ ] **Step 5: Run tests and commit**

Run: `npm test -- tests/frontend/create-survey-page.spec.tsx tests/backend/survey-publish.spec.ts`
Expected: PASS

```bash
git add frontend/src/pages/surveys/CreateSurveyPage.tsx frontend/src/components/surveys/SurveyEditor.tsx frontend/src/components/surveys/AudienceSelector.tsx backend/src/modules/surveys/service.ts tests/frontend/create-survey-page.spec.tsx tests/backend/survey-publish.spec.ts
git commit -m "feat: add survey authoring and publishing flow"
```

### Task 4: Implement Question Editing and Validation

**Files:**
- Create: `frontend/src/components/surveys/QuestionListEditor.tsx`
- Create: `frontend/src/components/surveys/QuestionItemEditor.tsx`
- Create: `backend/src/modules/surveys/question-validator.ts`
- Test: `tests/frontend/question-editor.spec.tsx`
- Test: `tests/backend/question-validator.spec.ts`

- [ ] **Step 1: Write the failing question tests**

```ts
it("supports single choice, multiple choice, true false, and text questions", () => {})
it("blocks submit when a required field is missing in the editor", () => {})
it("supports image attachment metadata on question and option nodes", () => {})
```

- [ ] **Step 2: Implement the question editor UI**

Support:

```ts
type QuestionType = "single" | "multiple" | "boolean" | "text"
```

Include title, required toggle, options, and image upload slots.
Include text-question config for single-line vs multi-line input and min/max length.

- [ ] **Step 3: Implement backend validation**

Validate shape and reject score-related fields in phase 1.

```ts
export function validateQuestionPhase1(input) {
  // reject score, correctAnswer, reviewConfig
  // enforce one image per question, one image per option, 5MB max
  // enforce text minLength/maxLength and inputMode
}
```

- [ ] **Step 4: Run tests and commit**

Run: `npm test -- tests/frontend/question-editor.spec.tsx tests/backend/question-validator.spec.ts`
Expected: PASS

```bash
git add frontend/src/components/surveys/QuestionListEditor.tsx frontend/src/components/surveys/QuestionItemEditor.tsx backend/src/modules/surveys/question-validator.ts tests/frontend/question-editor.spec.tsx tests/backend/question-validator.spec.ts
git commit -m "feat: add phase1 question editing and validation"
```

### Task 5: Implement Anonymous and Named Submission Flows

**Files:**
- Create: `frontend/src/pages/surveys/AnswerSurveyPage.tsx`
- Create: `frontend/src/pages/surveys/MySubmissionsPage.tsx`
- Create: `backend/src/modules/submissions/service.ts`
- Create: `backend/src/modules/submissions/drafts.ts`
- Create: `backend/src/modules/submissions/access.ts`
- Test: `tests/backend/submission-access.spec.ts`
- Test: `tests/backend/submission-service.spec.ts`

- [ ] **Step 1: Write the failing submission tests**

```ts
it("allows public submission for anonymous surveys", () => {})
it("requires login for named surveys", () => {})
it("allows named resubmission to overwrite before deadline", () => {})
it("counts anonymous repeated submissions as separate records", () => {})
it("restores named survey drafts across sessions", () => {})
it("blocks resubmission after a member is removed from the named audience", () => {})
it("removes inactive unsubmitted users from pending audience counts", () => {})
it("adds todos and a publish notification for users newly added after publish", () => {})
it("does not create todos before a scheduled survey reaches the published state", () => {})
it("removes responder todos immediately when a survey is closed", () => {})
```

- [ ] **Step 2: Implement access control**

Add anonymous and named entry checks:

```ts
export function canEnterSurvey(actor, survey) {}
export function canSubmitSurvey(actor, survey) {}
export function canResumeNamedDraft(actor, survey) {}
```

- [ ] **Step 3: Implement submission save logic**

Rules:

```ts
// anonymous => always create a new submission
// anonymous draft => local browser storage only
// named + overwrite enabled => replace actor's latest effective submission
// named + single only => reject second submission
// named draft => persist server-side until final submit
// removed from named audience => cannot enter or resubmit
```

- [ ] **Step 4: Persist org snapshot at submit time**

Save the matched org id used for future statistics.

```ts
submission.orgSnapshotId = matchedAudienceOrgId
submission.orgSnapshotName = matchedAudienceOrgName
```

- [ ] **Step 5: Add respondent-side submission list**

Provide `todo`, `unsubmitted`, and `submitted` views for named users and allow reopening the latest submitted response when overwrite is still allowed.

- [ ] **Step 6: Add audience-change side effects**

Implement:

```ts
// add new named recipients => create todos + one publish-style notification
// remove recipients => remove pending todos and block future access
// existing submissions remain in results and exports
// scheduled surveys => no todos until status becomes published
// closed surveys => responder todos removed immediately
```

- [ ] **Step 7: Run tests and commit**

Run: `npm test -- tests/backend/submission-access.spec.ts tests/backend/submission-service.spec.ts`
Expected: PASS

```bash
git add frontend/src/pages/surveys/AnswerSurveyPage.tsx frontend/src/pages/surveys/MySubmissionsPage.tsx backend/src/modules/submissions/service.ts backend/src/modules/submissions/drafts.ts backend/src/modules/submissions/access.ts tests/backend/submission-access.spec.ts tests/backend/submission-service.spec.ts
git commit -m "feat: add anonymous and named survey submission flows"
```

### Task 6: Implement Internal Notifications and Todo List

**Files:**
- Create: `frontend/src/pages/surveys/MyTodosPage.tsx`
- Create: `backend/src/modules/notifications/service.ts`
- Test: `tests/backend/questionnaire-notifications.spec.ts`

- [ ] **Step 1: Write the failing notification tests**

```ts
it("creates a todo when a named survey is published", () => {})
it("creates exactly one configured deadline reminder before survey close", () => {})
it("creates a creator-side progress reminder record", () => {})
it("does not send repeated deadline reminders", () => {})
it("creates a creator notification when a survey moves into closed state", () => {})
it("keeps archived survey notifications as history but not as active todos", () => {})
```

- [ ] **Step 2: Implement internal notification generation**

Add events for publish and configurable one-time deadline reminder.

```ts
export function createPublishNotifications(survey) {}
export function createDeadlineReminderNotifications(survey) {}
export function createSurveyClosedNotification(survey) {}
```

- [ ] **Step 3: Implement the user todo page**

Display pending and completed items linked to survey detail or answer pages.

- [ ] **Step 4: Run tests and commit**

Run: `npm test -- tests/backend/questionnaire-notifications.spec.ts`
Expected: PASS

```bash
git add frontend/src/pages/surveys/MyTodosPage.tsx backend/src/modules/notifications/service.ts tests/backend/questionnaire-notifications.spec.ts
git commit -m "feat: add questionnaire internal notifications"
```

### Task 7: Implement Results, Statistics, and Excel Export

**Files:**
- Create: `frontend/src/pages/surveys/SurveyResultsPage.tsx`
- Create: `frontend/src/components/surveys/SurveyStatsPanel.tsx`
- Create: `frontend/src/pages/surveys/SurveyListPage.tsx`
- Create: `backend/src/modules/submissions/stats.ts`
- Create: `backend/src/modules/submissions/export.ts`
- Test: `tests/backend/questionnaire-stats.spec.ts`
- Test: `tests/backend/questionnaire-export.spec.ts`

- [ ] **Step 1: Write the failing result tests**

```ts
it("returns per-question summary statistics", () => {})
it("returns participant and submission detail for named surveys", () => {})
it("filters results by leader visible org scope", () => {})
it("exports detail and summary sheets to excel", () => {})
it("uses only the latest effective named submission in stats and export", () => {})
it("masks phone, employee id, and email in named export while keeping names visible", () => {})
it("returns deduplicated named audience counts for target, submitted, and unsubmitted users", () => {})
it("includes survey metadata columns in detail export", () => {})
it("moves text-question raw answers into a dedicated worksheet instead of the main summary sheet", () => {})
it("returns full results for viewers but read-only capabilities only", () => {})
it("scopes leader result pages to visible departments only, even for all-user named surveys", () => {})
it("blocks leader access to anonymous survey results", () => {})
```

- [ ] **Step 2: Implement statistics service**

Support:

```ts
getSurveySummaryStats(surveyId)
getSurveySubmissionList(surveyId, viewerScope)
getSurveySubmissionDetail(surveyId, submissionId, viewerScope)
getSurveyAudienceProgress(surveyId, viewerScope)
```

- [ ] **Step 3: Implement Excel export**

Generate:

```ts
Sheet1: submission_detail
Sheet2: question_summary
Sheet3: text_answer_detail
```

Apply export masking rules:

```ts
name => original value
phone => masked
employeeId => masked
email => masked
```

Include detail export columns:

```ts
surveyTitle
surveyStatus
surveyType
creatorName
publishAt
deadlineAt
submitterName
submitterOrgName
submittedAt
isFinalEffectiveSubmission
answers[]
```

- [ ] **Step 4: Implement result UI**

Provide summary cards, question charts/tables, submission list, detail drawer/page, and named-audience progress lists.
Apply role behavior:

```ts
creator/collaborator/viewer => full result page
viewer => no edit actions
leader => scoped result page only
anonymous survey => no leader access by org scope
```

- [ ] **Step 5: Implement survey list filtering**

Provide list filters for status, title keyword, creator, and created-at range.
Default to `updatedAt desc`.
Add pagination with page size options `20 / 50 / 100`.
Do not implement batch actions in phase 1.
Add tab views for `all / draft / scheduled / active / closed / archived`.
Let collaborator/viewer surveys appear in the same management list with role badges.
Keep leader-visible surveys out of the management list and only in result-query entry points.

- [ ] **Step 6: Run tests and commit**

Run: `npm test -- tests/backend/questionnaire-stats.spec.ts tests/backend/questionnaire-export.spec.ts`
Expected: PASS

```bash
git add frontend/src/pages/surveys/SurveyResultsPage.tsx frontend/src/components/surveys/SurveyStatsPanel.tsx frontend/src/pages/surveys/SurveyListPage.tsx backend/src/modules/submissions/stats.ts backend/src/modules/submissions/export.ts tests/backend/questionnaire-stats.spec.ts tests/backend/questionnaire-export.spec.ts
git commit -m "feat: add questionnaire results stats and excel export"
```

### Task 8: Implement Audit Logs, Error States, and Destructive Lifecycle Controls

**Files:**
- Create: `backend/src/modules/audit/service.ts`
- Create: `backend/src/modules/surveys/lifecycle.ts`
- Create: `frontend/src/components/surveys/ErrorState.tsx`
- Test: `tests/backend/questionnaire-audit.spec.ts`
- Test: `tests/backend/questionnaire-lifecycle.spec.ts`

- [ ] **Step 1: Write the failing audit and lifecycle tests**

```ts
it("records audit logs for publish, edit, audience change, export, close, archive, and delete", () => {})
it("requires confirmation before hard delete", () => {})
it("allows archive only after the survey is closed", () => {})
it("treats early close as the same closed state used by natural deadline completion", () => {})
it("limits audit-log viewing to super admins, creators, and collaborators", () => {})
it("returns explicit error codes for unpublished, closed, archived, deleted, unauthorized, and removed-from-audience states", () => {})
```

- [ ] **Step 2: Implement audit logging service**

Add a central write API:

```ts
export function writeAuditLog(event) {}
```

Expose audit-log read checks:

```ts
export function canViewAuditLog(actor, survey) {}
```

- [ ] **Step 3: Implement lifecycle transitions**

Support:

```ts
closeSurvey(id, actor)
archiveSurvey(id, actor)
hardDeleteSurvey(id, actor, confirmed)
```

- [ ] **Step 4: Add front-end friendly error-state mapping**

Implement consistent codes/messages for:

```ts
NOT_PUBLISHED
SURVEY_CLOSED
SURVEY_ARCHIVED
SURVEY_DELETED
LOGIN_REQUIRED
NO_ACCESS
REMOVED_FROM_AUDIENCE
SUBMIT_FAILED
EXPORT_FAILED
```

- [ ] **Step 5: Run tests and commit**

Run: `npm test -- tests/backend/questionnaire-audit.spec.ts tests/backend/questionnaire-lifecycle.spec.ts`
Expected: PASS

```bash
git add backend/src/modules/audit/service.ts backend/src/modules/surveys/lifecycle.ts frontend/src/components/surveys/ErrorState.tsx tests/backend/questionnaire-audit.spec.ts tests/backend/questionnaire-lifecycle.spec.ts
git commit -m "feat: add questionnaire audit logs lifecycle and error states"
```

### Task 9: Hardening and Release Readiness

**Files:**
- Create: `docs/release/questionnaire-phase1-uat.md`
- Create: `tests/e2e/questionnaire-phase1.e2e.ts`
- Modify: `docs/superpowers/specs/2026-04-13-questionnaire-phase1-design.md`

- [ ] **Step 1: Write end-to-end regression scenarios**

Cover:

```ts
anonymous survey publish -> submit twice -> count 2
named survey publish -> submit -> reopen -> overwrite
named org survey -> leader views descendant results
viewer export -> allowed
member export -> blocked
named draft restore across devices
published survey metadata edit allowed while structural edit blocked
published survey close early -> closed
closed survey -> archive
removed user notification click -> no access
scheduled survey -> no todo until publish time
closed survey -> responder todo removed
creator receives survey-closed notification
leader sees scoped results only
```

- [ ] **Step 2: Create UAT checklist**

Include:

```md
- anonymous survey access
- named survey access control
- named draft restore
- org audience selection
- published metadata edit only
- stable share link and qr
- collaborator/viewer assignment
- collaborator/viewer role badges in list
- deadline handling
- lifecycle transitions
- stats consistency
- export correctness
- audit log correctness
- explicit error-state coverage
- scheduled todo generation timing
- closed-state todo cleanup
- result-page scope by role
```

- [ ] **Step 3: Run the full verification set**

Run: `npm test`
Run: `npm run test:e2e -- questionnaire-phase1.e2e.ts`
Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add docs/release/questionnaire-phase1-uat.md tests/e2e/questionnaire-phase1.e2e.ts docs/superpowers/specs/2026-04-13-questionnaire-phase1-design.md
git commit -m "test: add questionnaire phase1 release verification"
```

## Spec Coverage Check

- Anonymous/public survey: covered in Task 3, Task 5, Task 7, Task 9.
- Named survey with all-users/person/org audiences: covered in Task 2, Task 3, Task 5.
- Cross-department survey admin: covered in Task 2 and Task 3.
- Collaborator and viewer roles: covered in Task 2 and Task 3.
- Department leader visibility, descendant org scope, and export rights: covered in Task 2 and Task 7.
- Named draft restore and anonymous local draft behavior: covered in Task 1 and Task 5.
- Published metadata-only edits, survey copy, and list filtering: covered in Task 3 and Task 7.
- Submission overwrite, audience removal effects, active-user audience filtering, and added-recipient notifications: covered in Task 5 and Task 7.
- Internal notifications, one-time configurable deadline reminder, and closed-state notifications: covered in Task 6.
- Stable share links, detail view, scoped result pages, masked export, and named audience progress counts: covered in Task 3 and Task 7.
- Audit logs, lifecycle controls, and explicit error states: covered in Task 8.
- Release verification: covered in Task 9.

## Notes

- This plan intentionally excludes scoring, correct answers, review workflows, and exam-specific timing features.
- If the implementation stack is already fixed, map the planned files to the actual modules before execution begins, but keep the same responsibility split.
