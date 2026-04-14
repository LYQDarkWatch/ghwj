package mysql

import (
	"context"
	"database/sql"

	"questionnaire-system/backend/internal/domain/survey"
)

type SurveyRepository struct {
	db *sql.DB
}

func NewSurveyRepository(db *sql.DB) *SurveyRepository {
	return &SurveyRepository{db: db}
}

func (repository *SurveyRepository) Create(item survey.Survey) (survey.Survey, error) {
	result, err := repository.db.ExecContext(context.Background(), `
		insert into surveys (
			title, description, survey_type, status, publish_at, deadline_at,
			deadline_reminder_at, closed_at, closed_reason, share_token,
			allow_named_resubmit, created_by
		) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		item.Title,
		item.Description,
		item.Type,
		item.Status,
		item.PublishAt,
		item.DeadlineAt,
		item.ReminderAt,
		item.ClosedAt,
		item.ClosedReason,
		item.ShareToken,
		item.AllowNamedResubmit,
		item.CreatedBy,
	)
	if err != nil {
		return survey.Survey{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return survey.Survey{}, err
	}

	item.ID = id
	return item, nil
}

func (repository *SurveyRepository) Update(item survey.Survey) error {
	result, err := repository.db.ExecContext(context.Background(), `
		update surveys
		set title = ?, description = ?, survey_type = ?, status = ?, publish_at = ?,
			deadline_at = ?, deadline_reminder_at = ?, closed_at = ?, closed_reason = ?,
			share_token = ?, allow_named_resubmit = ?, created_by = ?
		where id = ?
	`,
		item.Title,
		item.Description,
		item.Type,
		item.Status,
		item.PublishAt,
		item.DeadlineAt,
		item.ReminderAt,
		item.ClosedAt,
		item.ClosedReason,
		item.ShareToken,
		item.AllowNamedResubmit,
		item.CreatedBy,
		item.ID,
	)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return survey.ErrSurveyNotFound
	}

	return nil
}

func (repository *SurveyRepository) GetByID(id int64) (survey.Survey, error) {
	row := repository.db.QueryRowContext(context.Background(), `
		select id, title, description, survey_type, status, share_token, allow_named_resubmit, created_by
		from surveys
		where id = ?
	`, id)

	var item survey.Survey
	if err := row.Scan(
		&item.ID,
		&item.Title,
		&item.Description,
		&item.Type,
		&item.Status,
		&item.ShareToken,
		&item.AllowNamedResubmit,
		&item.CreatedBy,
	); err != nil {
		if err == sql.ErrNoRows {
			return survey.Survey{}, survey.ErrSurveyNotFound
		}
		return survey.Survey{}, err
	}

	return item, nil
}

func (repository *SurveyRepository) List() ([]survey.Survey, error) {
	rows, err := repository.db.QueryContext(context.Background(), `
		select id, title, description, survey_type, status, share_token, allow_named_resubmit, created_by
		from surveys
		order by id desc
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]survey.Survey, 0)
	for rows.Next() {
		var item survey.Survey
		if err := rows.Scan(
			&item.ID,
			&item.Title,
			&item.Description,
			&item.Type,
			&item.Status,
			&item.ShareToken,
			&item.AllowNamedResubmit,
			&item.CreatedBy,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
