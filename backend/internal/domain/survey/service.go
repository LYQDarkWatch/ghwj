package survey

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"
)

var (
	ErrSurveyNotFound             = errors.New("survey not found")
	ErrStructuralEditAfterPublish = errors.New("structural edits are blocked after publish")
	ErrTimeConfigEditAfterPublish = errors.New("time configuration edits are blocked after publish")
	ErrSurveyNotPublished         = errors.New("survey is not available for submission")
)

type Service struct {
	repository         Repository
	audienceDirectory  AudienceDirectory
	notifications      []Notification
	nextNotificationID int64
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
		nextNotificationID: 1,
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

	return survey, nil
}

func (service *Service) GetResults(id int64) (Results, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return Results{}, err
	}

	targetCount := 0
	if item.Type == TypeNamed {
		targetCount = len(item.AudienceRules)
	}

	results := Results{
		SurveyID:       item.ID,
		SurveyTitle:    item.Title,
		SurveyType:     item.Type,
		Status:         item.Status,
		TargetCount:    targetCount,
		SubmittedCount: item.SubmissionCount,
		PendingCount:   maxInt(targetCount-item.SubmissionCount, 0),
		QuestionCount:  len(item.Questions),
	}

	return results, nil
}

func (service *Service) GetForm(id int64) (Form, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return Form{}, err
	}

	if item.Status != StatusPublished {
		return Form{}, ErrSurveyNotPublished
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
	form, err := service.GetForm(id)
	if err != nil {
		return Form{}, err
	}

	item, err := service.repository.GetByID(id)
	if err != nil {
		return Form{}, err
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

	if item.Status != StatusPublished {
		return Receipt{}, ErrSurveyNotPublished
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

	return survey, nil
}

func (service *Service) UpdateMetadata(input UpdateMetadataInput) (Survey, error) {
	survey, err := service.repository.GetByID(input.SurveyID)
	if err != nil {
		return Survey{}, err
	}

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
