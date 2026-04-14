package mysql

import (
	"context"
	"database/sql"

	"questionnaire-system/backend/internal/domain/survey"
)

type AudienceDirectory struct {
	db *sql.DB
}

func NewAudienceDirectory(db *sql.DB) survey.AudienceDirectory {
	return &AudienceDirectory{db: db}
}

func (directory *AudienceDirectory) OrgIDForUser(userID int64) string {
	row := directory.db.QueryRowContext(context.Background(), `
		select org_id
		from org_directory_memberships
		where user_id = ?
		order by is_primary desc, org_id asc
		limit 1
	`, userID)

	var orgID string
	if err := row.Scan(&orgID); err != nil {
		return ""
	}
	return orgID
}

func (directory *AudienceDirectory) UserIDsForOrg(orgID string) []int64 {
	rows, err := directory.db.QueryContext(context.Background(), `
		select user_id
		from org_directory_memberships
		where org_id = ? and is_active = true
		order by user_id asc
	`, orgID)
	if err != nil {
		return []int64{}
	}
	defer rows.Close()

	userIDs := make([]int64, 0)
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			return []int64{}
		}
		userIDs = append(userIDs, userID)
	}

	if err := rows.Err(); err != nil {
		return []int64{}
	}
	return userIDs
}

func (directory *AudienceDirectory) AllNamedUserIDs() []int64 {
	rows, err := directory.db.QueryContext(context.Background(), `
		select user_id
		from org_directory_users
		where is_active = true and allow_named_survey = true
		order by user_id asc
	`)
	if err != nil {
		return []int64{}
	}
	defer rows.Close()

	userIDs := make([]int64, 0)
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			return []int64{}
		}
		userIDs = append(userIDs, userID)
	}

	if err := rows.Err(); err != nil {
		return []int64{}
	}
	return userIDs
}
