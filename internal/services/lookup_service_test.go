package services_test

import (
	"testing"
	"world-builder/internal/models"
	"world-builder/internal/services"
	"world-builder/internal/testutil"
)

func lookupModelForCategory(t *testing.T, category string) interface{} {
	t.Helper()
	switch category {
	case "gender":
		return &models.Gender{}
	case "race":
		return &models.Race{}
	case "occupation":
		return &models.Occupation{}
	case "alignment":
		return &models.Alignment{}
	case "status":
		return &models.Status{}
	default:
		t.Fatalf("unexpected lookup category %q", category)
		return nil
	}
}

func TestLookupService_CreateAndFetch_AllCategories(t *testing.T) {
	database := testutil.SetupTestDB(t)
	lookupService := services.NewLookupService(database)

	categories := []string{"gender", "race", "occupation", "alignment", "status"}

	for _, category := range categories {
		t.Run(category, func(t *testing.T) {
			label := "Sample_" + category

			created, err := lookupService.Create(category, label)
			if err != nil {
				t.Fatalf("Create(%q) failed: %v", category, err)
			}
			if created == nil {
				t.Fatalf("Create(%q) returned nil item", category)
			}
			if created.ID == 0 {
				t.Errorf("Create(%q) expected non-zero ID", category)
			}
			if created.Label != label {
				t.Errorf("Create(%q) expected label %q, got %q", category, label, created.Label)
			}

			var count int64
			model := lookupModelForCategory(t, category)
			if err := database.Model(model).Where("id = ? AND label = ?", created.ID, label).Count(&count).Error; err != nil {
				t.Fatalf("DB count failed for %q: %v", category, err)
			}
			if count != 1 {
				t.Errorf("expected 1 DB record for %q, got %d", category, count)
			}

			fetched, err := lookupService.Fetch(created.ID, category)
			if err != nil {
				t.Fatalf("Fetch(%q) failed: %v", category, err)
			}
			if fetched.Label != label {
				t.Errorf("Fetch(%q) expected label %q, got %q", category, label, fetched.Label)
			}
		})
	}
}

func TestLookupService_FetchAll_OrderedByLabel(t *testing.T) {
	database := testutil.SetupTestDB(t)
	lookupService := services.NewLookupService(database)

	empty, err := lookupService.FetchAll("race")
	if err != nil {
		t.Fatalf("FetchAll on empty DB failed: %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("expected 0 items on empty DB, got %d", len(empty))
	}

	_, err = lookupService.Create("race", "Human")
	if err != nil {
		t.Fatalf("seed Human failed: %v", err)
	}
	_, err = lookupService.Create("race", "Elf")
	if err != nil {
		t.Fatalf("seed Elf failed: %v", err)
	}

	items, err := lookupService.FetchAll("race")
	if err != nil {
		t.Fatalf("FetchAll failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Label != "Elf" || items[1].Label != "Human" {
		t.Errorf("expected items ordered [Elf, Human], got [%s, %s]", items[0].Label, items[1].Label)
	}
}

func TestLookupService_Update_Success(t *testing.T) {
	database := testutil.SetupTestDB(t)
	lookupService := services.NewLookupService(database)

	created, err := lookupService.Create("alignment", "Chaotic Neutral")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	updated, err := lookupService.Update(created.ID, "True Neutral", "alignment")
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.Label != "True Neutral" {
		t.Errorf("expected updated label 'True Neutral', got %q", updated.Label)
	}

	fetched, err := lookupService.Fetch(created.ID, "alignment")
	if err != nil {
		t.Fatalf("Fetch after Update failed: %v", err)
	}
	if fetched.Label != "True Neutral" {
		t.Errorf("expected persisted label 'True Neutral', got %q", fetched.Label)
	}
}

func TestLookupService_Delete_Success(t *testing.T) {
	database := testutil.SetupTestDB(t)
	lookupService := services.NewLookupService(database)

	created, err := lookupService.Create("status", "Active")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if err := lookupService.Delete(created.ID, "status"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if _, err := lookupService.Fetch(created.ID, "status"); err == nil {
		t.Fatal("expected error fetching deleted lookup item, got nil")
	}
}

func TestLookupService_InvalidCategory(t *testing.T) {
	database := testutil.SetupTestDB(t)
	lookupService := services.NewLookupService(database)

	if _, err := lookupService.Create("unknown", "Test"); err == nil {
		t.Error("expected error for invalid category on Create, got nil")
	}
	if _, err := lookupService.Fetch(1, "unknown"); err == nil {
		t.Error("expected error for invalid category on Fetch, got nil")
	}
	if _, err := lookupService.FetchAll("unknown"); err == nil {
		t.Error("expected error for invalid category on FetchAll, got nil")
	}
	if _, err := lookupService.Update(1, "Test", "unknown"); err == nil {
		t.Error("expected error for invalid category on Update, got nil")
	}
	if err := lookupService.Delete(1, "unknown"); err == nil {
		t.Error("expected error for invalid category on Delete, got nil")
	}
}

// --- TRAIT SERVICE TESTS ---
