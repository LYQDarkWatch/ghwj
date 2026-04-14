package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"questionnaire-system/backend/internal/config"
)

func TestHealthzRoute(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	app.engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

func TestCreateAndListSurveyRoutes(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId":     1001,
		"title":       "员工满意度调查",
		"description": "匿名问卷",
		"type":        "anonymous",
		"questions": []map[string]any{
			{
				"title": "你对办公环境满意吗？",
				"type":  "single",
			},
		},
	}

	payload, err := json.Marshal(createBody)
	if err != nil {
		t.Fatalf("expected create payload to marshal, got %v", err)
	}

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()

	app.engine.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected create status 201, got %d", createRec.Code)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys", nil)
	listRec := httptest.NewRecorder()

	app.engine.ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("expected list status 200, got %d", listRec.Code)
	}

	var response struct {
		Items []struct {
			Title      string `json:"title"`
			ShareToken string `json:"shareToken"`
		} `json:"items"`
		Page struct {
			Total int `json:"total"`
		} `json:"page"`
	}

	if err := json.Unmarshal(listRec.Body.Bytes(), &response); err != nil {
		t.Fatalf("expected list response to unmarshal, got %v", err)
	}

	if response.Page.Total != 1 {
		t.Fatalf("expected total to be 1, got %d", response.Page.Total)
	}

	if len(response.Items) != 1 || response.Items[0].Title != "员工满意度调查" {
		t.Fatalf("expected created survey in list, got %+v", response.Items)
	}

	if response.Items[0].ShareToken == "" {
		t.Fatal("expected created survey to expose share token in list response")
	}
}

func TestNewReturnsErrorForUnsupportedStoreDriver(t *testing.T) {
	_, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "unsupported"})
	if err == nil {
		t.Fatal("expected unsupported store driver to return an error")
	}
}

func TestPublishCopyAndCloseSurveyRoutes(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId":     1001,
		"title":       "Lifecycle Survey",
		"description": "Route test",
		"type":        "named",
		"questions": []map[string]any{
			{
				"title": "Question 1",
				"type":  "single",
			},
		},
	}

	payload, err := json.Marshal(createBody)
	if err != nil {
		t.Fatalf("expected create payload to marshal, got %v", err)
	}

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected create status 201, got %d", createRec.Code)
	}

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-13T16:00:00+08:00"}`)))
	publishReq.Header.Set("Content-Type", "application/json")
	publishRec := httptest.NewRecorder()
	app.engine.ServeHTTP(publishRec, publishReq)

	if publishRec.Code != http.StatusOK {
		t.Fatalf("expected publish status 200, got %d", publishRec.Code)
	}

	copyReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/copy", bytes.NewReader([]byte(`{"actorId":1001}`)))
	copyReq.Header.Set("Content-Type", "application/json")
	copyRec := httptest.NewRecorder()
	app.engine.ServeHTTP(copyRec, copyReq)

	if copyRec.Code != http.StatusCreated {
		t.Fatalf("expected copy status 201, got %d", copyRec.Code)
	}

	closeReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/close", bytes.NewReader([]byte(`{"closedAt":"2026-04-13T18:00:00+08:00"}`)))
	closeReq.Header.Set("Content-Type", "application/json")
	closeRec := httptest.NewRecorder()
	app.engine.ServeHTTP(closeRec, closeReq)

	if closeRec.Code != http.StatusOK {
		t.Fatalf("expected close status 200, got %d", closeRec.Code)
	}
}

func TestGetSurveyDetailAndResultsRoutes(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId":     1001,
		"title":       "Detail Survey",
		"description": "Detail route test",
		"type":        "anonymous",
		"questions": []map[string]any{
			{
				"title": "Question 1",
				"type":  "single",
			},
		},
	}

	payload, err := json.Marshal(createBody)
	if err != nil {
		t.Fatalf("expected create payload to marshal, got %v", err)
	}

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected create status 201, got %d", createRec.Code)
	}

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	detailReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID), nil)
	detailRec := httptest.NewRecorder()
	app.engine.ServeHTTP(detailRec, detailReq)

	if detailRec.Code != http.StatusOK {
		t.Fatalf("expected detail status 200, got %d", detailRec.Code)
	}

	resultsReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/results", nil)
	resultsRec := httptest.NewRecorder()
	app.engine.ServeHTTP(resultsRec, resultsReq)

	if resultsRec.Code != http.StatusOK {
		t.Fatalf("expected results status 200, got %d", resultsRec.Code)
	}

	var detailResponse struct {
		Title         string `json:"title"`
		QuestionCount int    `json:"questionCount"`
	}
	if err := json.Unmarshal(detailRec.Body.Bytes(), &detailResponse); err != nil {
		t.Fatalf("expected detail response to unmarshal, got %v", err)
	}
	if detailResponse.Title != "Detail Survey" || detailResponse.QuestionCount != 1 {
		t.Fatalf("expected detail payload, got %+v", detailResponse)
	}

	var resultsResponse struct {
		SurveyTitle    string `json:"surveyTitle"`
		SubmittedCount int    `json:"submittedCount"`
	}
	if err := json.Unmarshal(resultsRec.Body.Bytes(), &resultsResponse); err != nil {
		t.Fatalf("expected results response to unmarshal, got %v", err)
	}
	if resultsResponse.SurveyTitle != "Detail Survey" || resultsResponse.SubmittedCount != 0 {
		t.Fatalf("expected results payload, got %+v", resultsResponse)
	}
}

func TestExportSurveyResultsRoute(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId":     1001,
		"title":       "Export Route Survey",
		"description": "Export route test",
		"type":        "named",
		"questions": []map[string]any{
			{"title": "Question 1", "type": "single"},
		},
		"audienceRules": []map[string]any{
			{"type": "named_user", "targetUserId": 2001},
		},
	}
	payload, err := json.Marshal(createBody)
	if err != nil {
		t.Fatalf("expected create payload to marshal, got %v", err)
	}

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-14T10:00:00+08:00"}`)))
	publishReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), publishReq)

	submitReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/submissions", bytes.NewReader([]byte(`{
		"submitterId":2001,
		"submitterName":"Demo User",
		"answers":[{"questionTitle":"Question 1","questionType":"single","value":"A"}]
	}`)))
	submitReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), submitReq)

	exportReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/results/export", nil)
	exportRec := httptest.NewRecorder()
	app.engine.ServeHTTP(exportRec, exportReq)

	if exportRec.Code != http.StatusOK {
		t.Fatalf("expected export status 200, got %d", exportRec.Code)
	}
	if !strings.Contains(exportRec.Header().Get("Content-Type"), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet") {
		t.Fatalf("expected export content type xlsx, got %s", exportRec.Header().Get("Content-Type"))
	}
	if !strings.Contains(exportRec.Header().Get("Content-Disposition"), ".xlsx") {
		t.Fatalf("expected export filename with xlsx, got %s", exportRec.Header().Get("Content-Disposition"))
	}
	if exportRec.Body.Len() == 0 {
		t.Fatal("expected export body to have workbook bytes")
	}
}

func TestCreateNamedSurveyWithAudienceAndAccessGrants(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId":     1001,
		"title":       "Named Survey",
		"description": "Audience and grants",
		"type":        "named",
		"questions": []map[string]any{
			{
				"title": "Question 1",
				"type":  "single",
			},
		},
		"audienceRules": []map[string]any{
			{"type": "all_named_users"},
			{"type": "named_user", "targetUserId": 2001},
			{"type": "named_org", "targetOrgId": "org-east"},
		},
		"accessGrants": []map[string]any{
			{"userId": 3001, "type": "collaborator"},
			{"userId": 3002, "type": "viewer"},
		},
	}

	payload, err := json.Marshal(createBody)
	if err != nil {
		t.Fatalf("expected create payload to marshal, got %v", err)
	}

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected create status 201, got %d", createRec.Code)
	}

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	detailReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID), nil)
	detailRec := httptest.NewRecorder()
	app.engine.ServeHTTP(detailRec, detailReq)

	if detailRec.Code != http.StatusOK {
		t.Fatalf("expected detail status 200, got %d", detailRec.Code)
	}

	var detailResponse struct {
		AudienceRuleCount int `json:"audienceRuleCount"`
		AccessGrantCount  int `json:"accessGrantCount"`
	}
	if err := json.Unmarshal(detailRec.Body.Bytes(), &detailResponse); err != nil {
		t.Fatalf("expected detail response to unmarshal, got %v", err)
	}

	if detailResponse.AudienceRuleCount != 3 || detailResponse.AccessGrantCount != 2 {
		t.Fatalf("expected audience/access counts to persist, got %+v", detailResponse)
	}
}

func TestUpdateSurveyRouteAllowsMetadataUpdateAfterPublishButBlocksTimeConfig(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId":     1001,
		"title":       "Editable Survey",
		"description": "Before publish",
		"type":        "named",
		"questions": []map[string]any{
			{
				"title": "Question 1",
				"type":  "single",
			},
		},
	}

	payload, err := json.Marshal(createBody)
	if err != nil {
		t.Fatalf("expected create payload to marshal, got %v", err)
	}

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-14T10:00:00+08:00"}`)))
	publishReq.Header.Set("Content-Type", "application/json")
	publishRec := httptest.NewRecorder()
	app.engine.ServeHTTP(publishRec, publishReq)

	if publishRec.Code != http.StatusOK {
		t.Fatalf("expected publish status 200, got %d", publishRec.Code)
	}

	updateReq := httptest.NewRequest(http.MethodPut, "/api/v1/surveys/"+int64ToString(created.ID), bytes.NewReader([]byte(`{
		"actorId":1001,
		"title":"Editable Survey Updated",
		"description":"Metadata only",
		"accessGrants":[{"userId":3002,"type":"viewer"}]
	}`)))
	updateReq.Header.Set("Content-Type", "application/json")
	updateRec := httptest.NewRecorder()
	app.engine.ServeHTTP(updateRec, updateReq)

	if updateRec.Code != http.StatusOK {
		t.Fatalf("expected metadata update status 200, got %d", updateRec.Code)
	}

	badUpdateReq := httptest.NewRequest(http.MethodPut, "/api/v1/surveys/"+int64ToString(created.ID), bytes.NewReader([]byte(`{
		"actorId":1001,
		"title":"Editable Survey Updated",
		"deadlineAt":"2026-04-20T18:00:00+08:00"
	}`)))
	badUpdateReq.Header.Set("Content-Type", "application/json")
	badUpdateRec := httptest.NewRecorder()
	app.engine.ServeHTTP(badUpdateRec, badUpdateReq)

	if badUpdateRec.Code != http.StatusBadRequest {
		t.Fatalf("expected time-config update to be blocked with 400, got %d", badUpdateRec.Code)
	}
}

func TestCreateSurveyRoutePersistsStructuredQuestions(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId":     1001,
		"title":       "Structured Survey",
		"description": "Question schema test",
		"type":        "named",
		"questions": []map[string]any{
			{
				"title":      "How clear was the training?",
				"type":       "single",
				"isRequired": true,
				"options": []map[string]any{
					{"content": "Clear"},
					{"content": "Unclear"},
				},
			},
			{
				"title":         "What should change next?",
				"type":          "text",
				"textInputMode": "multi_line",
				"textMinLength": 10,
				"textMaxLength": 200,
			},
		},
	}

	payload, err := json.Marshal(createBody)
	if err != nil {
		t.Fatalf("expected create payload to marshal, got %v", err)
	}

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected create status 201, got %d", createRec.Code)
	}

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	detailReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID), nil)
	detailRec := httptest.NewRecorder()
	app.engine.ServeHTTP(detailRec, detailReq)

	if detailRec.Code != http.StatusOK {
		t.Fatalf("expected detail status 200, got %d", detailRec.Code)
	}

	var detailResponse struct {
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
	if err := json.Unmarshal(detailRec.Body.Bytes(), &detailResponse); err != nil {
		t.Fatalf("expected detail response to unmarshal, got %v", err)
	}

	if len(detailResponse.Questions) != 2 {
		t.Fatalf("expected 2 questions, got %+v", detailResponse.Questions)
	}

	if len(detailResponse.Questions[0].Options) != 2 || !detailResponse.Questions[0].IsRequired {
		t.Fatalf("expected first question options and required flag, got %+v", detailResponse.Questions[0])
	}

	if detailResponse.Questions[1].TextInputMode != "multi_line" ||
		detailResponse.Questions[1].TextMinLength != 10 ||
		detailResponse.Questions[1].TextMaxLength != 200 {
		t.Fatalf("expected text question constraints, got %+v", detailResponse.Questions[1])
	}
}

func TestGetSurveyFormAndSubmitRoutes(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId":     1001,
		"title":       "Answer Flow Survey",
		"description": "Fill and submit",
		"type":        "anonymous",
		"questions": []map[string]any{
			{
				"title":      "How clear was the page?",
				"type":       "single",
				"isRequired": true,
				"options": []map[string]any{
					{"content": "Clear"},
					{"content": "Needs work"},
				},
			},
			{
				"title":         "What should improve next?",
				"type":          "text",
				"textInputMode": "multi_line",
				"textMinLength": 5,
				"textMaxLength": 200,
			},
		},
	}

	payload, err := json.Marshal(createBody)
	if err != nil {
		t.Fatalf("expected create payload to marshal, got %v", err)
	}

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-14T10:00:00+08:00"}`)))
	publishReq.Header.Set("Content-Type", "application/json")
	publishRec := httptest.NewRecorder()
	app.engine.ServeHTTP(publishRec, publishReq)

	formReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/form", nil)
	formRec := httptest.NewRecorder()
	app.engine.ServeHTTP(formRec, formReq)

	if formRec.Code != http.StatusOK {
		t.Fatalf("expected form status 200, got %d", formRec.Code)
	}

	var formResponse struct {
		SurveyID  int64 `json:"surveyId"`
		Questions []struct {
			Title string `json:"title"`
			Type  string `json:"type"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(formRec.Body.Bytes(), &formResponse); err != nil {
		t.Fatalf("expected form response to unmarshal, got %v", err)
	}

	if formResponse.SurveyID != created.ID || len(formResponse.Questions) != 2 {
		t.Fatalf("expected form payload, got %+v", formResponse)
	}

	submitReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/submissions", bytes.NewReader([]byte(`{
		"submitterId":0,
		"submitterName":"Anonymous",
		"answers":[
			{"questionTitle":"How clear was the page?","questionType":"single","value":"Clear"},
			{"questionTitle":"What should improve next?","questionType":"text","value":"More examples"}
		]
	}`)))
	submitReq.Header.Set("Content-Type", "application/json")
	submitRec := httptest.NewRecorder()
	app.engine.ServeHTTP(submitRec, submitReq)

	if submitRec.Code != http.StatusCreated {
		t.Fatalf("expected submit status 201, got %d", submitRec.Code)
	}

	var submitResponse struct {
		SurveyID int64  `json:"surveyId"`
		Status   string `json:"status"`
	}
	if err := json.Unmarshal(submitRec.Body.Bytes(), &submitResponse); err != nil {
		t.Fatalf("expected submit response to unmarshal, got %v", err)
	}

	if submitResponse.SurveyID != created.ID || submitResponse.Status != "submitted" {
		t.Fatalf("expected submission receipt, got %+v", submitResponse)
	}
}

func TestMeTodosAndSubmissionsRoutes(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createPending := map[string]any{
		"actorId":     1001,
		"title":       "Pending Named Survey",
		"description": "Todo route",
		"type":        "named",
		"questions":   []map[string]any{{"title": "Question 1", "type": "single"}},
		"audienceRules": []map[string]any{
			{"type": "named_user", "targetUserId": 2001},
		},
	}
	pendingPayload, _ := json.Marshal(createPending)
	pendingReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(pendingPayload))
	pendingReq.Header.Set("Content-Type", "application/json")
	pendingRec := httptest.NewRecorder()
	app.engine.ServeHTTP(pendingRec, pendingReq)

	var pendingCreated struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(pendingRec.Body.Bytes(), &pendingCreated); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}
	pendingPublishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(pendingCreated.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-14T10:00:00+08:00"}`)))
	pendingPublishReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), pendingPublishReq)

	createSubmitted := map[string]any{
		"actorId":     1001,
		"title":       "Submitted Named Survey",
		"description": "Submission route",
		"type":        "named",
		"questions":   []map[string]any{{"title": "Question 2", "type": "text"}},
		"audienceRules": []map[string]any{
			{"type": "all_named_users"},
		},
	}
	submittedPayload, _ := json.Marshal(createSubmitted)
	submittedReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(submittedPayload))
	submittedReq.Header.Set("Content-Type", "application/json")
	submittedRec := httptest.NewRecorder()
	app.engine.ServeHTTP(submittedRec, submittedReq)

	var submittedCreated struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(submittedRec.Body.Bytes(), &submittedCreated); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}
	submittedPublishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(submittedCreated.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-14T10:00:00+08:00"}`)))
	submittedPublishReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), submittedPublishReq)
	submitReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(submittedCreated.ID)+"/submissions", bytes.NewReader([]byte(`{
		"submitterId":2001,
		"submitterName":"Demo User",
		"answers":[{"questionTitle":"Question 2","questionType":"text","value":"done"}]
	}`)))
	submitReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), submitReq)

	todosReq := httptest.NewRequest(http.MethodGet, "/api/v1/me/todos?userId=2001", nil)
	todosRec := httptest.NewRecorder()
	app.engine.ServeHTTP(todosRec, todosReq)
	if todosRec.Code != http.StatusOK {
		t.Fatalf("expected todos status 200, got %d", todosRec.Code)
	}

	var todosResponse struct {
		Items []struct {
			SurveyTitle string `json:"surveyTitle"`
		} `json:"items"`
	}
	if err := json.Unmarshal(todosRec.Body.Bytes(), &todosResponse); err != nil {
		t.Fatalf("expected todos response to unmarshal, got %v", err)
	}
	if len(todosResponse.Items) != 1 || todosResponse.Items[0].SurveyTitle != "Pending Named Survey" {
		t.Fatalf("expected pending todo item, got %+v", todosResponse.Items)
	}

	submissionsReq := httptest.NewRequest(http.MethodGet, "/api/v1/me/submissions?userId=2001", nil)
	submissionsRec := httptest.NewRecorder()
	app.engine.ServeHTTP(submissionsRec, submissionsReq)
	if submissionsRec.Code != http.StatusOK {
		t.Fatalf("expected submissions status 200, got %d", submissionsRec.Code)
	}

	var submissionsResponse struct {
		Items []struct {
			SurveyTitle string `json:"surveyTitle"`
			Status      string `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(submissionsRec.Body.Bytes(), &submissionsResponse); err != nil {
		t.Fatalf("expected submissions response to unmarshal, got %v", err)
	}
	if len(submissionsResponse.Items) != 2 {
		t.Fatalf("expected 2 personal records, got %+v", submissionsResponse.Items)
	}
}

func TestGetNamedSurveyFormRefillsLatestSubmission(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId":     1001,
		"title":       "Refill Named Survey",
		"description": "Refill test",
		"type":        "named",
		"questions": []map[string]any{
			{"title": "Question 1", "type": "single"},
			{"title": "Question 2", "type": "text"},
		},
		"audienceRules": []map[string]any{
			{"type": "named_user", "targetUserId": 2001},
		},
	}
	payload, _ := json.Marshal(createBody)
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-14T10:00:00+08:00"}`)))
	publishReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), publishReq)

	submitReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/submissions", bytes.NewReader([]byte(`{
		"submitterId":2001,
		"submitterName":"Demo User",
		"answers":[
			{"questionTitle":"Question 1","questionType":"single","value":"A"},
			{"questionTitle":"Question 2","questionType":"text","value":"first"}
		]
	}`)))
	submitReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), submitReq)

	formReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/form?userId=2001", nil)
	formRec := httptest.NewRecorder()
	app.engine.ServeHTTP(formRec, formReq)

	if formRec.Code != http.StatusOK {
		t.Fatalf("expected form status 200, got %d", formRec.Code)
	}

	var formResponse struct {
		ExistingAnswers []struct {
			QuestionTitle string `json:"questionTitle"`
			Value         string `json:"value"`
		} `json:"existingAnswers"`
	}
	if err := json.Unmarshal(formRec.Body.Bytes(), &formResponse); err != nil {
		t.Fatalf("expected form response to unmarshal, got %v", err)
	}
	if len(formResponse.ExistingAnswers) != 2 || formResponse.ExistingAnswers[0].Value != "A" {
		t.Fatalf("expected refill answers, got %+v", formResponse.ExistingAnswers)
	}
}

func TestGetSurveyResultSubmissions(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId": 1001,
		"title":   "Submission Detail Survey",
		"type":    "named",
		"questions": []map[string]any{
			{"title": "Question 1", "type": "single"},
			{"title": "Question 2", "type": "text"},
		},
		"audienceRules": []map[string]any{
			{"type": "named_user", "targetUserId": 2001},
		},
	}
	payload, _ := json.Marshal(createBody)
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-14T10:00:00+08:00"}`)))
	publishReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), publishReq)

	submitReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/submissions", bytes.NewReader([]byte(`{
		"submitterId":2001,
		"submitterName":"Demo User",
		"answers":[
			{"questionTitle":"Question 1","questionType":"single","value":"A"},
			{"questionTitle":"Question 2","questionType":"text","value":"first"}
		]
	}`)))
	submitReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), submitReq)

	resultsReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/submissions", nil)
	resultsRec := httptest.NewRecorder()
	app.engine.ServeHTTP(resultsRec, resultsReq)

	if resultsRec.Code != http.StatusOK {
		t.Fatalf("expected result submissions status 200, got %d", resultsRec.Code)
	}

	var response struct {
		Items []struct {
			SubmissionID  int64 `json:"submissionId"`
			SubmitterID   int64 `json:"submitterId"`
			SubmitterName string `json:"submitterName"`
			Answers       []struct {
				QuestionTitle string `json:"questionTitle"`
				Value         string `json:"value"`
			} `json:"answers"`
		} `json:"items"`
	}
	if err := json.Unmarshal(resultsRec.Body.Bytes(), &response); err != nil {
		t.Fatalf("expected result submissions response to unmarshal, got %v", err)
	}
	if len(response.Items) != 1 || response.Items[0].SubmitterName != "Demo User" {
		t.Fatalf("expected one returned submission, got %+v", response.Items)
	}
	if len(response.Items[0].Answers) != 2 || response.Items[0].Answers[1].Value != "first" {
		t.Fatalf("expected answers to be serialized, got %+v", response.Items[0].Answers)
	}
}

func TestGetSurveyQuestionSummaries(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId": 1001,
		"title":   "Question Summary Route Survey",
		"type":    "anonymous",
		"questions": []map[string]any{
			{"title": "Question 1", "type": "single", "options": []map[string]any{{"content": "A"}, {"content": "B"}}},
			{"title": "Question 2", "type": "text"},
		},
	}
	payload, _ := json.Marshal(createBody)
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-14T10:00:00+08:00"}`)))
	publishReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), publishReq)

	submitReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/submissions", bytes.NewReader([]byte(`{
		"submitterName":"Anonymous",
		"answers":[
			{"questionTitle":"Question 1","questionType":"single","value":"A"},
			{"questionTitle":"Question 2","questionType":"text","value":"first"}
		]
	}`)))
	submitReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), submitReq)

	statsReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/question-stats", nil)
	statsRec := httptest.NewRecorder()
	app.engine.ServeHTTP(statsRec, statsReq)

	if statsRec.Code != http.StatusOK {
		t.Fatalf("expected question stats status 200, got %d", statsRec.Code)
	}

	var response struct {
		Items []struct {
			QuestionTitle string `json:"questionTitle"`
			ResponseCount int    `json:"responseCount"`
			OptionCounts  []struct {
				Option string `json:"option"`
				Count  int    `json:"count"`
			} `json:"optionCounts"`
		} `json:"items"`
	}
	if err := json.Unmarshal(statsRec.Body.Bytes(), &response); err != nil {
		t.Fatalf("expected question stats response to unmarshal, got %v", err)
	}
	if len(response.Items) != 2 || response.Items[0].QuestionTitle != "Question 1" {
		t.Fatalf("expected question stats items, got %+v", response.Items)
	}
	if response.Items[0].OptionCounts[0].Count != 1 {
		t.Fatalf("expected option count to be serialized, got %+v", response.Items[0].OptionCounts)
	}
}

func TestGetSurveyAudienceProgress(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId": 1001,
		"title":   "Audience Progress Route Survey",
		"type":    "named",
		"questions": []map[string]any{
			{"title": "Question 1", "type": "single"},
		},
		"audienceRules": []map[string]any{
			{"type": "named_user", "targetUserId": 2001},
			{"type": "named_org", "targetOrgId": "org-south"},
		},
	}
	payload, _ := json.Marshal(createBody)
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-14T10:00:00+08:00"}`)))
	publishReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), publishReq)

	submitReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/submissions", bytes.NewReader([]byte(`{
		"submitterId":2001,
		"submitterName":"Demo User",
		"answers":[{"questionTitle":"Question 1","questionType":"single","value":"A"}]
	}`)))
	submitReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), submitReq)

	progressReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/audience-progress", nil)
	progressRec := httptest.NewRecorder()
	app.engine.ServeHTTP(progressRec, progressReq)

	if progressRec.Code != http.StatusOK {
		t.Fatalf("expected audience progress status 200, got %d", progressRec.Code)
	}

	var response struct {
		Items []struct {
			UserID    int64  `json:"userId"`
			OrgID     string `json:"orgId"`
			Submitted bool   `json:"submitted"`
		} `json:"items"`
	}
	if err := json.Unmarshal(progressRec.Body.Bytes(), &response); err != nil {
		t.Fatalf("expected audience progress response to unmarshal, got %v", err)
	}
	if len(response.Items) != 2 || !response.Items[0].Submitted {
		t.Fatalf("expected audience progress items, got %+v", response.Items)
	}
}

func TestGetSurveyResultsScopesDepartmentLeaderAndBlocksAnonymous(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId": 1001,
		"title":   "Scoped Result Route Survey",
		"type":    "named",
		"questions": []map[string]any{
			{"title": "Question 1", "type": "single"},
		},
		"audienceRules": []map[string]any{
			{"type": "named_org", "targetOrgId": "org-east"},
			{"type": "named_org", "targetOrgId": "org-south"},
		},
	}
	payload, _ := json.Marshal(createBody)
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	var created struct{ ID int64 `json:"id"` }
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-14T10:00:00+08:00"}`)))
	publishReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), publishReq)

	submitEastReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/submissions", bytes.NewReader([]byte(`{
		"submitterId":2001,
		"submitterName":"East User",
		"answers":[{"questionTitle":"Question 1","questionType":"single","value":"A"}]
	}`)))
	submitEastReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), submitEastReq)

	submitSouthReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/submissions", bytes.NewReader([]byte(`{
		"submitterId":2002,
		"submitterName":"South User",
		"answers":[{"questionTitle":"Question 1","questionType":"single","value":"B"}]
	}`)))
	submitSouthReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), submitSouthReq)

	scopedReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/results?userId=4001&role=department_leader&orgId=org-east", nil)
	scopedRec := httptest.NewRecorder()
	app.engine.ServeHTTP(scopedRec, scopedReq)

	if scopedRec.Code != http.StatusOK {
		t.Fatalf("expected scoped results status 200, got %d", scopedRec.Code)
	}

	var scoped struct {
		TargetCount    int `json:"targetCount"`
		SubmittedCount int `json:"submittedCount"`
		PendingCount   int `json:"pendingCount"`
	}
	if err := json.Unmarshal(scopedRec.Body.Bytes(), &scoped); err != nil {
		t.Fatalf("expected scoped results response to unmarshal, got %v", err)
	}
	if scoped.TargetCount != 1 || scoped.SubmittedCount != 1 || scoped.PendingCount != 0 {
		t.Fatalf("expected leader-scoped result counts, got %+v", scoped)
	}

	anonymousBody := map[string]any{
		"actorId": 1001,
		"title":   "Anonymous Blocked Survey",
		"type":    "anonymous",
		"questions": []map[string]any{
			{"title": "Question 1", "type": "single"},
		},
	}
	anonymousPayload, _ := json.Marshal(anonymousBody)
	anonymousCreateReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(anonymousPayload))
	anonymousCreateReq.Header.Set("Content-Type", "application/json")
	anonymousCreateRec := httptest.NewRecorder()
	app.engine.ServeHTTP(anonymousCreateRec, anonymousCreateReq)

	var anonymousCreated struct{ ID int64 `json:"id"` }
	if err := json.Unmarshal(anonymousCreateRec.Body.Bytes(), &anonymousCreated); err != nil {
		t.Fatalf("expected anonymous create response to unmarshal, got %v", err)
	}

	anonymousPublishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(anonymousCreated.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-14T10:00:00+08:00"}`)))
	anonymousPublishReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), anonymousPublishReq)

	blockedReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(anonymousCreated.ID)+"/results?userId=4001&role=department_leader&orgId=org-east", nil)
	blockedRec := httptest.NewRecorder()
	app.engine.ServeHTTP(blockedRec, blockedReq)

	if blockedRec.Code != http.StatusForbidden {
		t.Fatalf("expected anonymous leader results status 403, got %d", blockedRec.Code)
	}
}

func TestMyNotificationsRoutes(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId":     1001,
		"title":       "Notification Survey",
		"description": "Notification route test",
		"type":        "named",
		"questions":   []map[string]any{{"title": "Question 1", "type": "single"}},
		"audienceRules": []map[string]any{
			{"type": "named_user", "targetUserId": 2001},
		},
	}
	payload, _ := json.Marshal(createBody)
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-14T12:00:00+08:00"}`)))
	publishReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), publishReq)

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/me/notifications?userId=2001", nil)
	listRec := httptest.NewRecorder()
	app.engine.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected notifications status 200, got %d", listRec.Code)
	}

	var listResponse struct {
		Items []struct {
			ID     int64  `json:"id"`
			Type   string `json:"type"`
			IsRead bool   `json:"isRead"`
		} `json:"items"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResponse); err != nil {
		t.Fatalf("expected notifications response to unmarshal, got %v", err)
	}
	if len(listResponse.Items) != 1 || listResponse.Items[0].Type != "new_survey" || listResponse.Items[0].IsRead {
		t.Fatalf("expected unread notification, got %+v", listResponse.Items)
	}

	readReq := httptest.NewRequest(http.MethodPost, "/api/v1/me/notifications/"+int64ToString(listResponse.Items[0].ID)+"/read?userId=2001", nil)
	readRec := httptest.NewRecorder()
	app.engine.ServeHTTP(readRec, readReq)
	if readRec.Code != http.StatusOK {
		t.Fatalf("expected read status 200, got %d", readRec.Code)
	}
}

func TestSurveyLifecycleRoutesAndFormErrorCodes(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId":     1001,
		"title":       "Lifecycle Error Survey",
		"description": "Error-state route test",
		"type":        "named",
		"questions":   []map[string]any{{"title": "Question 1", "type": "single"}},
		"audienceRules": []map[string]any{
			{"type": "named_user", "targetUserId": 2001},
		},
	}
	payload, _ := json.Marshal(createBody)
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-15T10:00:00+08:00"}`)))
	publishReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), publishReq)

	formWithoutLoginReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/form", nil)
	formWithoutLoginRec := httptest.NewRecorder()
	app.engine.ServeHTTP(formWithoutLoginRec, formWithoutLoginReq)
	if formWithoutLoginRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected login-required status 401, got %d", formWithoutLoginRec.Code)
	}
	if !strings.Contains(formWithoutLoginRec.Body.String(), `"code":"LOGIN_REQUIRED"`) {
		t.Fatalf("expected login-required code, got %s", formWithoutLoginRec.Body.String())
	}

	formRemovedReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/form?userId=3001", nil)
	formRemovedRec := httptest.NewRecorder()
	app.engine.ServeHTTP(formRemovedRec, formRemovedReq)
	if formRemovedRec.Code != http.StatusForbidden {
		t.Fatalf("expected removed-from-audience status 403, got %d", formRemovedRec.Code)
	}
	if !strings.Contains(formRemovedRec.Body.String(), `"code":"REMOVED_FROM_AUDIENCE"`) {
		t.Fatalf("expected removed-from-audience code, got %s", formRemovedRec.Body.String())
	}

	closeReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/close", bytes.NewReader([]byte(`{"closedAt":"2026-04-15T12:00:00+08:00","reason":"manual_close"}`)))
	closeReq.Header.Set("Content-Type", "application/json")
	closeRec := httptest.NewRecorder()
	app.engine.ServeHTTP(closeRec, closeReq)
	if closeRec.Code != http.StatusOK {
		t.Fatalf("expected close status 200, got %d", closeRec.Code)
	}

	formClosedReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/form?userId=2001", nil)
	formClosedRec := httptest.NewRecorder()
	app.engine.ServeHTTP(formClosedRec, formClosedReq)
	if formClosedRec.Code != http.StatusGone {
		t.Fatalf("expected closed status 410, got %d", formClosedRec.Code)
	}
	if !strings.Contains(formClosedRec.Body.String(), `"code":"SURVEY_CLOSED"`) {
		t.Fatalf("expected survey-closed code, got %s", formClosedRec.Body.String())
	}

	archiveReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/archive", bytes.NewReader([]byte(`{"actorId":1001,"archivedAt":"2026-04-15T13:00:00+08:00"}`)))
	archiveReq.Header.Set("Content-Type", "application/json")
	archiveRec := httptest.NewRecorder()
	app.engine.ServeHTTP(archiveRec, archiveReq)
	if archiveRec.Code != http.StatusOK {
		t.Fatalf("expected archive status 200, got %d", archiveRec.Code)
	}

	formArchivedReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/form?userId=2001", nil)
	formArchivedRec := httptest.NewRecorder()
	app.engine.ServeHTTP(formArchivedRec, formArchivedReq)
	if formArchivedRec.Code != http.StatusGone {
		t.Fatalf("expected archived status 410, got %d", formArchivedRec.Code)
	}
	if !strings.Contains(formArchivedRec.Body.String(), `"code":"SURVEY_ARCHIVED"`) {
		t.Fatalf("expected survey-archived code, got %s", formArchivedRec.Body.String())
	}

	deleteWithoutConfirmReq := httptest.NewRequest(http.MethodDelete, "/api/v1/surveys/"+int64ToString(created.ID), bytes.NewReader([]byte(`{"actorId":1001,"confirmed":false}`)))
	deleteWithoutConfirmReq.Header.Set("Content-Type", "application/json")
	deleteWithoutConfirmRec := httptest.NewRecorder()
	app.engine.ServeHTTP(deleteWithoutConfirmRec, deleteWithoutConfirmReq)
	if deleteWithoutConfirmRec.Code != http.StatusBadRequest {
		t.Fatalf("expected delete-without-confirm status 400, got %d", deleteWithoutConfirmRec.Code)
	}
	if !strings.Contains(deleteWithoutConfirmRec.Body.String(), `"code":"DELETE_CONFIRMATION_REQUIRED"`) {
		t.Fatalf("expected delete confirmation code, got %s", deleteWithoutConfirmRec.Body.String())
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/api/v1/surveys/"+int64ToString(created.ID), bytes.NewReader([]byte(`{"actorId":1001,"confirmed":true,"deletedAt":"2026-04-15T14:00:00+08:00"}`)))
	deleteReq.Header.Set("Content-Type", "application/json")
	deleteRec := httptest.NewRecorder()
	app.engine.ServeHTTP(deleteRec, deleteReq)
	if deleteRec.Code != http.StatusOK {
		t.Fatalf("expected delete status 200, got %d", deleteRec.Code)
	}

	formDeletedReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/form?userId=2001", nil)
	formDeletedRec := httptest.NewRecorder()
	app.engine.ServeHTTP(formDeletedRec, formDeletedReq)
	if formDeletedRec.Code != http.StatusGone {
		t.Fatalf("expected deleted status 410, got %d", formDeletedRec.Code)
	}
	if !strings.Contains(formDeletedRec.Body.String(), `"code":"SURVEY_DELETED"`) {
		t.Fatalf("expected survey-deleted code, got %s", formDeletedRec.Body.String())
	}
}

func TestSurveyAuditLogRouteRespectsVisibility(t *testing.T) {
	app, err := New(config.Config{AppEnv: "test", AppPort: "8080", StoreDriver: "memory"})
	if err != nil {
		t.Fatalf("expected no bootstrap error, got %v", err)
	}

	createBody := map[string]any{
		"actorId":     1001,
		"title":       "Audit Route Survey",
		"description": "Audit route test",
		"type":        "named",
		"questions":   []map[string]any{{"title": "Question 1", "type": "single"}},
		"audienceRules": []map[string]any{
			{"type": "named_user", "targetUserId": 2001},
		},
		"accessGrants": []map[string]any{
			{"userId": 3001, "type": "collaborator"},
		},
	}
	payload, _ := json.Marshal(createBody)
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	app.engine.ServeHTTP(createRec, createReq)

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected create response to unmarshal, got %v", err)
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/v1/surveys/"+int64ToString(created.ID)+"/publish", bytes.NewReader([]byte(`{"publishedAt":"2026-04-15T10:00:00+08:00"}`)))
	publishReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), publishReq)

	updateReq := httptest.NewRequest(http.MethodPut, "/api/v1/surveys/"+int64ToString(created.ID), bytes.NewReader([]byte(`{
		"actorId":1001,
		"title":"Audit Route Survey Updated",
		"description":"Audit route test updated",
		"audienceRules":[{"type":"named_user","targetUserId":2001},{"type":"named_org","targetOrgId":"org-east"}],
		"accessGrants":[{"userId":3001,"type":"collaborator"}]
	}`)))
	updateReq.Header.Set("Content-Type", "application/json")
	app.engine.ServeHTTP(httptest.NewRecorder(), updateReq)

	creatorReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/audit-logs?userId=1001", nil)
	creatorRec := httptest.NewRecorder()
	app.engine.ServeHTTP(creatorRec, creatorReq)
	if creatorRec.Code != http.StatusOK {
		t.Fatalf("expected creator audit log status 200, got %d", creatorRec.Code)
	}

	var creatorResponse struct {
		Items []struct {
			ActionType string `json:"actionType"`
		} `json:"items"`
	}
	if err := json.Unmarshal(creatorRec.Body.Bytes(), &creatorResponse); err != nil {
		t.Fatalf("expected creator response to unmarshal, got %v", err)
	}
	if len(creatorResponse.Items) < 3 {
		t.Fatalf("expected publish/edit/audience logs, got %+v", creatorResponse.Items)
	}

	collaboratorReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/audit-logs?userId=3001", nil)
	collaboratorRec := httptest.NewRecorder()
	app.engine.ServeHTTP(collaboratorRec, collaboratorReq)
	if collaboratorRec.Code != http.StatusOK {
		t.Fatalf("expected collaborator audit log status 200, got %d", collaboratorRec.Code)
	}

	outsiderReq := httptest.NewRequest(http.MethodGet, "/api/v1/surveys/"+int64ToString(created.ID)+"/audit-logs?userId=4001", nil)
	outsiderRec := httptest.NewRecorder()
	app.engine.ServeHTTP(outsiderRec, outsiderReq)
	if outsiderRec.Code != http.StatusForbidden {
		t.Fatalf("expected outsider audit log status 403, got %d", outsiderRec.Code)
	}
	if !strings.Contains(outsiderRec.Body.String(), `"code":"NO_ACCESS"`) {
		t.Fatalf("expected outsider no-access code, got %s", outsiderRec.Body.String())
	}
}

func int64ToString(value int64) string {
	return strconv.FormatInt(value, 10)
}
