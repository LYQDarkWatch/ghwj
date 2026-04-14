package survey

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

var (
	ErrSurveyNotFound              = errors.New("survey not found")
	ErrStructuralEditAfterPublish  = errors.New("structural edits are blocked after publish")
	ErrTimeConfigEditAfterPublish  = errors.New("time configuration edits are blocked after publish")
	ErrSurveyNotPublished          = errors.New("survey is not available for submission")
	ErrSurveyClosed                = errors.New("survey is closed")
	ErrSurveyArchived              = errors.New("survey is archived")
	ErrSurveyDeleted               = errors.New("survey is deleted")
	ErrLoginRequired               = errors.New("login required")
	ErrRemovedFromAudience         = errors.New("removed from audience")
	ErrUnauthorized                = errors.New("unauthorized")
	ErrArchiveRequiresClosedSurvey = errors.New("survey must be closed before archive")
	ErrDeleteConfirmationRequired  = errors.New("delete confirmation is required")
)

type Service struct {
	repository         Repository
	audienceDirectory  AudienceDirectory
	orgTree            []OrgNode
	notifications      []Notification
	auditLogs          []AuditLog
	nextNotificationID int64
	nextAuditLogID     int64
}

type CreateSurveyInput struct {
	ActorID            int64
	Title              string
	Description        string
	Type               Type
	PublishAt          *time.Time
	DeadlineAt         *time.Time
	DeadlineReminderAt *time.Time
	Questions          []Question
	AudienceRules      []AudienceRule
	AccessGrants       []AccessGrant
}

type UpdateMetadataInput struct {
	SurveyID      int64
	ActorID       int64
	Title         string
	Description   string
	AccessGrants  []AccessGrant
	AudienceRules []AudienceRule
}

type Results struct {
	SurveyID       int64
	SurveyTitle    string
	SurveyType     Type
	Status         Status
	TargetCount    int
	SubmittedCount int
	PendingCount   int
	QuestionCount  int
}

type ResultSubmission struct {
	SubmissionID  int64
	SurveyID      int64
	SubmitterID   int64
	SubmitterName string
	SubmittedAt   time.Time
	Answers       []SubmissionAnswer
}

type QuestionOptionCount struct {
	Option string
	Count  int
}

type QuestionSummary struct {
	QuestionTitle string
	QuestionType  QuestionType
	ResponseCount int
	OptionCounts  []QuestionOptionCount
	SampleAnswers []string
}

type AudienceProgressItem struct {
	UserID      int64
	OrgID       string
	Submitted   bool
	SubmittedAt *time.Time
}

type Form struct {
	SurveyID        int64
	Title           string
	Description     string
	SurveyType      Type
	Questions       []Question
	ExistingAnswers []SubmissionAnswer
}

type SubmitInput struct {
	SurveyID      int64
	SubmitterID   int64
	SubmitterName string
	Answers       []SubmissionAnswer
}

type Receipt struct {
	SubmissionID int64
	SurveyID     int64
	SurveyTitle  string
	Status       string
	SubmittedAt  time.Time
	Answers      []SubmissionAnswer
}

type TodoItem struct {
	SurveyID    int64
	SurveyTitle string
	SurveyType  Type
	Status      string
}

type MySubmissionItem struct {
	SurveyID    int64
	SurveyTitle string
	SurveyType  Type
	Status      string
}

func NewService() *Service {
	return NewServiceWithDependencies(NewInMemoryRepository(), newDefaultAudienceDirectory())
}

func NewServiceWithRepository(repository Repository) *Service {
	return NewServiceWithDependencies(repository, newDefaultAudienceDirectory())
}

func NewServiceWithDependencies(repository Repository, audienceDirectory AudienceDirectory) *Service {
	if audienceDirectory == nil {
		audienceDirectory = newDefaultAudienceDirectory()
	}

	return &Service{
		repository:         repository,
		audienceDirectory:  audienceDirectory,
		orgTree:            defaultOrgTree(),
		nextNotificationID: 1,
		nextAuditLogID:     1,
	}
}

func (service *Service) Create(input CreateSurveyInput) (Survey, error) {
	survey := Survey{
		Title:         input.Title,
		Description:   input.Description,
		Type:          input.Type,
		Status:        StatusDraft,
		PublishAt:     input.PublishAt,
		DeadlineAt:    input.DeadlineAt,
		ReminderAt:    input.DeadlineReminderAt,
		ShareToken:    randomToken(),
		CreatedBy:     input.ActorID,
		Questions:     cloneQuestions(input.Questions),
		AudienceRules: cloneAudienceRules(input.AudienceRules),
		AccessGrants:  cloneAccessGrants(input.AccessGrants),
	}

	return service.repository.Create(survey)
}

func (service *Service) List() []Survey {
	items, err := service.repository.List()
	if err != nil {
		return []Survey{}
	}
	return items
}

func (service *Service) Get(id int64) (Survey, error) {
	return service.repository.GetByID(id)
}

func (service *Service) Publish(id int64, now time.Time) (Survey, error) {
	survey, err := service.repository.GetByID(id)
	if err != nil {
		return Survey{}, err
	}

	survey.Status = StatusPublished
	survey.PublishAt = &now
	if err := service.repository.Update(survey); err != nil {
		return Survey{}, err
	}

	service.createPublishNotifications(survey, now)
	service.writeAuditLog(survey.ID, survey.CreatedBy, AuditActionPublish, "publish survey", now)

	return survey, nil
}

func (service *Service) GetResults(id int64) (Results, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return Results{}, err
	}

	return service.buildResults(item, nil), nil
}

func (service *Service) ListResultSubmissions(id int64) ([]ResultSubmission, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return nil, err
	}

	return service.buildResultSubmissions(item.Submissions), nil
}

func (service *Service) GetResultsForActor(id int64, actor Actor) (Results, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return Results{}, err
	}

	visibleOrgIDs, err := service.authorizeResultAccess(item, actor)
	if err != nil {
		return Results{}, err
	}

	return service.buildResults(item, visibleOrgIDs), nil
}

func (service *Service) ListResultSubmissionsForActor(id int64, actor Actor) ([]ResultSubmission, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return nil, err
	}

	visibleOrgIDs, err := service.authorizeResultAccess(item, actor)
	if err != nil {
		return nil, err
	}

	return service.buildResultSubmissions(filterSubmissionsByVisibleOrg(service.audienceDirectory, item.Submissions, visibleOrgIDs)), nil
}

func (service *Service) buildResultSubmissions(submissions []Submission) []ResultSubmission {
	resultItems := make([]ResultSubmission, 0, len(submissions))
	for _, submission := range submissions {
		resultItems = append(resultItems, ResultSubmission{
			SubmissionID:  submission.ID,
			SurveyID:      submission.SurveyID,
			SubmitterID:   submission.SubmitterID,
			SubmitterName: submission.SubmitterName,
			SubmittedAt:   submission.SubmittedAt,
			Answers:       cloneSubmissionAnswers(submission.Answers),
		})
	}

	return resultItems
}

func (service *Service) buildResults(item Survey, visibleOrgIDs []string) Results {
	targetCount := 0
	submittedCount := len(filterSubmissionsByVisibleOrg(service.audienceDirectory, item.Submissions, visibleOrgIDs))
	if item.Type == TypeNamed {
		targetCount = len(filterUserIDsByVisibleOrg(service.audienceDirectory, resolveRecipients(service.audienceDirectory, item.AudienceRules), visibleOrgIDs))
	}

	return Results{
		SurveyID:       item.ID,
		SurveyTitle:    item.Title,
		SurveyType:     item.Type,
		Status:         item.Status,
		TargetCount:    targetCount,
		SubmittedCount: submittedCount,
		PendingCount:   maxInt(targetCount-submittedCount, 0),
		QuestionCount:  len(item.Questions),
	}
}

func (service *Service) authorizeResultAccess(item Survey, actor Actor) ([]string, error) {
	visibleOrgIDs := service.visibleOrgIDs(actor)
	if !CanExportSurveyResults(actor, item, accessGrantForUser(item, actor.UserID), visibleOrgIDs) {
		return nil, ErrUnauthorized
	}

	return visibleOrgIDs, nil
}

func (service *Service) visibleOrgIDs(actor Actor) []string {
	if !hasRole(actor, RoleDepartmentLeader) || actor.OrgID == "" {
		return nil
	}

	return ResolveLeaderVisibleOrgIDs(actor.OrgID, service.orgTree)
}

func defaultOrgTree() []OrgNode {
	return []OrgNode{
		{ID: "org-east"},
		{ID: "org-east-sh", ParentID: "org-east"},
		{ID: "org-south"},
	}
}

func filterUserIDsByVisibleOrg(directory AudienceDirectory, userIDs []int64, visibleOrgIDs []string) []int64 {
	if len(visibleOrgIDs) == 0 {
		return append([]int64(nil), userIDs...)
	}

	filtered := make([]int64, 0, len(userIDs))
	for _, userID := range userIDs {
		if containsString(visibleOrgIDs, directory.OrgIDForUser(userID)) {
			filtered = append(filtered, userID)
		}
	}

	return filtered
}

func filterSubmissionsByVisibleOrg(directory AudienceDirectory, submissions []Submission, visibleOrgIDs []string) []Submission {
	if len(visibleOrgIDs) == 0 {
		return append([]Submission(nil), submissions...)
	}

	filtered := make([]Submission, 0, len(submissions))
	for _, submission := range submissions {
		if containsString(visibleOrgIDs, directory.OrgIDForUser(submission.SubmitterID)) {
			filtered = append(filtered, submission)
		}
	}

	return filtered
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}

	return false
}

func (service *Service) ListQuestionSummaries(id int64) ([]QuestionSummary, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return nil, err
	}

	return service.buildQuestionSummaries(item.Questions, item.Submissions), nil
}

func (service *Service) ListQuestionSummariesForActor(id int64, actor Actor) ([]QuestionSummary, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return nil, err
	}

	visibleOrgIDs, err := service.authorizeResultAccess(item, actor)
	if err != nil {
		return nil, err
	}

	return service.buildQuestionSummaries(item.Questions, filterSubmissionsByVisibleOrg(service.audienceDirectory, item.Submissions, visibleOrgIDs)), nil
}

func (service *Service) buildQuestionSummaries(questions []Question, submissions []Submission) []QuestionSummary {
	summaries := make([]QuestionSummary, 0, len(questions))
	for _, question := range questions {
		summary := QuestionSummary{
			QuestionTitle: question.Title,
			QuestionType:  question.Type,
		}

		optionCounts := make(map[string]int, len(question.Options))
		for _, option := range question.Options {
			optionCounts[option.Content] = 0
		}
		if question.Type == QuestionTypeBoolean {
			optionCounts["是"] = 0
			optionCounts["否"] = 0
		}

		for _, submission := range submissions {
			for _, answer := range submission.Answers {
				if answer.QuestionTitle != question.Title || strings.TrimSpace(answer.Value) == "" {
					continue
				}

				summary.ResponseCount++
				switch question.Type {
				case QuestionTypeMultiple:
					for _, value := range splitAnswerValues(answer.Value) {
						optionCounts[value]++
					}
				case QuestionTypeSingle, QuestionTypeBoolean:
					optionCounts[strings.TrimSpace(answer.Value)]++
				case QuestionTypeText:
					summary.SampleAnswers = append(summary.SampleAnswers, answer.Value)
				}
			}
		}

		if question.Type != QuestionTypeText {
			summary.OptionCounts = make([]QuestionOptionCount, 0, len(optionCounts))
			if question.Type == QuestionTypeBoolean {
				summary.OptionCounts = append(summary.OptionCounts,
					QuestionOptionCount{Option: "是", Count: optionCounts["是"]},
					QuestionOptionCount{Option: "否", Count: optionCounts["否"]},
				)
			} else {
				for _, option := range question.Options {
					summary.OptionCounts = append(summary.OptionCounts, QuestionOptionCount{
						Option: option.Content,
						Count:  optionCounts[option.Content],
					})
				}
			}
		}

		summaries = append(summaries, summary)
	}

	return summaries, nil
}

func (service *Service) ListAudienceProgress(id int64) ([]AudienceProgressItem, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return nil, err
	}

	if item.Type != TypeNamed {
		return []AudienceProgressItem{}, nil
	}

	recipients := resolveRecipients(service.audienceDirectory, item.AudienceRules)
	progress := make([]AudienceProgressItem, 0, len(recipients))
	for _, userID := range recipients {
		progressItem := AudienceProgressItem{
			UserID: userID,
			OrgID:  service.audienceDirectory.OrgIDForUser(userID),
		}

		for _, submission := range item.Submissions {
			if submission.SubmitterID == userID {
				submittedAt := submission.SubmittedAt
				progressItem.Submitted = true
				progressItem.SubmittedAt = &submittedAt
				break
			}
		}

		progress = append(progress, progressItem)
	}

	return progress, nil
}

func (service *Service) ListAudienceProgressForActor(id int64, actor Actor) ([]AudienceProgressItem, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return nil, err
	}

	visibleOrgIDs, err := service.authorizeResultAccess(item, actor)
	if err != nil {
		return nil, err
	}

	if item.Type != TypeNamed {
		return []AudienceProgressItem{}, nil
	}

	recipients := filterUserIDsByVisibleOrg(service.audienceDirectory, resolveRecipients(service.audienceDirectory, item.AudienceRules), visibleOrgIDs)
	progress := make([]AudienceProgressItem, 0, len(recipients))
	for _, userID := range recipients {
		progressItem := AudienceProgressItem{
			UserID: userID,
			OrgID:  service.audienceDirectory.OrgIDForUser(userID),
		}

		for _, submission := range filterSubmissionsByVisibleOrg(service.audienceDirectory, item.Submissions, visibleOrgIDs) {
			if submission.SubmitterID == userID {
				submittedAt := submission.SubmittedAt
				progressItem.Submitted = true
				progressItem.SubmittedAt = &submittedAt
				break
			}
		}

		progress = append(progress, progressItem)
	}

	return progress, nil
}

func (service *Service) GetForm(id int64) (Form, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return Form{}, err
	}

	if err := validateSurveyAvailability(item); err != nil {
		return Form{}, err
	}

	if item.Type == TypeNamed {
		return Form{}, ErrLoginRequired
	}

	return Form{
		SurveyID:    item.ID,
		Title:       item.Title,
		Description: item.Description,
		SurveyType:  item.Type,
		Questions:   cloneQuestions(item.Questions),
	}, nil
}

func (service *Service) GetFormForUser(id int64, userID int64) (Form, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return Form{}, err
	}

	if err := validateSurveyAvailability(item); err != nil {
		return Form{}, err
	}

	if item.Type == TypeNamed && !surveyVisibleToUser(item, userID, service.audienceDirectory.OrgIDForUser(userID)) {
		return Form{}, ErrRemovedFromAudience
	}

	form := Form{
		SurveyID:    item.ID,
		Title:       item.Title,
		Description: item.Description,
		SurveyType:  item.Type,
		Questions:   cloneQuestions(item.Questions),
	}

	for _, submission := range item.Submissions {
		if submission.SubmitterID == userID {
			form.ExistingAnswers = cloneSubmissionAnswers(submission.Answers)
			break
		}
	}

	return form, nil
}

func (service *Service) Submit(input SubmitInput) (Receipt, error) {
	item, err := service.repository.GetByID(input.SurveyID)
	if err != nil {
		return Receipt{}, err
	}

	if err := validateSurveyAvailability(item); err != nil {
		return Receipt{}, err
	}

	if item.Type == TypeNamed && input.SubmitterID <= 0 {
		return Receipt{}, ErrLoginRequired
	}

	if item.Type == TypeNamed && !surveyVisibleToUser(item, input.SubmitterID, service.audienceDirectory.OrgIDForUser(input.SubmitterID)) {
		return Receipt{}, ErrRemovedFromAudience
	}

	submissionID := int64(len(item.Submissions) + 1)
	submittedAt := time.Now()
	submission := Submission{
		ID:            submissionID,
		SurveyID:      item.ID,
		SubmitterID:   input.SubmitterID,
		SubmitterName: input.SubmitterName,
		SubmittedAt:   submittedAt,
		Answers:       cloneSubmissionAnswers(input.Answers),
	}

	if item.Type == TypeNamed && input.SubmitterID > 0 {
		replaced := false
		for index, existing := range item.Submissions {
			if existing.SubmitterID == input.SubmitterID {
				submission.ID = existing.ID
				item.Submissions[index] = submission
				replaced = true
				break
			}
		}
		if !replaced {
			item.Submissions = append(item.Submissions, submission)
		}
	} else {
		item.Submissions = append(item.Submissions, submission)
	}

	item.SubmissionCount = len(item.Submissions)
	if err := service.repository.Update(item); err != nil {
		return Receipt{}, err
	}

	return Receipt{
		SubmissionID: submission.ID,
		SurveyID:     item.ID,
		SurveyTitle:  item.Title,
		Status:       "submitted",
		SubmittedAt:  submission.SubmittedAt,
		Answers:      cloneSubmissionAnswers(submission.Answers),
	}, nil
}

func (service *Service) ListTodos(userID int64) ([]TodoItem, error) {
	items, err := service.repository.List()
	if err != nil {
		return nil, err
	}

	todos := make([]TodoItem, 0)
	for _, item := range items {
		if item.Type != TypeNamed || item.Status != StatusPublished {
			continue
		}
		if !surveyVisibleToUser(item, userID, service.audienceDirectory.OrgIDForUser(userID)) {
			continue
		}
		if hasSubmitted(item, userID) {
			continue
		}

		todos = append(todos, TodoItem{
			SurveyID:    item.ID,
			SurveyTitle: item.Title,
			SurveyType:  item.Type,
			Status:      "pending",
		})
	}

	return todos, nil
}

func (service *Service) ListMySubmissions(userID int64) ([]MySubmissionItem, error) {
	items, err := service.repository.List()
	if err != nil {
		return nil, err
	}

	records := make([]MySubmissionItem, 0)
	for _, item := range items {
		if item.Type != TypeNamed {
			continue
		}
		if !surveyVisibleToUser(item, userID, service.audienceDirectory.OrgIDForUser(userID)) {
			continue
		}

		status := ""
		switch {
		case hasSubmitted(item, userID):
			status = "submitted"
		case item.Status == StatusPublished:
			status = "pending"
		case item.Status == StatusClosed || item.Status == StatusArchived:
			status = "expired_unsubmitted"
		default:
			continue
		}

		records = append(records, MySubmissionItem{
			SurveyID:    item.ID,
			SurveyTitle: item.Title,
			SurveyType:  item.Type,
			Status:      status,
		})
	}

	return records, nil
}

func (service *Service) ListNotifications(userID int64) ([]Notification, error) {
	items := make([]Notification, 0)
	for _, notification := range service.notifications {
		if notification.UserID == userID {
			items = append(items, notification)
		}
	}
	return items, nil
}

func (service *Service) MarkNotificationRead(userID int64, notificationID int64) error {
	for index, notification := range service.notifications {
		if notification.ID == notificationID && notification.UserID == userID {
			service.notifications[index].IsRead = true
			return nil
		}
	}
	return ErrSurveyNotFound
}

func (service *Service) Close(id int64, now time.Time, reason string) (Survey, error) {
	survey, err := service.repository.GetByID(id)
	if err != nil {
		return Survey{}, err
	}

	survey.Status = StatusClosed
	survey.ClosedAt = &now
	survey.ClosedReason = reason
	if err := service.repository.Update(survey); err != nil {
		return Survey{}, err
	}

	service.writeAuditLog(survey.ID, survey.CreatedBy, AuditActionClose, "close survey", now)

	return survey, nil
}

func (service *Service) UpdateMetadata(input UpdateMetadataInput) (Survey, error) {
	survey, err := service.repository.GetByID(input.SurveyID)
	if err != nil {
		return Survey{}, err
	}

	audienceChanged := input.AudienceRules != nil && !sameAudienceRules(survey.AudienceRules, input.AudienceRules)

	survey.Title = input.Title
	survey.Description = input.Description

	if input.AccessGrants != nil {
		survey.AccessGrants = cloneAccessGrants(input.AccessGrants)
	}

	if input.AudienceRules != nil {
		survey.AudienceRules = cloneAudienceRules(input.AudienceRules)
	}

	if err := service.repository.Update(survey); err != nil {
		return Survey{}, err
	}

	service.writeAuditLog(survey.ID, input.ActorID, AuditActionEdit, "edit survey metadata", time.Now())
	if audienceChanged {
		service.writeAuditLog(survey.ID, input.ActorID, AuditActionAudienceChange, "change survey audience", time.Now())
	}

	return survey, nil
}

func (service *Service) ReplaceQuestions(id int64, questions []Question) error {
	survey, err := service.repository.GetByID(id)
	if err != nil {
		return err
	}

	if survey.Status == StatusPublished {
		return ErrStructuralEditAfterPublish
	}

	survey.Questions = cloneQuestions(questions)
	return service.repository.Update(survey)
}

func (service *Service) UpdateTimeConfig(id int64, config TimeConfig) error {
	survey, err := service.repository.GetByID(id)
	if err != nil {
		return err
	}

	if survey.Status == StatusPublished {
		return ErrTimeConfigEditAfterPublish
	}

	survey.PublishAt = config.PublishAt
	survey.DeadlineAt = config.DeadlineAt
	survey.ReminderAt = config.DeadlineReminderAt
	return service.repository.Update(survey)
}

func (service *Service) Copy(id int64, actorID int64) (Survey, error) {
	survey, err := service.repository.GetByID(id)
	if err != nil {
		return Survey{}, err
	}

	cloned := survey
	cloned.ID = 0
	cloned.Status = StatusDraft
	cloned.CreatedBy = actorID
	cloned.PublishAt = nil
	cloned.ClosedAt = nil
	cloned.ClosedReason = ""
	cloned.SubmissionCount = 0
	cloned.ShareToken = randomToken()
	cloned.Questions = cloneQuestions(survey.Questions)
	cloned.AudienceRules = cloneAudienceRules(survey.AudienceRules)
	cloned.AccessGrants = cloneAccessGrants(survey.AccessGrants)

	return service.repository.Create(cloned)
}

func cloneQuestions(questions []Question) []Question {
	cloned := make([]Question, len(questions))
	for index, question := range questions {
		cloned[index] = question
		if question.Options != nil {
			cloned[index].Options = append([]Option(nil), question.Options...)
		}
	}
	return cloned
}

func cloneAudienceRules(rules []AudienceRule) []AudienceRule {
	return append([]AudienceRule(nil), rules...)
}

func cloneAccessGrants(grants []AccessGrant) []AccessGrant {
	return append([]AccessGrant(nil), grants...)
}

func cloneSubmissionAnswers(answers []SubmissionAnswer) []SubmissionAnswer {
	return append([]SubmissionAnswer(nil), answers...)
}

func splitAnswerValues(value string) []string {
	parts := strings.Split(value, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
}

func surveyVisibleToUser(item Survey, userID int64, orgID string) bool {
	for _, rule := range item.AudienceRules {
		switch {
		case rule.Type == AudienceAllNamedUsers:
			return true
		case rule.Type == AudienceNamedUser && rule.TargetUserID == userID:
			return true
		case rule.Type == AudienceNamedOrg && rule.TargetOrgID != "" && rule.TargetOrgID == orgID:
			return true
		}
	}
	return false
}

func hasSubmitted(item Survey, userID int64) bool {
	for _, submission := range item.Submissions {
		if submission.SubmitterID == userID {
			return true
		}
	}
	return false
}

func (service *Service) createPublishNotifications(item Survey, now time.Time) {
	if item.Type != TypeNamed {
		return
	}

	recipients := resolveRecipients(service.audienceDirectory, item.AudienceRules)
	for _, userID := range recipients {
		service.notifications = append(service.notifications, Notification{
			ID:        service.nextNotificationID,
			UserID:    userID,
			SurveyID:  item.ID,
			Type:      NotificationTypeNewSurvey,
			Title:     "新问卷待填写",
			Content:   item.Title,
			IsRead:    false,
			CreatedAt: now,
		})
		service.nextNotificationID++
	}
}

func resolveRecipients(directory AudienceDirectory, rules []AudienceRule) []int64 {
	recipients := make([]AudienceRecipient, 0)
	for _, rule := range rules {
		switch rule.Type {
		case AudienceAllNamedUsers:
			for _, userID := range directory.AllNamedUserIDs() {
				recipients = append(recipients, AudienceRecipient{UserID: userID, RuleType: rule.Type})
			}
		case AudienceNamedUser:
			recipients = append(recipients, AudienceRecipient{UserID: rule.TargetUserID, RuleType: rule.Type})
		case AudienceNamedOrg:
			for _, userID := range directory.UserIDsForOrg(rule.TargetOrgID) {
				recipients = append(recipients, AudienceRecipient{UserID: userID, RuleType: rule.Type})
			}
		}
	}

	deduped := DeduplicateAudienceRecipients(recipients)
	userIDs := make([]int64, 0, len(deduped))
	for _, recipient := range deduped {
		userIDs = append(userIDs, recipient.UserID)
	}
	return userIDs
}

func randomToken() string {
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err != nil {
		return time.Now().Format("20060102150405")
	}
	return hex.EncodeToString(buffer)
}

func maxInt(left int, right int) int {
	if left > right {
		return left
	}
	return right
}

func validateSurveyAvailability(item Survey) error {
	switch item.Status {
	case StatusDraft, StatusScheduled:
		return ErrSurveyNotPublished
	case StatusClosed:
		return ErrSurveyClosed
	case StatusArchived:
		return ErrSurveyArchived
	case StatusDeleted:
		return ErrSurveyDeleted
	case StatusPublished:
		return nil
	default:
		return ErrSurveyNotPublished
	}
}

func sameAudienceRules(left []AudienceRule, right []AudienceRule) bool {
	if len(left) != len(right) {
		return false
	}

	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}

	return true
}
