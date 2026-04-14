package survey

import "testing"

func TestSurveyAdminCanPublishAcrossDepartments(t *testing.T) {
	actor := Actor{
		UserID: 2001,
		Roles:  []SystemRole{RoleSurveyAdmin},
		OrgID:  "org-a",
	}
	item := Survey{
		ID:        3001,
		CreatedBy: 9999,
	}

	if !CanPublishSurvey(actor, item, "") {
		t.Fatal("expected survey admin to publish across departments")
	}
}

func TestDepartmentLeaderCanViewDescendantDepartmentSubmission(t *testing.T) {
	tree := []OrgNode{
		{ID: "root"},
		{ID: "east", ParentID: "root"},
		{ID: "east-sh", ParentID: "east"},
	}

	visibleOrgIDs := ResolveLeaderVisibleOrgIDs("east", tree)
	submission := NewSubmissionOrgSnapshot("east-sh", "上海一区")

	if !IsSubmissionVisibleToLeader(submission, visibleOrgIDs) {
		t.Fatal("expected leader to view submissions from descendant departments")
	}
}

func TestDepartmentLeaderCannotEditSurveyTheyDoNotOwn(t *testing.T) {
	actor := Actor{
		UserID: 4001,
		Roles:  []SystemRole{RoleDepartmentLeader},
		OrgID:  "org-b",
	}
	item := Survey{
		ID:        3002,
		CreatedBy: 5001,
	}

	if CanEditSurvey(actor, item, "") {
		t.Fatal("expected department leader without survey grant to be blocked from editing")
	}
}

func TestViewerCanExportButCannotEdit(t *testing.T) {
	actor := Actor{
		UserID: 6001,
		Roles:  []SystemRole{RoleMember},
		OrgID:  "org-c",
	}
	item := Survey{
		ID:        3003,
		Type:      TypeNamed,
		CreatedBy: 7001,
	}

	if !CanExportSurveyResults(actor, item, GrantViewer, nil) {
		t.Fatal("expected survey viewer to export results")
	}

	if CanEditSurvey(actor, item, GrantViewer) {
		t.Fatal("expected survey viewer to be blocked from editing")
	}
}
