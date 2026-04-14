# Questionnaire Phase 1 Domain Baseline

## Core entities

- `Survey`: questionnaire aggregate root, owning lifecycle, sharing, and submission rules.
- `SurveyQuestion`: ordered question node belonging to a survey.
- `SurveyOption`: selectable option belonging to a choice question.
- `SurveyAudienceRule`: named-survey audience targeting rule for all users, specific users, or orgs.
- `SurveyAccessGrant`: per-survey collaborator or viewer authorization.
- `SurveySubmission`: persisted final submission record.
- `SurveySubmissionAnswer`: normalized answer payload for one question in one submission.
- `SurveySubmissionDraft`: named-user server-side draft cache.
- `SurveySubmissionOrgSnapshot`: frozen org attribution captured at submit time.
- `SystemNotification`: internal notification and todo record.
- `AuditLog`: immutable operation log for lifecycle, permission, and export events.

## Core phase-1 rules

- Anonymous surveys create independent submission records for every submit action.
- Named surveys can either allow only one effective submission or overwrite the latest effective submission before the deadline.
- Named survey drafts are stored on the server; anonymous drafts remain browser-local.
- Named audience counts deduplicate the same person when matched by multiple targeting rules.
- Organization attribution is frozen at submission time and does not follow later org changes.

## Lifecycle baseline

- `draft`: editable, not yet scheduled or published.
- `scheduled`: publish time exists in the future and no todo is created yet.
- `published`: answerable state.
- `closed`: natural deadline or manual early close, no more answers accepted.
- `archived`: historical storage state after close.
- `deleted`: hard-deleted state kept only in audit context.
