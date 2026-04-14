package survey

import "time"

type Type string
type Status string
type SystemRole string
type AccessGrantType string
type AudienceType string
type QuestionType string
type SubmissionMode string
type DraftStorageMode string
type NotificationType string
type AuditAction string

const (
	TypeAnonymous Type = "anonymous"
	TypeNamed     Type = "named"
)

const (
	StatusDraft     Status = "draft"
	StatusScheduled Status = "scheduled"
	StatusPublished Status = "published"
	StatusClosed    Status = "closed"
	StatusArchived  Status = "archived"
	StatusDeleted   Status = "deleted"
)

const (
	RoleSuperAdmin       SystemRole = "super_admin"
	RoleSurveyAdmin      SystemRole = "survey_admin"
	RoleDepartmentLeader SystemRole = "department_leader"
	RoleMember           SystemRole = "member"
)

const (
	GrantCollaborator AccessGrantType = "collaborator"
	GrantViewer       AccessGrantType = "viewer"
)

const (
	AudienceAllNamedUsers AudienceType = "all_named_users"
	AudienceNamedUser     AudienceType = "named_user"
	AudienceNamedOrg      AudienceType = "named_org"
)

const (
	QuestionTypeSingle   QuestionType = "single"
	QuestionTypeMultiple QuestionType = "multiple"
	QuestionTypeBoolean  QuestionType = "boolean"
	QuestionTypeText     QuestionType = "text"
)

const (
	SubmissionModeCreateNew       SubmissionMode = "create_new"
	SubmissionModeOverwriteLatest SubmissionMode = "overwrite_latest"
	SubmissionModeSingleOnly      SubmissionMode = "single_only"
)

const (
	DraftStorageLocalOnly DraftStorageMode = "local_only"
	DraftStorageServer    DraftStorageMode = "server"
)

const (
	NotificationTypeNewSurvey NotificationType = "new_survey"
)

const (
	AuditActionPublish        AuditAction = "publish"
	AuditActionEdit           AuditAction = "edit"
	AuditActionAudienceChange AuditAction = "audience_change"
	AuditActionExport         AuditAction = "export"
	AuditActionClose          AuditAction = "close"
	AuditActionArchive        AuditAction = "archive"
	AuditActionDelete         AuditAction = "delete"
)

type Survey struct {
	ID                 int64
	Title              string
	Description        string
	Type               Type
	Status             Status
	PublishAt          *time.Time
	DeadlineAt         *time.Time
	ReminderAt         *time.Time
	ClosedAt           *time.Time
	ClosedReason       string
	ShareToken         string
	AllowNamedResubmit bool
	CreatedBy          int64
	Questions          []Question
	AudienceRules      []AudienceRule
	AccessGrants       []AccessGrant
	SubmissionCount    int
	Submissions        []Submission
}

type Actor struct {
	UserID int64
	Roles  []SystemRole
	OrgID  string
}

type SubmissionOrgSnapshot struct {
	OrgID   string
	OrgName string
}

type OrgNode struct {
	ID       string
	ParentID string
}

type AudienceRecipient struct {
	UserID   int64
	RuleType AudienceType
}

type Question struct {
	ID            int64
	Title         string
	Type          QuestionType
	IsRequired    bool
	TextInputMode string
	TextMinLength int
	TextMaxLength int
	Options       []Option
}

type Option struct {
	ID      int64
	Content string
}

type AudienceRule struct {
	Type         AudienceType
	TargetUserID int64
	TargetOrgID  string
}

type AccessGrant struct {
	UserID int64
	Type   AccessGrantType
}

type TimeConfig struct {
	PublishAt          *time.Time
	DeadlineAt         *time.Time
	DeadlineReminderAt *time.Time
}

type Submission struct {
	ID            int64
	SurveyID      int64
	SubmitterID   int64
	SubmitterName string
	SubmittedAt   time.Time
	Answers       []SubmissionAnswer
}

type SubmissionAnswer struct {
	QuestionTitle string
	QuestionType  QuestionType
	Value         string
}

type Notification struct {
	ID        int64
	UserID    int64
	SurveyID  int64
	Type      NotificationType
	Title     string
	Content   string
	IsRead    bool
	CreatedAt time.Time
}

type AuditLog struct {
	ID            int64
	SurveyID      int64
	ActorUserID   int64
	ActionType    AuditAction
	ActionSummary string
	CreatedAt     time.Time
}
