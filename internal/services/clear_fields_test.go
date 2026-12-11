package services_test

import (
	"testing"
	"world-builder/internal/db"
	"world-builder/internal/models"
	"world-builder/internal/services"
)

// These tests cover "clearing" a field on update: setting a string to ""
// or a nullable foreign key to nil. GORM's Updates(&struct) silently skips
// zero values, so these regress easily.

func TestFactionService_UpdateFaction_ClearsDescription(t *testing.T) {
	svc := services.NewFactionService(db.SetupTestDB(t))

	created, err := svc.CreateFaction(models.Faction{Name: "Iron Guild", Description: "Smiths and miners"})
	if err != nil {
		t.Fatalf("seed failed: %v", err)
	}

	created.Description = ""
	updated, err := svc.UpdateFaction(*created)
	if err != nil {
		t.Fatalf("UpdateFaction failed: %v", err)
	}
	if updated.Description != "" {
		t.Errorf("expected description to be cleared, got %q", updated.Description)
	}
}

func TestFactionService_UpdateAffiliation_ClearsFieldsAndDetachesFaction(t *testing.T) {
	svc := services.NewFactionService(db.SetupTestDB(t))

	faction := seedFaction(t, svc, "Iron Guild")
	created, err := svc.CreateAffiliation(models.Affiliation{
		Name:        "Forge Wardens",
		Description: "Guardians of the great forge",
		Type:        "Order",
		FactionID:   &faction.ID,
	})
	if err != nil {
		t.Fatalf("seed failed: %v", err)
	}

	created.Description = ""
	created.Type = ""
	created.FactionID = nil
	created.Faction = nil
	updated, err := svc.UpdateAffiliation(*created)
	if err != nil {
		t.Fatalf("UpdateAffiliation failed: %v", err)
	}
	if updated.Description != "" || updated.Type != "" {
		t.Errorf("expected description and type cleared, got %q / %q", updated.Description, updated.Type)
	}
	if updated.FactionID != nil {
		t.Errorf("expected faction to be detached, got faction_id=%d", *updated.FactionID)
	}

	// The faction itself must survive being detached.
	if _, err := svc.GetFaction(faction.ID); err != nil {
		t.Errorf("faction should still exist after detaching: %v", err)
	}
}

func TestLocationService_Update_ClearsFieldsAndRemovesParent(t *testing.T) {
	svc := services.NewLocationService(db.SetupTestDB(t))

	parent, err := svc.Create(models.Location{Name: "Middle Realm", Type: "Continent"})
	if err != nil {
		t.Fatalf("seed parent failed: %v", err)
	}
	child, err := svc.Create(models.Location{
		Name:        "Moria",
		Type:        "Underground",
		Subtype:     "Mine",
		Description: "Deep halls",
		ParentID:    &parent.ID,
	})
	if err != nil {
		t.Fatalf("seed child failed: %v", err)
	}

	// Simulate what the frontend sends: the loaded record, with fields cleared.
	loaded, err := svc.GetByID(child.ID)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	loaded.Subtype = ""
	loaded.Description = ""
	loaded.ParentID = nil
	loaded.Parent = nil

	updated, err := svc.Update(*loaded)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.Subtype != "" || updated.Description != "" {
		t.Errorf("expected subtype and description cleared, got %q / %q", updated.Subtype, updated.Description)
	}
	if updated.ParentID != nil {
		t.Errorf("expected parent removed, got parent_id=%d", *updated.ParentID)
	}

	// The former parent must be untouched and no longer list the child.
	p, err := svc.GetByID(parent.ID)
	if err != nil {
		t.Fatalf("parent lookup failed: %v", err)
	}
	if p.Name != "Middle Realm" {
		t.Errorf("parent was modified: %+v", p)
	}
	if len(p.Children) != 0 {
		t.Errorf("expected parent to have no children, got %d", len(p.Children))
	}
}

func TestLocationService_Update_DoesNotWriteThroughNestedParent(t *testing.T) {
	svc := services.NewLocationService(db.SetupTestDB(t))

	parent, _ := svc.Create(models.Location{Name: "Middle Realm", Type: "Continent"})
	child, _ := svc.Create(models.Location{Name: "Moria", Type: "Underground", ParentID: &parent.ID})

	// A stale/edited nested Parent object must not overwrite the parent row.
	loaded, _ := svc.GetByID(child.ID)
	loaded.Parent.Name = "Hijacked"
	if _, err := svc.Update(*loaded); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	p, _ := svc.GetByID(parent.ID)
	if p.Name != "Middle Realm" {
		t.Errorf("updating a child must not rename its parent, got %q", p.Name)
	}
}
