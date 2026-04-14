package mysql

import (
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestAudienceDirectoryOrgIDForUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("expected sqlmock init to succeed, got %v", err)
	}
	defer db.Close()

	directory := NewAudienceDirectory(db)

	rows := sqlmock.NewRows([]string{"org_id"}).AddRow("org-east")
	mock.ExpectQuery(regexp.QuoteMeta(`
		select org_id
		from org_directory_memberships
		where user_id = ?
		order by is_primary desc, org_id asc
		limit 1
	`)).
		WithArgs(int64(2001)).
		WillReturnRows(rows)

	orgID := directory.OrgIDForUser(2001)
	if orgID != "org-east" {
		t.Fatalf("expected org-east, got %s", orgID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected sql expectations to be met, got %v", err)
	}
}

func TestAudienceDirectoryUserIDsForOrg(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("expected sqlmock init to succeed, got %v", err)
	}
	defer db.Close()

	directory := NewAudienceDirectory(db)

	rows := sqlmock.NewRows([]string{"user_id"}).AddRow(int64(2001)).AddRow(int64(2002))
	mock.ExpectQuery(regexp.QuoteMeta(`
		select user_id
		from org_directory_memberships
		where org_id = ? and is_active = true
		order by user_id asc
	`)).
		WithArgs("org-east").
		WillReturnRows(rows)

	userIDs := directory.UserIDsForOrg("org-east")
	if len(userIDs) != 2 || userIDs[0] != 2001 || userIDs[1] != 2002 {
		t.Fatalf("expected [2001,2002], got %+v", userIDs)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected sql expectations to be met, got %v", err)
	}
}

func TestAudienceDirectoryAllNamedUserIDs(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("expected sqlmock init to succeed, got %v", err)
	}
	defer db.Close()

	directory := NewAudienceDirectory(db)

	rows := sqlmock.NewRows([]string{"user_id"}).AddRow(int64(2001)).AddRow(int64(2003))
	mock.ExpectQuery(regexp.QuoteMeta(`
		select user_id
		from org_directory_users
		where is_active = true and allow_named_survey = true
		order by user_id asc
	`)).
		WillReturnRows(rows)

	userIDs := directory.AllNamedUserIDs()
	if len(userIDs) != 2 || userIDs[0] != 2001 || userIDs[1] != 2003 {
		t.Fatalf("expected [2001,2003], got %+v", userIDs)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected sql expectations to be met, got %v", err)
	}
}
