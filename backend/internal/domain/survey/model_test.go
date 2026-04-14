package survey

import "testing"

func TestAnonymousSurveyUsesIndependentSubmissions(t *testing.T) {
	submissionMode := SubmissionModeForSurvey(Survey{
		Type:               TypeAnonymous,
		AllowNamedResubmit: false,
	})

	if submissionMode != SubmissionModeCreateNew {
		t.Fatalf("expected anonymous surveys to create independent submissions, got %s", submissionMode)
	}
}

func TestNamedSurveyAllowsOverwriteWhenEnabled(t *testing.T) {
	submissionMode := SubmissionModeForSurvey(Survey{
		Type:               TypeNamed,
		AllowNamedResubmit: true,
	})

	if submissionMode != SubmissionModeOverwriteLatest {
		t.Fatalf("expected named surveys with resubmit enabled to overwrite latest submission, got %s", submissionMode)
	}
}

func TestSubmissionOrgSnapshotFreezesAudienceOrgAtSubmitTime(t *testing.T) {
	snapshot := NewSubmissionOrgSnapshot("org-001", "华东大区")

	if snapshot.OrgID != "org-001" {
		t.Fatalf("expected frozen org id to be preserved, got %s", snapshot.OrgID)
	}

	if snapshot.OrgName != "华东大区" {
		t.Fatalf("expected frozen org name to be preserved, got %s", snapshot.OrgName)
	}
}

func TestNamedAudienceDeduplicatesUsersMatchedByMultipleRules(t *testing.T) {
	recipients := DeduplicateAudienceRecipients([]AudienceRecipient{
		{UserID: 101, RuleType: AudienceNamedUser},
		{UserID: 101, RuleType: AudienceNamedOrg},
		{UserID: 202, RuleType: AudienceNamedOrg},
	})

	if len(recipients) != 2 {
		t.Fatalf("expected deduplicated audience size to be 2, got %d", len(recipients))
	}
}

func TestDraftStorageDependsOnSurveyType(t *testing.T) {
	if DraftStorageModeForSurvey(Survey{Type: TypeNamed}) != DraftStorageServer {
		t.Fatal("expected named survey drafts to be stored on the server")
	}

	if DraftStorageModeForSurvey(Survey{Type: TypeAnonymous}) != DraftStorageLocalOnly {
		t.Fatal("expected anonymous survey drafts to stay local only")
	}
}
