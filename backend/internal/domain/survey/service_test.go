package survey

import (
	"bytes"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func TestCreateAnonymousSurveyGeneratesStableShareToken(t *testing.T) {
	service := NewService()

	created, err := service.Create(CreateSurveyInput{
		ActorID:     1001,
		Title:       "员工满意度调查",
		Description: "Q2 匿名问卷",
		Type:        TypeAnonymous,
		Questions: []Question{
			{Title: "你对办公环境满意吗？", Type: QuestionTypeSingle},
		},
	})
	if err != nil {
		t.Fatalf("expected survey creation to succeed, got error: %v", err)
	}

	if created.ShareToken == "" {
		t.Fatal("expected anonymous survey to generate a stable share token")
	}

	if created.Status != StatusDraft {
		t.Fatalf("expected new survey status to be draft, got %s", created.Status)
	}
}

func TestCreateNamedSurveyPersistsAudienceAndAccessGrants(t *testing.T) {
	service := NewService()

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1002,
		Title:   "培训反馈",
		Type:    TypeNamed,
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
			{Type: AudienceNamedOrg, TargetOrgID: "org-east"},
		},
		AccessGrants: []AccessGrant{
			{UserID: 3001, Type: GrantCollaborator},
			{UserID: 3002, Type: GrantViewer},
		},
	})
	if err != nil {
		t.Fatalf("expected named survey creation to succeed, got error: %v", err)
	}

	if len(created.AudienceRules) != 2 {
		t.Fatalf("expected 2 audience rules, got %d", len(created.AudienceRules))
	}

	if len(created.AccessGrants) != 2 {
		t.Fatalf("expected 2 access grants, got %d", len(created.AccessGrants))
	}
}

func TestCopySurveyCreatesNewDraftWithoutSubmissionCarryOver(t *testing.T) {
	repository := NewInMemoryRepository()
	service := NewServiceWithRepository(repository)

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1003,
		Title:   "季度脉搏调查",
		Type:    TypeNamed,
		Questions: []Question{
			{Title: "你会推荐公司给朋友吗？", Type: QuestionTypeBoolean},
		},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got error: %v", err)
	}

	created.SubmissionCount = 12
	if err := repository.Update(created); err != nil {
		t.Fatalf("expected seed update to succeed, got error: %v", err)
	}

	cloned, err := service.Copy(created.ID, 1003)
	if err != nil {
		t.Fatalf("expected copy to succeed, got error: %v", err)
	}

	if cloned.ID == created.ID {
		t.Fatal("expected copied survey to have a new id")
	}

	if cloned.Status != StatusDraft {
		t.Fatalf("expected copied survey status to be draft, got %s", cloned.Status)
	}

	if cloned.SubmissionCount != 0 {
		t.Fatalf("expected copied survey to reset submissions, got %d", cloned.SubmissionCount)
	}
}

func TestPublishedSurveyAllowsMetadataUpdateButBlocksStructuralEdits(t *testing.T) {
	service := NewService()
	now := time.Date(2026, 4, 13, 10, 0, 0, 0, time.FixedZone("CST", 8*3600))

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1004,
		Title:   "季度沟通反馈",
		Type:    TypeNamed,
		Questions: []Question{
			{Title: "原题目", Type: QuestionTypeText},
		},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got error: %v", err)
	}

	if _, err = service.Publish(created.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got error: %v", err)
	}

	updated, err := service.UpdateMetadata(UpdateMetadataInput{
		SurveyID:     created.ID,
		Title:        "季度沟通反馈（修订标题）",
		Description:  "仅修改元信息",
		ActorID:      1004,
		AccessGrants: []AccessGrant{{UserID: 4001, Type: GrantViewer}},
	})
	if err != nil {
		t.Fatalf("expected metadata update to succeed after publish, got error: %v", err)
	}

	if updated.Title != "季度沟通反馈（修订标题）" {
		t.Fatalf("expected updated title to persist, got %s", updated.Title)
	}

	err = service.ReplaceQuestions(created.ID, []Question{
		{Title: "新题目", Type: QuestionTypeSingle},
	})
	if err != ErrStructuralEditAfterPublish {
		t.Fatalf("expected structural edit error after publish, got %v", err)
	}
}

func TestPublishedSurveyBlocksTimeConfigUpdatesAndKeepsShareTokenStable(t *testing.T) {
	service := NewService()
	now := time.Date(2026, 4, 13, 10, 0, 0, 0, time.FixedZone("CST", 8*3600))
	deadline := now.Add(24 * time.Hour)
	reminder := now.Add(23 * time.Hour)

	created, err := service.Create(CreateSurveyInput{
		ActorID:            1005,
		Title:              "组织协同体验调查",
		Type:               TypeNamed,
		DeadlineAt:         &deadline,
		DeadlineReminderAt: &reminder,
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got error: %v", err)
	}

	published, err := service.Publish(created.ID, now)
	if err != nil {
		t.Fatalf("expected publish to succeed, got error: %v", err)
	}

	originalShareToken := published.ShareToken
	newDeadline := deadline.Add(24 * time.Hour)

	err = service.UpdateTimeConfig(created.ID, TimeConfig{
		DeadlineAt: &newDeadline,
	})
	if err != ErrTimeConfigEditAfterPublish {
		t.Fatalf("expected time config edit to be blocked after publish, got %v", err)
	}

	updated, err := service.UpdateMetadata(UpdateMetadataInput{
		SurveyID:    created.ID,
		Title:       "组织协同体验调查（文案微调）",
		Description: "不改变题目结构",
		ActorID:     1005,
	})
	if err != nil {
		t.Fatalf("expected metadata update to succeed, got error: %v", err)
	}

	if updated.ShareToken != originalShareToken {
		t.Fatalf("expected share token to stay stable after metadata update, got %s", updated.ShareToken)
	}
}

func TestListTodosAndMySubmissionsForNamedUser(t *testing.T) {
	service := NewService()
	now := time.Date(2026, 4, 14, 10, 0, 0, 0, time.FixedZone("CST", 8*3600))

	publishedPending, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Pending Named Survey",
		Type:    TypeNamed,
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
		},
		Questions: []Question{{Title: "Question 1", Type: QuestionTypeSingle}},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}
	if _, err := service.Publish(publishedPending.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}

	publishedSubmitted, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Submitted Named Survey",
		Type:    TypeNamed,
		AudienceRules: []AudienceRule{
			{Type: AudienceAllNamedUsers},
		},
		Questions: []Question{{Title: "Question 2", Type: QuestionTypeText}},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}
	if _, err := service.Publish(publishedSubmitted.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}
	if _, err := service.Submit(SubmitInput{
		SurveyID:      publishedSubmitted.ID,
		SubmitterID:   2001,
		SubmitterName: "Demo User",
		Answers:       []SubmissionAnswer{{QuestionTitle: "Question 2", QuestionType: QuestionTypeText, Value: "done"}},
	}); err != nil {
		t.Fatalf("expected submit to succeed, got %v", err)
	}

	closedUnsubmitted, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Closed Named Survey",
		Type:    TypeNamed,
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
		},
		Questions: []Question{{Title: "Question 3", Type: QuestionTypeBoolean}},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}
	if _, err := service.Publish(closedUnsubmitted.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}
	if _, err := service.Close(closedUnsubmitted.ID, now.Add(time.Hour), "manual_close"); err != nil {
		t.Fatalf("expected close to succeed, got %v", err)
	}

	todos, err := service.ListTodos(2001)
	if err != nil {
		t.Fatalf("expected todos to load, got %v", err)
	}
	if len(todos) != 1 || todos[0].SurveyTitle != "Pending Named Survey" {
		t.Fatalf("expected one pending todo, got %+v", todos)
	}

	items, err := service.ListMySubmissions(2001)
	if err != nil {
		t.Fatalf("expected submissions to load, got %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 personal records, got %+v", items)
	}

	statuses := map[string]string{}
	for _, item := range items {
		statuses[item.SurveyTitle] = item.Status
	}

	if statuses["Submitted Named Survey"] != "submitted" {
		t.Fatalf("expected submitted survey status, got %+v", statuses)
	}
	if statuses["Pending Named Survey"] != "pending" {
		t.Fatalf("expected pending survey status, got %+v", statuses)
	}
	if statuses["Closed Named Survey"] != "expired_unsubmitted" {
		t.Fatalf("expected expired_unsubmitted status, got %+v", statuses)
	}
}

func TestNamedSurveyRefillsLatestAnswersAndOverwritesSubmission(t *testing.T) {
	service := NewService()
	now := time.Date(2026, 4, 14, 10, 0, 0, 0, time.FixedZone("CST", 8*3600))

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Refill Named Survey",
		Type:    TypeNamed,
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
		},
		Questions: []Question{
			{Title: "Question 1", Type: QuestionTypeSingle},
			{Title: "Question 2", Type: QuestionTypeText},
		},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}
	if _, err := service.Publish(created.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}

	if _, err := service.Submit(SubmitInput{
		SurveyID:      created.ID,
		SubmitterID:   2001,
		SubmitterName: "Demo User",
		Answers: []SubmissionAnswer{
			{QuestionTitle: "Question 1", QuestionType: QuestionTypeSingle, Value: "A"},
			{QuestionTitle: "Question 2", QuestionType: QuestionTypeText, Value: "first"},
		},
	}); err != nil {
		t.Fatalf("expected first submit to succeed, got %v", err)
	}

	form, err := service.GetFormForUser(created.ID, 2001)
	if err != nil {
		t.Fatalf("expected refill form to load, got %v", err)
	}
	if len(form.ExistingAnswers) != 2 {
		t.Fatalf("expected existing answers to refill, got %+v", form.ExistingAnswers)
	}
	if form.ExistingAnswers[0].Value != "A" || form.ExistingAnswers[1].Value != "first" {
		t.Fatalf("expected stored answers to refill, got %+v", form.ExistingAnswers)
	}

	receipt, err := service.Submit(SubmitInput{
		SurveyID:      created.ID,
		SubmitterID:   2001,
		SubmitterName: "Demo User",
		Answers: []SubmissionAnswer{
			{QuestionTitle: "Question 1", QuestionType: QuestionTypeSingle, Value: "B"},
			{QuestionTitle: "Question 2", QuestionType: QuestionTypeText, Value: "second"},
		},
	})
	if err != nil {
		t.Fatalf("expected second submit to overwrite, got %v", err)
	}
	if receipt.Answers[0].Value != "B" || receipt.Answers[1].Value != "second" {
		t.Fatalf("expected overwritten answers in receipt, got %+v", receipt.Answers)
	}

	item, err := service.Get(created.ID)
	if err != nil {
		t.Fatalf("expected survey to load, got %v", err)
	}
	if len(item.Submissions) != 1 {
		t.Fatalf("expected named resubmit to overwrite latest, got %+v", item.Submissions)
	}
	if item.Submissions[0].Answers[0].Value != "B" {
		t.Fatalf("expected latest stored value to be overwritten, got %+v", item.Submissions[0].Answers)
	}
}

func TestPublishNamedSurveyCreatesUnreadNotificationsAndMarksRead(t *testing.T) {
	service := NewService()
	now := time.Date(2026, 4, 14, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Notification Survey",
		Type:    TypeNamed,
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
		},
		Questions: []Question{{Title: "Question 1", Type: QuestionTypeSingle}},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}

	if _, err := service.Publish(created.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}

	notifications, err := service.ListNotifications(2001)
	if err != nil {
		t.Fatalf("expected notifications to load, got %v", err)
	}
	if len(notifications) != 1 {
		t.Fatalf("expected one notification, got %+v", notifications)
	}
	if notifications[0].Type != NotificationTypeNewSurvey || notifications[0].IsRead {
		t.Fatalf("expected unread new-survey notification, got %+v", notifications[0])
	}

	if err := service.MarkNotificationRead(2001, notifications[0].ID); err != nil {
		t.Fatalf("expected mark read to succeed, got %v", err)
	}

	notifications, err = service.ListNotifications(2001)
	if err != nil {
		t.Fatalf("expected notifications reload to succeed, got %v", err)
	}
	if !notifications[0].IsRead {
		t.Fatalf("expected notification to become read, got %+v", notifications[0])
	}
}

func TestListResultSubmissionsReturnsEffectiveAnswers(t *testing.T) {
	service := NewService()
	now := time.Date(2026, 4, 14, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Result Submission Survey",
		Type:    TypeNamed,
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
		},
		Questions: []Question{
			{Title: "Question 1", Type: QuestionTypeSingle},
			{Title: "Question 2", Type: QuestionTypeText},
		},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}
	if _, err := service.Publish(created.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}

	if _, err := service.Submit(SubmitInput{
		SurveyID:      created.ID,
		SubmitterID:   2001,
		SubmitterName: "Demo User",
		Answers: []SubmissionAnswer{
			{QuestionTitle: "Question 1", QuestionType: QuestionTypeSingle, Value: "B"},
			{QuestionTitle: "Question 2", QuestionType: QuestionTypeText, Value: "second"},
		},
	}); err != nil {
		t.Fatalf("expected submit to succeed, got %v", err)
	}

	submissions, err := service.ListResultSubmissions(created.ID)
	if err != nil {
		t.Fatalf("expected result submissions to load, got %v", err)
	}
	if len(submissions) != 1 {
		t.Fatalf("expected one effective submission, got %+v", submissions)
	}
	if submissions[0].SubmitterName != "Demo User" {
		t.Fatalf("expected submitter name to be preserved, got %+v", submissions[0])
	}
	if len(submissions[0].Answers) != 2 || submissions[0].Answers[1].Value != "second" {
		t.Fatalf("expected submission answers to be returned, got %+v", submissions[0].Answers)
	}
}

func TestListQuestionSummariesAggregatesSingleMultipleAndTextAnswers(t *testing.T) {
	service := NewService()
	now := time.Date(2026, 4, 14, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Question Summary Survey",
		Type:    TypeAnonymous,
		Questions: []Question{
			{
				Title:   "Question 1",
				Type:    QuestionTypeSingle,
				Options: []Option{{Content: "A"}, {Content: "B"}},
			},
			{
				Title:   "Question 2",
				Type:    QuestionTypeMultiple,
				Options: []Option{{Content: "X"}, {Content: "Y"}, {Content: "Z"}},
			},
			{
				Title: "Question 3",
				Type:  QuestionTypeText,
			},
		},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}
	if _, err := service.Publish(created.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}

	_, _ = service.Submit(SubmitInput{
		SurveyID:      created.ID,
		SubmitterName: "Anonymous",
		Answers: []SubmissionAnswer{
			{QuestionTitle: "Question 1", QuestionType: QuestionTypeSingle, Value: "A"},
			{QuestionTitle: "Question 2", QuestionType: QuestionTypeMultiple, Value: "X, Y"},
			{QuestionTitle: "Question 3", QuestionType: QuestionTypeText, Value: "first feedback"},
		},
	})
	_, _ = service.Submit(SubmitInput{
		SurveyID:      created.ID,
		SubmitterName: "Anonymous",
		Answers: []SubmissionAnswer{
			{QuestionTitle: "Question 1", QuestionType: QuestionTypeSingle, Value: "B"},
			{QuestionTitle: "Question 2", QuestionType: QuestionTypeMultiple, Value: "Y"},
			{QuestionTitle: "Question 3", QuestionType: QuestionTypeText, Value: "second feedback"},
		},
	})

	summaries, err := service.ListQuestionSummaries(created.ID)
	if err != nil {
		t.Fatalf("expected question summaries to load, got %v", err)
	}
	if len(summaries) != 3 {
		t.Fatalf("expected 3 question summaries, got %+v", summaries)
	}
	if summaries[0].QuestionTitle != "Question 1" || summaries[0].OptionCounts[0].Count != 1 || summaries[0].OptionCounts[1].Count != 1 {
		t.Fatalf("expected single-choice counts, got %+v", summaries[0])
	}
	if summaries[1].QuestionTitle != "Question 2" || summaries[1].OptionCounts[1].Count != 2 {
		t.Fatalf("expected multi-choice aggregated counts, got %+v", summaries[1])
	}
	if summaries[2].QuestionTitle != "Question 3" || summaries[2].ResponseCount != 2 || summaries[2].SampleAnswers[0] != "first feedback" {
		t.Fatalf("expected text summaries with samples, got %+v", summaries[2])
	}
}

func TestListAudienceProgressReturnsDeduplicatedNamedRecipients(t *testing.T) {
	service := NewService()
	now := time.Date(2026, 4, 14, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Audience Progress Survey",
		Type:    TypeNamed,
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
			{Type: AudienceNamedOrg, TargetOrgID: "org-east"},
			{Type: AudienceNamedUser, TargetUserID: 2002},
		},
		Questions: []Question{{Title: "Question 1", Type: QuestionTypeSingle}},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}
	if _, err := service.Publish(created.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}
	if _, err := service.Submit(SubmitInput{
		SurveyID:      created.ID,
		SubmitterID:   2001,
		SubmitterName: "Demo User",
		Answers: []SubmissionAnswer{
			{QuestionTitle: "Question 1", QuestionType: QuestionTypeSingle, Value: "A"},
		},
	}); err != nil {
		t.Fatalf("expected submit to succeed, got %v", err)
	}

	progress, err := service.ListAudienceProgress(created.ID)
	if err != nil {
		t.Fatalf("expected audience progress to load, got %v", err)
	}
	if len(progress) != 2 {
		t.Fatalf("expected deduplicated audience recipients, got %+v", progress)
	}
	if progress[0].UserID != 2001 || !progress[0].Submitted {
		t.Fatalf("expected first recipient submitted, got %+v", progress[0])
	}
	if progress[1].UserID != 2002 || progress[1].Submitted {
		t.Fatalf("expected second recipient pending, got %+v", progress[1])
	}
}

func TestDepartmentLeaderGetsScopedNamedResultsAndAnonymousIsBlocked(t *testing.T) {
	directory := NewStaticAudienceDirectory(
		map[int64]string{
			2001: "org-east",
			2002: "org-south",
			2003: "org-east-sh",
		},
		map[string][]int64{
			"org-east":    {2001},
			"org-south":   {2002},
			"org-east-sh": {2003},
		},
		[]int64{2001, 2002, 2003},
	)
	service := NewServiceWithDependencies(NewInMemoryRepository(), directory)
	now := time.Date(2026, 4, 14, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))

	named, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Scoped Named Survey",
		Type:    TypeNamed,
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedOrg, TargetOrgID: "org-east"},
			{Type: AudienceNamedOrg, TargetOrgID: "org-east-sh"},
			{Type: AudienceNamedOrg, TargetOrgID: "org-south"},
		},
		Questions: []Question{{Title: "Question 1", Type: QuestionTypeSingle}},
	})
	if err != nil {
		t.Fatalf("expected named create to succeed, got %v", err)
	}
	if _, err := service.Publish(named.ID, now); err != nil {
		t.Fatalf("expected named publish to succeed, got %v", err)
	}
	_, _ = service.Submit(SubmitInput{
		SurveyID:      named.ID,
		SubmitterID:   2001,
		SubmitterName: "East User",
		Answers:       []SubmissionAnswer{{QuestionTitle: "Question 1", QuestionType: QuestionTypeSingle, Value: "A"}},
	})
	_, _ = service.Submit(SubmitInput{
		SurveyID:      named.ID,
		SubmitterID:   2002,
		SubmitterName: "South User",
		Answers:       []SubmissionAnswer{{QuestionTitle: "Question 1", QuestionType: QuestionTypeSingle, Value: "B"}},
	})

	leader := Actor{UserID: 4001, Roles: []SystemRole{RoleDepartmentLeader}, OrgID: "org-east"}
	results, err := service.GetResultsForActor(named.ID, leader)
	if err != nil {
		t.Fatalf("expected scoped named results, got %v", err)
	}
	if results.TargetCount != 2 || results.SubmittedCount != 1 || results.PendingCount != 1 {
		t.Fatalf("expected leader-scoped counts, got %+v", results)
	}

	submissions, err := service.ListResultSubmissionsForActor(named.ID, leader)
	if err != nil {
		t.Fatalf("expected scoped submissions, got %v", err)
	}
	if len(submissions) != 1 || submissions[0].SubmitterID != 2001 {
		t.Fatalf("expected leader to only see east subtree submissions, got %+v", submissions)
	}

	anonymous, err := service.Create(CreateSurveyInput{
		ActorID:   1001,
		Title:     "Anonymous Survey",
		Type:      TypeAnonymous,
		Questions: []Question{{Title: "Question 1", Type: QuestionTypeSingle}},
	})
	if err != nil {
		t.Fatalf("expected anonymous create to succeed, got %v", err)
	}
	if _, err := service.Publish(anonymous.ID, now); err != nil {
		t.Fatalf("expected anonymous publish to succeed, got %v", err)
	}

	if _, err := service.GetResultsForActor(anonymous.ID, leader); err != ErrUnauthorized {
		t.Fatalf("expected leader anonymous results to be blocked, got %v", err)
	}
}

func TestMemberWithoutGrantCannotViewResults(t *testing.T) {
	service := NewService()
	now := time.Date(2026, 4, 14, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))

	created, err := service.Create(CreateSurveyInput{
		ActorID:   1001,
		Title:     "Protected Result Survey",
		Type:      TypeNamed,
		Questions: []Question{{Title: "Question 1", Type: QuestionTypeSingle}},
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
		},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}
	if _, err := service.Publish(created.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}

	member := Actor{UserID: 5001, Roles: []SystemRole{RoleMember}, OrgID: "org-west"}
	if _, err := service.GetResultsForActor(created.ID, member); err != ErrUnauthorized {
		t.Fatalf("expected member results access to be blocked, got %v", err)
	}
}

func TestListTodosUsesInjectedAudienceDirectoryForOrgVisibility(t *testing.T) {
	repository := NewInMemoryRepository()
	directory := NewStaticAudienceDirectory(
		map[int64]string{
			9001: "org-west",
		},
		map[string][]int64{
			"org-west": {9001},
		},
		[]int64{9001},
	)
	service := NewServiceWithDependencies(repository, directory)
	now := time.Date(2026, 4, 14, 14, 0, 0, 0, time.FixedZone("CST", 8*3600))

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Org Scoped Survey",
		Type:    TypeNamed,
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedOrg, TargetOrgID: "org-west"},
		},
		Questions: []Question{{Title: "Q1", Type: QuestionTypeSingle}},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}
	if _, err := service.Publish(created.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}

	todos, err := service.ListTodos(9001)
	if err != nil {
		t.Fatalf("expected todos to load, got %v", err)
	}
	if len(todos) != 1 || todos[0].SurveyTitle != "Org Scoped Survey" {
		t.Fatalf("expected org matched todo, got %+v", todos)
	}
}

func TestPublishNotificationsUseInjectedAudienceDirectoryAndDeduplicate(t *testing.T) {
	repository := NewInMemoryRepository()
	directory := NewStaticAudienceDirectory(
		map[int64]string{
			9001: "org-west",
			9002: "org-west",
			9101: "org-north",
		},
		map[string][]int64{
			"org-west": {9001, 9002},
		},
		[]int64{9101},
	)
	service := NewServiceWithDependencies(repository, directory)
	now := time.Date(2026, 4, 14, 15, 0, 0, 0, time.FixedZone("CST", 8*3600))

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Recipient Expansion Survey",
		Type:    TypeNamed,
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 9001},
			{Type: AudienceNamedOrg, TargetOrgID: "org-west"},
		},
		Questions: []Question{{Title: "Q1", Type: QuestionTypeSingle}},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}
	if _, err := service.Publish(created.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}

	user9001, err := service.ListNotifications(9001)
	if err != nil {
		t.Fatalf("expected notifications to load, got %v", err)
	}
	if len(user9001) != 1 {
		t.Fatalf("expected deduplicated notification for user 9001, got %+v", user9001)
	}

	user9002, err := service.ListNotifications(9002)
	if err != nil {
		t.Fatalf("expected notifications to load, got %v", err)
	}
	if len(user9002) != 1 {
		t.Fatalf("expected one notification for user 9002, got %+v", user9002)
	}
}

func TestExportResultsWorkbookIncludesSummaryAndSubmissionRows(t *testing.T) {
	service := NewService()
	now := time.Date(2026, 4, 14, 16, 0, 0, 0, time.FixedZone("CST", 8*3600))

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Export Survey",
		Type:    TypeNamed,
		Questions: []Question{
			{Title: "Question 1", Type: QuestionTypeSingle},
			{Title: "Question 2", Type: QuestionTypeText},
		},
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
		},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}
	if _, err := service.Publish(created.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}
	if _, err := service.Submit(SubmitInput{
		SurveyID:      created.ID,
		SubmitterID:   2001,
		SubmitterName: "Demo User",
		Answers: []SubmissionAnswer{
			{QuestionTitle: "Question 1", QuestionType: QuestionTypeSingle, Value: "A"},
			{QuestionTitle: "Question 2", QuestionType: QuestionTypeText, Value: "Done"},
		},
	}); err != nil {
		t.Fatalf("expected submit to succeed, got %v", err)
	}

	workbook, err := service.ExportResultsWorkbook(created.ID)
	if err != nil {
		t.Fatalf("expected export to succeed, got %v", err)
	}

	file, err := excelize.OpenReader(bytes.NewReader(workbook))
	if err != nil {
		t.Fatalf("expected workbook bytes to be readable, got %v", err)
	}
	defer file.Close()

	summaryTitle, err := file.GetCellValue("Summary", "B1")
	if err != nil {
		t.Fatalf("expected summary cell to be readable, got %v", err)
	}
	if summaryTitle != "Export Survey" {
		t.Fatalf("expected summary survey title, got %s", summaryTitle)
	}

	headerQuestion1, err := file.GetCellValue("Submissions", "E1")
	if err != nil {
		t.Fatalf("expected header cell to be readable, got %v", err)
	}
	if headerQuestion1 != "Question 1" {
		t.Fatalf("expected first question header, got %s", headerQuestion1)
	}

	answerValue, err := file.GetCellValue("Submissions", "E2")
	if err != nil {
		t.Fatalf("expected answer cell to be readable, got %v", err)
	}
	if answerValue != "A" {
		t.Fatalf("expected exported answer value A, got %s", answerValue)
	}
}

func TestDepartmentLeaderExportWorkbookIsScopedToVisibleOrg(t *testing.T) {
	directory := NewStaticAudienceDirectory(
		map[int64]string{
			2001: "org-east",
			2002: "org-south",
		},
		map[string][]int64{
			"org-east":  {2001},
			"org-south": {2002},
		},
		[]int64{2001, 2002},
	)
	service := NewServiceWithDependencies(NewInMemoryRepository(), directory)
	now := time.Date(2026, 4, 14, 17, 0, 0, 0, time.FixedZone("CST", 8*3600))

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Scoped Export Survey",
		Type:    TypeNamed,
		Questions: []Question{
			{Title: "Question 1", Type: QuestionTypeSingle},
		},
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedOrg, TargetOrgID: "org-east"},
			{Type: AudienceNamedOrg, TargetOrgID: "org-south"},
		},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}
	if _, err := service.Publish(created.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}
	_, _ = service.Submit(SubmitInput{
		SurveyID:      created.ID,
		SubmitterID:   2001,
		SubmitterName: "East User",
		Answers:       []SubmissionAnswer{{QuestionTitle: "Question 1", QuestionType: QuestionTypeSingle, Value: "A"}},
	})
	_, _ = service.Submit(SubmitInput{
		SurveyID:      created.ID,
		SubmitterID:   2002,
		SubmitterName: "South User",
		Answers:       []SubmissionAnswer{{QuestionTitle: "Question 1", QuestionType: QuestionTypeSingle, Value: "B"}},
	})

	workbook, err := service.ExportResultsWorkbookForActor(created.ID, Actor{
		UserID: 4001,
		Roles:  []SystemRole{RoleDepartmentLeader},
		OrgID:  "org-east",
	})
	if err != nil {
		t.Fatalf("expected scoped export to succeed, got %v", err)
	}

	file, err := excelize.OpenReader(bytes.NewReader(workbook))
	if err != nil {
		t.Fatalf("expected workbook bytes to be readable, got %v", err)
	}
	defer file.Close()

	submitterName, err := file.GetCellValue("Submissions", "C2")
	if err != nil {
		t.Fatalf("expected first submission row to be readable, got %v", err)
	}
	if submitterName != "East User" {
		t.Fatalf("expected east row to remain in scoped export, got %s", submitterName)
	}

	extraSubmitterName, err := file.GetCellValue("Submissions", "C3")
	if err != nil {
		t.Fatalf("expected second submission row to be readable, got %v", err)
	}
	if extraSubmitterName != "" {
		t.Fatalf("expected south row to be filtered out, got %s", extraSubmitterName)
	}
}
