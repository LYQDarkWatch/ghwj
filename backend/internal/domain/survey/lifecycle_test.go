package survey

import (
	"testing"
	"time"
)

func TestArchiveAndDeleteRequireValidLifecycleAndWriteAuditLogs(t *testing.T) {
	service := NewService()
	now := time.Date(2026, 4, 15, 9, 0, 0, 0, time.FixedZone("CST", 8*3600))

	created, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Lifecycle Control Survey",
		Type:    TypeNamed,
		Questions: []Question{
			{Title: "Question 1", Type: QuestionTypeSingle},
		},
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
		},
		AccessGrants: []AccessGrant{
			{UserID: 3001, Type: GrantCollaborator},
		},
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}

	if _, err := service.Publish(created.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}

	if _, err := service.Archive(created.ID, 1001, now.Add(time.Hour)); err != ErrArchiveRequiresClosedSurvey {
		t.Fatalf("expected archive-before-close to be blocked, got %v", err)
	}

	if _, err := service.Delete(created.ID, 1001, false, now.Add(2*time.Hour)); err != ErrDeleteConfirmationRequired {
		t.Fatalf("expected delete confirmation to be required, got %v", err)
	}

	if _, err := service.UpdateMetadata(UpdateMetadataInput{
		SurveyID:    created.ID,
		ActorID:     1001,
		Title:       "Lifecycle Control Survey Updated",
		Description: "Metadata update",
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
			{Type: AudienceNamedOrg, TargetOrgID: "org-east"},
		},
	}); err != nil {
		t.Fatalf("expected update metadata to succeed, got %v", err)
	}

	if _, err := service.ExportResultsWorkbook(created.ID); err != nil {
		t.Fatalf("expected export to succeed, got %v", err)
	}

	if _, err := service.Close(created.ID, now.Add(3*time.Hour), "manual_close"); err != nil {
		t.Fatalf("expected close to succeed, got %v", err)
	}

	archived, err := service.Archive(created.ID, 1001, now.Add(4*time.Hour))
	if err != nil {
		t.Fatalf("expected archive to succeed, got %v", err)
	}
	if archived.Status != StatusArchived {
		t.Fatalf("expected survey to become archived, got %s", archived.Status)
	}

	deleted, err := service.Delete(created.ID, 1001, true, now.Add(5*time.Hour))
	if err != nil {
		t.Fatalf("expected delete to succeed, got %v", err)
	}
	if deleted.Status != StatusDeleted {
		t.Fatalf("expected survey to become deleted, got %s", deleted.Status)
	}

	logs, err := service.ListAuditLogs(created.ID, Actor{UserID: 1001})
	if err != nil {
		t.Fatalf("expected creator to load audit logs, got %v", err)
	}

	if len(logs) != 7 {
		t.Fatalf("expected 7 audit log records, got %+v", logs)
	}

	actions := []AuditAction{
		logs[0].ActionType,
		logs[1].ActionType,
		logs[2].ActionType,
		logs[3].ActionType,
		logs[4].ActionType,
		logs[5].ActionType,
		logs[6].ActionType,
	}
	expected := []AuditAction{
		AuditActionPublish,
		AuditActionEdit,
		AuditActionAudienceChange,
		AuditActionExport,
		AuditActionClose,
		AuditActionArchive,
		AuditActionDelete,
	}
	for index, action := range expected {
		if actions[index] != action {
			t.Fatalf("expected audit action %s at index %d, got %+v", action, index, actions)
		}
	}

	if logs[0].ActorUserID != 1001 {
		t.Fatalf("expected audit actor to be 1001, got %+v", logs[0])
	}

	collaboratorLogs, err := service.ListAuditLogs(created.ID, Actor{UserID: 3001})
	if err != nil {
		t.Fatalf("expected collaborator to load audit logs, got %v", err)
	}
	if len(collaboratorLogs) != len(logs) {
		t.Fatalf("expected collaborator to see the same logs, got %+v", collaboratorLogs)
	}

	if _, err := service.ListAuditLogs(created.ID, Actor{UserID: 4001}); err != ErrUnauthorized {
		t.Fatalf("expected non-collaborator to be blocked, got %v", err)
	}
}

func TestSurveyAccessErrorsExposeLifecycleAndAudienceStates(t *testing.T) {
	service := NewService()
	now := time.Date(2026, 4, 15, 10, 0, 0, 0, time.FixedZone("CST", 8*3600))

	draftAnonymous, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Draft Anonymous Survey",
		Type:    TypeAnonymous,
		Questions: []Question{
			{Title: "Question 1", Type: QuestionTypeSingle},
		},
	})
	if err != nil {
		t.Fatalf("expected draft create to succeed, got %v", err)
	}

	if _, err := service.GetForm(draftAnonymous.ID); err != ErrSurveyNotPublished {
		t.Fatalf("expected draft form load to return not published, got %v", err)
	}

	namedPublished, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Named Access Survey",
		Type:    TypeNamed,
		Questions: []Question{
			{Title: "Question 1", Type: QuestionTypeSingle},
		},
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
		},
	})
	if err != nil {
		t.Fatalf("expected named create to succeed, got %v", err)
	}

	if _, err := service.Publish(namedPublished.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}

	if _, err := service.GetForm(namedPublished.ID); err != ErrLoginRequired {
		t.Fatalf("expected named form without login to require login, got %v", err)
	}

	if _, err := service.GetFormForUser(namedPublished.ID, 3001); err != ErrRemovedFromAudience {
		t.Fatalf("expected removed-from-audience error, got %v", err)
	}

	if _, err := service.Submit(SubmitInput{
		SurveyID:      namedPublished.ID,
		SubmitterName: "Anonymous",
		Answers:       []SubmissionAnswer{{QuestionTitle: "Question 1", QuestionType: QuestionTypeSingle, Value: "A"}},
	}); err != ErrLoginRequired {
		t.Fatalf("expected named submit without login to require login, got %v", err)
	}

	if _, err := service.Close(namedPublished.ID, now.Add(time.Hour), "manual_close"); err != nil {
		t.Fatalf("expected close to succeed, got %v", err)
	}

	if _, err := service.GetFormForUser(namedPublished.ID, 2001); err != ErrSurveyClosed {
		t.Fatalf("expected closed form load to return closed error, got %v", err)
	}

	archivedSurvey, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Archived Survey",
		Type:    TypeNamed,
		Questions: []Question{
			{Title: "Question 1", Type: QuestionTypeSingle},
		},
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
		},
	})
	if err != nil {
		t.Fatalf("expected archived survey create to succeed, got %v", err)
	}
	if _, err := service.Publish(archivedSurvey.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}
	if _, err := service.Close(archivedSurvey.ID, now.Add(2*time.Hour), "manual_close"); err != nil {
		t.Fatalf("expected close to succeed, got %v", err)
	}
	if _, err := service.Archive(archivedSurvey.ID, 1001, now.Add(3*time.Hour)); err != nil {
		t.Fatalf("expected archive to succeed, got %v", err)
	}

	if _, err := service.GetFormForUser(archivedSurvey.ID, 2001); err != ErrSurveyArchived {
		t.Fatalf("expected archived form load to return archived error, got %v", err)
	}

	deletedSurvey, err := service.Create(CreateSurveyInput{
		ActorID: 1001,
		Title:   "Deleted Survey",
		Type:    TypeNamed,
		Questions: []Question{
			{Title: "Question 1", Type: QuestionTypeSingle},
		},
		AudienceRules: []AudienceRule{
			{Type: AudienceNamedUser, TargetUserID: 2001},
		},
	})
	if err != nil {
		t.Fatalf("expected deleted survey create to succeed, got %v", err)
	}
	if _, err := service.Publish(deletedSurvey.ID, now); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}
	if _, err := service.Close(deletedSurvey.ID, now.Add(2*time.Hour), "manual_close"); err != nil {
		t.Fatalf("expected close to succeed, got %v", err)
	}
	if _, err := service.Archive(deletedSurvey.ID, 1001, now.Add(3*time.Hour)); err != nil {
		t.Fatalf("expected archive to succeed, got %v", err)
	}
	if _, err := service.Delete(deletedSurvey.ID, 1001, true, now.Add(4*time.Hour)); err != nil {
		t.Fatalf("expected delete to succeed, got %v", err)
	}

	if _, err := service.GetFormForUser(deletedSurvey.ID, 2001); err != ErrSurveyDeleted {
		t.Fatalf("expected deleted form load to return deleted error, got %v", err)
	}
}
