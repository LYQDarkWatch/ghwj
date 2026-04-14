package survey

import "testing"

func TestInMemoryRepositoryCreatesAndListsSurveysByLatestID(t *testing.T) {
	repository := NewInMemoryRepository()

	first, err := repository.Create(Survey{
		Title: "第一份问卷",
		Type:  TypeAnonymous,
	})
	if err != nil {
		t.Fatalf("expected first create to succeed, got %v", err)
	}

	second, err := repository.Create(Survey{
		Title: "第二份问卷",
		Type:  TypeNamed,
	})
	if err != nil {
		t.Fatalf("expected second create to succeed, got %v", err)
	}

	items, err := repository.List()
	if err != nil {
		t.Fatalf("expected list to succeed, got %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	if items[0].ID != second.ID || items[1].ID != first.ID {
		t.Fatalf("expected latest id first order, got %+v", items)
	}
}

func TestInMemoryRepositoryUpdatesExistingSurvey(t *testing.T) {
	repository := NewInMemoryRepository()

	created, err := repository.Create(Survey{
		Title: "原始标题",
		Type:  TypeNamed,
	})
	if err != nil {
		t.Fatalf("expected create to succeed, got %v", err)
	}

	created.Title = "更新后的标题"
	created.Status = StatusPublished

	if err := repository.Update(created); err != nil {
		t.Fatalf("expected update to succeed, got %v", err)
	}

	stored, err := repository.GetByID(created.ID)
	if err != nil {
		t.Fatalf("expected get by id to succeed, got %v", err)
	}

	if stored.Title != "更新后的标题" || stored.Status != StatusPublished {
		t.Fatalf("expected updated survey to be persisted, got %+v", stored)
	}
}

func TestInMemoryRepositoryReturnsNotFoundForMissingSurvey(t *testing.T) {
	repository := NewInMemoryRepository()

	if _, err := repository.GetByID(999); err != ErrSurveyNotFound {
		t.Fatalf("expected not found error, got %v", err)
	}
}
