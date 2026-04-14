package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"questionnaire-system/backend/internal/domain/survey"
)

type SurveyHandler struct {
	service *survey.Service
}

type createSurveyRequest struct {
	ActorID     int64  `json:"actorId"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Questions   []struct {
		Title         string `json:"title"`
		Type          string `json:"type"`
		IsRequired    bool   `json:"isRequired"`
		TextInputMode string `json:"textInputMode"`
		TextMinLength int    `json:"textMinLength"`
		TextMaxLength int    `json:"textMaxLength"`
		Options       []struct {
			Content string `json:"content"`
		} `json:"options"`
	} `json:"questions"`
	AudienceRules []struct {
		Type         string `json:"type"`
		TargetUserID int64  `json:"targetUserId"`
		TargetOrgID  string `json:"targetOrgId"`
	} `json:"audienceRules"`
	AccessGrants []struct {
		UserID int64  `json:"userId"`
		Type   string `json:"type"`
	} `json:"accessGrants"`
}

type publishSurveyRequest struct {
	PublishedAt string `json:"publishedAt"`
}

type closeSurveyRequest struct {
	ClosedAt string `json:"closedAt"`
	Reason   string `json:"reason"`
}

type copySurveyRequest struct {
	ActorID int64 `json:"actorId"`
}

type updateSurveyRequest struct {
	ActorID            int64  `json:"actorId"`
	Title              string `json:"title"`
	Description        string `json:"description"`
	PublishAt          string `json:"publishAt"`
	DeadlineAt         string `json:"deadlineAt"`
	DeadlineReminderAt string `json:"deadlineReminderAt"`
	AudienceRules      []struct {
		Type         string `json:"type"`
		TargetUserID int64  `json:"targetUserId"`
		TargetOrgID  string `json:"targetOrgId"`
	} `json:"audienceRules"`
	AccessGrants []struct {
		UserID int64  `json:"userId"`
		Type   string `json:"type"`
	} `json:"accessGrants"`
	Questions []struct {
		Title         string `json:"title"`
		Type          string `json:"type"`
		IsRequired    bool   `json:"isRequired"`
		TextInputMode string `json:"textInputMode"`
		TextMinLength int    `json:"textMinLength"`
		TextMaxLength int    `json:"textMaxLength"`
		Options       []struct {
			Content string `json:"content"`
		} `json:"options"`
	} `json:"questions"`
}

type submitSurveyRequest struct {
	SubmitterID   int64  `json:"submitterId"`
	SubmitterName string `json:"submitterName"`
	Answers       []struct {
		QuestionTitle string `json:"questionTitle"`
		QuestionType  string `json:"questionType"`
		Value         string `json:"value"`
	} `json:"answers"`
}

func NewSurveyHandler(service *survey.Service) SurveyHandler {
	return SurveyHandler{service: service}
}

func (handler SurveyHandler) ListSurveys(c *gin.Context) {
	items := handler.service.List()
	responseItems := make([]gin.H, 0, len(items))

	for _, item := range items {
		responseItems = append(responseItems, gin.H{
			"id":         item.ID,
			"title":      item.Title,
			"type":       item.Type,
			"status":     item.Status,
			"shareToken": item.ShareToken,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"items": responseItems,
		"page": gin.H{
			"current":  1,
			"pageSize": 20,
			"total":    len(responseItems),
		},
	})
}

func (handler SurveyHandler) CreateSurvey(c *gin.Context) {
	var request createSurveyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "INVALID_REQUEST",
			"message": "request body is invalid",
		})
		return
	}

	audienceRules := make([]survey.AudienceRule, 0, len(request.AudienceRules))
	for _, rule := range request.AudienceRules {
		audienceRules = append(audienceRules, survey.AudienceRule{
			Type:         survey.AudienceType(rule.Type),
			TargetUserID: rule.TargetUserID,
			TargetOrgID:  rule.TargetOrgID,
		})
	}

	accessGrants := make([]survey.AccessGrant, 0, len(request.AccessGrants))
	for _, grant := range request.AccessGrants {
		accessGrants = append(accessGrants, survey.AccessGrant{
			UserID: grant.UserID,
			Type:   survey.AccessGrantType(grant.Type),
		})
	}

	created, err := handler.service.Create(survey.CreateSurveyInput{
		ActorID:       request.ActorID,
		Title:         request.Title,
		Description:   request.Description,
		Type:          survey.Type(request.Type),
		Questions:     parseQuestions(request.Questions),
		AudienceRules: audienceRules,
		AccessGrants:  accessGrants,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    "CREATE_SURVEY_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":         created.ID,
		"title":      created.Title,
		"type":       created.Type,
		"status":     created.Status,
		"shareToken": created.ShareToken,
	})
}

func (handler SurveyHandler) GetSurvey(c *gin.Context) {
	id, ok := parseSurveyID(c)
	if !ok {
		return
	}

	item, err := handler.service.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    "SURVEY_NOT_FOUND",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":                item.ID,
		"title":             item.Title,
		"description":       item.Description,
		"type":              item.Type,
		"status":            item.Status,
		"shareToken":        item.ShareToken,
		"createdBy":         item.CreatedBy,
		"questionCount":     len(item.Questions),
		"audienceRuleCount": len(item.AudienceRules),
		"accessGrantCount":  len(item.AccessGrants),
		"questions":         serializeQuestions(item.Questions),
		"audienceRules":     item.AudienceRules,
		"accessGrants":      item.AccessGrants,
	})
}

func (handler SurveyHandler) GetSurveyResults(c *gin.Context) {
	id, ok := parseSurveyID(c)
	if !ok {
		return
	}

	results, err := handler.service.GetResults(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    "SURVEY_NOT_FOUND",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"surveyId":       results.SurveyID,
		"surveyTitle":    results.SurveyTitle,
		"surveyType":     results.SurveyType,
		"status":         results.Status,
		"targetCount":    results.TargetCount,
		"submittedCount": results.SubmittedCount,
		"pendingCount":   results.PendingCount,
		"questionCount":  results.QuestionCount,
	})
}

func (handler SurveyHandler) GetSurveyForm(c *gin.Context) {
	id, ok := parseSurveyID(c)
	if !ok {
		return
	}

	userID, _ := strconv.ParseInt(c.Query("userId"), 10, 64)

	var form survey.Form
	var err error
	if userID > 0 {
		form, err = handler.service.GetFormForUser(id, userID)
	} else {
		form, err = handler.service.GetForm(id)
	}
	if err != nil {
		statusCode := http.StatusNotFound
		code := "SURVEY_NOT_FOUND"
		if err == survey.ErrSurveyNotPublished {
			statusCode = http.StatusBadRequest
			code = "SURVEY_NOT_AVAILABLE"
		}

		c.JSON(statusCode, gin.H{
			"code":    code,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"surveyId":    form.SurveyID,
		"title":       form.Title,
		"description": form.Description,
		"type":        form.SurveyType,
		"questions":   serializeQuestions(form.Questions),
		"existingAnswers": serializeExistingAnswers(form.ExistingAnswers),
	})
}

func (handler SurveyHandler) SubmitSurvey(c *gin.Context) {
	id, ok := parseSurveyID(c)
	if !ok {
		return
	}

	var request submitSurveyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "INVALID_REQUEST",
			"message": "request body is invalid",
		})
		return
	}

	answers := make([]survey.SubmissionAnswer, 0, len(request.Answers))
	for _, answer := range request.Answers {
		answers = append(answers, survey.SubmissionAnswer{
			QuestionTitle: answer.QuestionTitle,
			QuestionType:  survey.QuestionType(answer.QuestionType),
			Value:         answer.Value,
		})
	}

	receipt, err := handler.service.Submit(survey.SubmitInput{
		SurveyID:      id,
		SubmitterID:   request.SubmitterID,
		SubmitterName: request.SubmitterName,
		Answers:       answers,
	})
	if err != nil {
		statusCode := http.StatusInternalServerError
		code := "SUBMIT_SURVEY_FAILED"
		if err == survey.ErrSurveyNotFound {
			statusCode = http.StatusNotFound
			code = "SURVEY_NOT_FOUND"
		} else if err == survey.ErrSurveyNotPublished {
			statusCode = http.StatusBadRequest
			code = "SURVEY_NOT_AVAILABLE"
		}

		c.JSON(statusCode, gin.H{
			"code":    code,
			"message": err.Error(),
		})
		return
	}

	answerItems := make([]gin.H, 0, len(receipt.Answers))
	for _, answer := range receipt.Answers {
		answerItems = append(answerItems, gin.H{
			"questionTitle": answer.QuestionTitle,
			"value":         answer.Value,
		})
	}

	c.JSON(http.StatusCreated, gin.H{
		"submissionId": receipt.SubmissionID,
		"surveyId":     receipt.SurveyID,
		"surveyTitle":  receipt.SurveyTitle,
		"status":       receipt.Status,
		"submittedAt":  receipt.SubmittedAt.Format(time.RFC3339),
		"answers":      answerItems,
	})
}

func (handler SurveyHandler) ListMyTodos(c *gin.Context) {
	userID, ok := parseUserID(c)
	if !ok {
		return
	}

	items, err := handler.service.ListTodos(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    "LOAD_TODOS_FAILED",
			"message": err.Error(),
		})
		return
	}

	responseItems := make([]gin.H, 0, len(items))
	for _, item := range items {
		responseItems = append(responseItems, gin.H{
			"surveyId":    item.SurveyID,
			"surveyTitle": item.SurveyTitle,
			"surveyType":  item.SurveyType,
			"status":      item.Status,
		})
	}

	c.JSON(http.StatusOK, gin.H{"items": responseItems})
}

func (handler SurveyHandler) ListMySubmissions(c *gin.Context) {
	userID, ok := parseUserID(c)
	if !ok {
		return
	}

	items, err := handler.service.ListMySubmissions(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    "LOAD_SUBMISSIONS_FAILED",
			"message": err.Error(),
		})
		return
	}

	responseItems := make([]gin.H, 0, len(items))
	for _, item := range items {
		responseItems = append(responseItems, gin.H{
			"surveyId":    item.SurveyID,
			"surveyTitle": item.SurveyTitle,
			"surveyType":  item.SurveyType,
			"status":      item.Status,
		})
	}

	c.JSON(http.StatusOK, gin.H{"items": responseItems})
}

func (handler SurveyHandler) ListMyNotifications(c *gin.Context) {
	userID, ok := parseUserID(c)
	if !ok {
		return
	}

	items, err := handler.service.ListNotifications(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    "LOAD_NOTIFICATIONS_FAILED",
			"message": err.Error(),
		})
		return
	}

	responseItems := make([]gin.H, 0, len(items))
	for _, item := range items {
		responseItems = append(responseItems, gin.H{
			"id":       item.ID,
			"surveyId": item.SurveyID,
			"type":     item.Type,
			"title":    item.Title,
			"content":  item.Content,
			"isRead":   item.IsRead,
		})
	}

	c.JSON(http.StatusOK, gin.H{"items": responseItems})
}

func (handler SurveyHandler) MarkNotificationRead(c *gin.Context) {
	userID, ok := parseUserID(c)
	if !ok {
		return
	}

	notificationID, err := strconv.ParseInt(c.Param("notificationId"), 10, 64)
	if err != nil || notificationID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "INVALID_NOTIFICATION_ID",
			"message": "notification id is invalid",
		})
		return
	}

	if err := handler.service.MarkNotificationRead(userID, notificationID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    "NOTIFICATION_NOT_FOUND",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":     notificationID,
		"isRead": true,
	})
}

func (handler SurveyHandler) UpdateSurvey(c *gin.Context) {
	id, ok := parseSurveyID(c)
	if !ok {
		return
	}

	var request updateSurveyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "INVALID_REQUEST",
			"message": "request body is invalid",
		})
		return
	}

	item, err := handler.service.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    "SURVEY_NOT_FOUND",
			"message": err.Error(),
		})
		return
	}

	hasTimeUpdate := request.PublishAt != "" || request.DeadlineAt != "" || request.DeadlineReminderAt != ""
	if hasTimeUpdate && item.Status == survey.StatusPublished {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "TIME_CONFIG_LOCKED",
			"message": "time configuration cannot be edited after publish",
		})
		return
	}

	if hasTimeUpdate {
		timeConfig, err := parseTimeConfig(request)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    "INVALID_TIME_CONFIG",
				"message": err.Error(),
			})
			return
		}

		if err := handler.service.UpdateTimeConfig(id, timeConfig); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    "UPDATE_SURVEY_FAILED",
				"message": err.Error(),
			})
			return
		}
	}

	audienceRules := make([]survey.AudienceRule, 0, len(request.AudienceRules))
	for _, rule := range request.AudienceRules {
		audienceRules = append(audienceRules, survey.AudienceRule{
			Type:         survey.AudienceType(rule.Type),
			TargetUserID: rule.TargetUserID,
			TargetOrgID:  rule.TargetOrgID,
		})
	}

	accessGrants := make([]survey.AccessGrant, 0, len(request.AccessGrants))
	for _, grant := range request.AccessGrants {
		accessGrants = append(accessGrants, survey.AccessGrant{
			UserID: grant.UserID,
			Type:   survey.AccessGrantType(grant.Type),
		})
	}

	if request.Questions != nil {
		if err := handler.service.ReplaceQuestions(id, parseQuestions(request.Questions)); err != nil {
			if err == survey.ErrStructuralEditAfterPublish {
				c.JSON(http.StatusBadRequest, gin.H{
					"code":    "STRUCTURE_LOCKED",
					"message": err.Error(),
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    "UPDATE_SURVEY_FAILED",
				"message": err.Error(),
			})
			return
		}
	}

	updated, err := handler.service.UpdateMetadata(survey.UpdateMetadataInput{
		SurveyID:      id,
		ActorID:       request.ActorID,
		Title:         request.Title,
		Description:   request.Description,
		AudienceRules: audienceRules,
		AccessGrants:  accessGrants,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    "UPDATE_SURVEY_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":                updated.ID,
		"title":             updated.Title,
		"description":       updated.Description,
		"status":            updated.Status,
		"audienceRuleCount": len(updated.AudienceRules),
		"accessGrantCount":  len(updated.AccessGrants),
	})
}

func (handler SurveyHandler) PublishSurvey(c *gin.Context) {
	id, ok := parseSurveyID(c)
	if !ok {
		return
	}

	var request publishSurveyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "INVALID_REQUEST",
			"message": "request body is invalid",
		})
		return
	}

	publishedAt, err := time.Parse(time.RFC3339, request.PublishedAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "INVALID_PUBLISH_TIME",
			"message": "publishedAt must be RFC3339",
		})
		return
	}

	item, err := handler.service.Publish(id, publishedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    "PUBLISH_SURVEY_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":          item.ID,
		"status":      item.Status,
		"publishedAt": item.PublishAt,
	})
}

func (handler SurveyHandler) CopySurvey(c *gin.Context) {
	id, ok := parseSurveyID(c)
	if !ok {
		return
	}

	var request copySurveyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "INVALID_REQUEST",
			"message": "request body is invalid",
		})
		return
	}

	item, err := handler.service.Copy(id, request.ActorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    "COPY_SURVEY_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":         item.ID,
		"title":      item.Title,
		"status":     item.Status,
		"shareToken": item.ShareToken,
	})
}

func (handler SurveyHandler) CloseSurvey(c *gin.Context) {
	id, ok := parseSurveyID(c)
	if !ok {
		return
	}

	var request closeSurveyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "INVALID_REQUEST",
			"message": "request body is invalid",
		})
		return
	}

	closedAt, err := time.Parse(time.RFC3339, request.ClosedAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "INVALID_CLOSE_TIME",
			"message": "closedAt must be RFC3339",
		})
		return
	}

	item, err := handler.service.Close(id, closedAt, request.Reason)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    "CLOSE_SURVEY_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":          item.ID,
		"status":      item.Status,
		"closedAt":    item.ClosedAt,
		"closeReason": item.ClosedReason,
	})
}

func parseSurveyID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "INVALID_SURVEY_ID",
			"message": "survey id is invalid",
		})
		return 0, false
	}

	return id, true
}

func parseUserID(c *gin.Context) (int64, bool) {
	userID, err := strconv.ParseInt(c.Query("userId"), 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "INVALID_USER_ID",
			"message": "userId query is invalid",
		})
		return 0, false
	}

	return userID, true
}

func parseQuestions(requestQuestions []struct {
	Title         string `json:"title"`
	Type          string `json:"type"`
	IsRequired    bool   `json:"isRequired"`
	TextInputMode string `json:"textInputMode"`
	TextMinLength int    `json:"textMinLength"`
	TextMaxLength int    `json:"textMaxLength"`
	Options       []struct {
		Content string `json:"content"`
	} `json:"options"`
}) []survey.Question {
	questions := make([]survey.Question, 0, len(requestQuestions))
	for _, question := range requestQuestions {
		options := make([]survey.Option, 0, len(question.Options))
		for _, option := range question.Options {
			options = append(options, survey.Option{
				Content: option.Content,
			})
		}

		questions = append(questions, survey.Question{
			Title:         question.Title,
			Type:          survey.QuestionType(question.Type),
			IsRequired:    question.IsRequired,
			TextInputMode: question.TextInputMode,
			TextMinLength: question.TextMinLength,
			TextMaxLength: question.TextMaxLength,
			Options:       options,
		})
	}

	return questions
}

func serializeQuestions(questions []survey.Question) []gin.H {
	response := make([]gin.H, 0, len(questions))
	for _, question := range questions {
		options := make([]gin.H, 0, len(question.Options))
		for _, option := range question.Options {
			options = append(options, gin.H{
				"id":      option.ID,
				"content": option.Content,
			})
		}

		response = append(response, gin.H{
			"id":            question.ID,
			"title":         question.Title,
			"type":          question.Type,
			"isRequired":    question.IsRequired,
			"textInputMode": question.TextInputMode,
			"textMinLength": question.TextMinLength,
			"textMaxLength": question.TextMaxLength,
			"options":       options,
		})
	}

	return response
}

func serializeExistingAnswers(answers []survey.SubmissionAnswer) []gin.H {
	response := make([]gin.H, 0, len(answers))
	for _, answer := range answers {
		response = append(response, gin.H{
			"questionTitle": answer.QuestionTitle,
			"value":         answer.Value,
		})
	}

	return response
}

func parseTimeConfig(request updateSurveyRequest) (survey.TimeConfig, error) {
	var config survey.TimeConfig

	if request.PublishAt != "" {
		parsed, err := time.Parse(time.RFC3339, request.PublishAt)
		if err != nil {
			return survey.TimeConfig{}, err
		}
		config.PublishAt = &parsed
	}

	if request.DeadlineAt != "" {
		parsed, err := time.Parse(time.RFC3339, request.DeadlineAt)
		if err != nil {
			return survey.TimeConfig{}, err
		}
		config.DeadlineAt = &parsed
	}

	if request.DeadlineReminderAt != "" {
		parsed, err := time.Parse(time.RFC3339, request.DeadlineReminderAt)
		if err != nil {
			return survey.TimeConfig{}, err
		}
		config.DeadlineReminderAt = &parsed
	}

	return config, nil
}
