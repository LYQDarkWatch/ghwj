package server

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"

	"questionnaire-system/backend/internal/config"
	"questionnaire-system/backend/internal/domain/survey"
	"questionnaire-system/backend/internal/httpapi"
	"questionnaire-system/backend/internal/store/mysql"
)

type Server struct {
	engine *gin.Engine
	port   string
}

func New(cfg config.Config) (*Server, error) {
	if cfg.AppEnv != "production" {
		gin.SetMode(gin.DebugMode)
	}

	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())
	surveyService, err := newSurveyService(cfg)
	if err != nil {
		return nil, err
	}
	surveyHandler := httpapi.NewSurveyHandler(surveyService)
	engine.GET("/healthz", httpapi.Health)
	engine.GET("/api/v1/surveys", surveyHandler.ListSurveys)
	engine.GET("/api/v1/me/todos", surveyHandler.ListMyTodos)
	engine.GET("/api/v1/me/submissions", surveyHandler.ListMySubmissions)
	engine.GET("/api/v1/me/notifications", surveyHandler.ListMyNotifications)
	engine.POST("/api/v1/me/notifications/:notificationId/read", surveyHandler.MarkNotificationRead)
	engine.POST("/api/v1/surveys", surveyHandler.CreateSurvey)
	engine.GET("/api/v1/surveys/:id", surveyHandler.GetSurvey)
	engine.GET("/api/v1/surveys/:id/form", surveyHandler.GetSurveyForm)
	engine.PUT("/api/v1/surveys/:id", surveyHandler.UpdateSurvey)
	engine.GET("/api/v1/surveys/:id/results", surveyHandler.GetSurveyResults)
	engine.POST("/api/v1/surveys/:id/submissions", surveyHandler.SubmitSurvey)
	engine.POST("/api/v1/surveys/:id/publish", surveyHandler.PublishSurvey)
	engine.POST("/api/v1/surveys/:id/copy", surveyHandler.CopySurvey)
	engine.POST("/api/v1/surveys/:id/close", surveyHandler.CloseSurvey)

	return &Server{
		engine: engine,
		port:   cfg.AppPort,
	}, nil
}

func newSurveyService(cfg config.Config) (*survey.Service, error) {
	switch cfg.StoreDriver {
	case "", "memory":
		return survey.NewService(), nil
	case "mysql":
		db, err := mysql.Open(cfg)
		if err != nil {
			return nil, err
		}
		return survey.NewServiceWithDependencies(
			mysql.NewSurveyRepository(db),
			mysql.NewAudienceDirectory(db),
		), nil
	default:
		return nil, errors.New("unsupported store driver")
	}
}

func (s *Server) Run() error {
	return s.engine.Run(fmt.Sprintf(":%s", s.port))
}
