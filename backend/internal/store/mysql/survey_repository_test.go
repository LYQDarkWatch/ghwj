package mysql

import (
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"questionnaire-system/backend/internal/domain/survey"
)

func TestSurveyRepositoryCreatePersistsSurvey(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("expected sqlmock init to succeed, got %v", err)
	}
	defer db.Close()

	repository := NewSurveyRepository(db)
	mock.ExpectExec(regexp.QuoteMeta(`
		insert into surveys (
			title, description, survey_type, status, publish_at, deadline_at,
			deadline_reminder_at, closed_at, closed_reason, share_token,
			allow_named_resubmit, created_by
		) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)).
		WithArgs(
			"员工满意度调查",
			"匿名收集",
			survey.TypeAnonymous,
			survey.StatusDraft,
			nil,
			nil,
			nil,
			nil,
			"",
			"share-token",
			false,
			int64(1001),
		).
		WillReturnResult(sqlmock.NewResult(11, 1))

	created, err := repository.Create(survey.Survey{
		Title:        "员工满意度调查",
		Description:  "匿名收集",
		Type:         survey.TypeAnonymous,
		Status:       survey.StatusDraft,
		ShareToken:   "share-token",
		ClosedReason: "",
		CreatedBy:    1001,
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}

	if created.ID != 11 {
		t.Fatalf("expected inserted id 11, got %d", created.ID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected all sql expectations to be met, got %v", err)
	}
}

func TestSurveyRepositoryUpdatePersistsSurveyByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("expected sqlmock init to succeed, got %v", err)
	}
	defer db.Close()

	repository := NewSurveyRepository(db)
	mock.ExpectExec(regexp.QuoteMeta(`
		update surveys
		set title = ?, description = ?, survey_type = ?, status = ?, publish_at = ?,
			deadline_at = ?, deadline_reminder_at = ?, closed_at = ?, closed_reason = ?,
			share_token = ?, allow_named_resubmit = ?, created_by = ?
		where id = ?
	`)).
		WithArgs(
			"更新后的标题",
			"说明",
			survey.TypeNamed,
			survey.StatusPublished,
			nil,
			nil,
			nil,
			nil,
			"",
			"share-token",
			true,
			int64(1002),
			int64(12),
		).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repository.Update(survey.Survey{
		ID:                 12,
		Title:              "更新后的标题",
		Description:        "说明",
		Type:               survey.TypeNamed,
		Status:             survey.StatusPublished,
		ShareToken:         "share-token",
		AllowNamedResubmit: true,
		ClosedReason:       "",
		CreatedBy:          1002,
	})
	if err != nil {
		t.Fatalf("expected update to succeed, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected all sql expectations to be met, got %v", err)
	}
}

func TestSurveyRepositoryGetByIDReturnsSurvey(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("expected sqlmock init to succeed, got %v", err)
	}
	defer db.Close()

	repository := NewSurveyRepository(db)
	rows := sqlmock.NewRows([]string{
		"id", "title", "description", "survey_type", "status", "share_token", "allow_named_resubmit", "created_by",
	}).AddRow(13, "培训反馈", "实名问卷", "named", "draft", "token-13", true, 1003)

	mock.ExpectQuery(regexp.QuoteMeta(`
		select id, title, description, survey_type, status, share_token, allow_named_resubmit, created_by
		from surveys
		where id = ?
	`)).
		WithArgs(int64(13)).
		WillReturnRows(rows)

	item, err := repository.GetByID(13)
	if err != nil {
		t.Fatalf("expected get by id to succeed, got %v", err)
	}

	if item.Title != "培训反馈" || item.Type != survey.TypeNamed {
		t.Fatalf("expected stored survey back, got %+v", item)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected all sql expectations to be met, got %v", err)
	}
}
