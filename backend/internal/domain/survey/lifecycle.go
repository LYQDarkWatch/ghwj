package survey

import "time"

func (service *Service) Archive(id int64, actorID int64, now time.Time) (Survey, error) {
	survey, err := service.repository.GetByID(id)
	if err != nil {
		return Survey{}, err
	}

	if survey.Status != StatusClosed {
		return Survey{}, ErrArchiveRequiresClosedSurvey
	}

	survey.Status = StatusArchived
	if err := service.repository.Update(survey); err != nil {
		return Survey{}, err
	}

	service.writeAuditLog(survey.ID, actorID, AuditActionArchive, "archive survey", now)

	return survey, nil
}

func (service *Service) Delete(id int64, actorID int64, confirmed bool, now time.Time) (Survey, error) {
	if !confirmed {
		return Survey{}, ErrDeleteConfirmationRequired
	}

	survey, err := service.repository.GetByID(id)
	if err != nil {
		return Survey{}, err
	}

	survey.Status = StatusDeleted
	if err := service.repository.Update(survey); err != nil {
		return Survey{}, err
	}

	service.writeAuditLog(survey.ID, actorID, AuditActionDelete, "delete survey", now)

	return survey, nil
}
