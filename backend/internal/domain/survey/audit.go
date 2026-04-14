package survey

import "time"

func (service *Service) ListAuditLogs(surveyID int64, actor Actor) ([]AuditLog, error) {
	item, err := service.repository.GetByID(surveyID)
	if err != nil {
		return nil, err
	}

	if !CanViewAuditLog(actor, item) {
		return nil, ErrUnauthorized
	}

	logs := make([]AuditLog, 0)
	for _, log := range service.auditLogs {
		if log.SurveyID == surveyID {
			logs = append(logs, log)
		}
	}

	return logs, nil
}

func (service *Service) writeAuditLog(surveyID int64, actorUserID int64, actionType AuditAction, actionSummary string, createdAt time.Time) {
	service.auditLogs = append(service.auditLogs, AuditLog{
		ID:            service.nextAuditLogID,
		SurveyID:      surveyID,
		ActorUserID:   actorUserID,
		ActionType:    actionType,
		ActionSummary: actionSummary,
		CreatedAt:     createdAt,
	})
	service.nextAuditLogID++
}
