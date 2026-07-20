package storage

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

func TestGetByUserIDPageOnlyReturnsTargetUsersTweeyos(t *testing.T) {
	storage := NewTweeyoStorage()
	maskUserID := uuid.New()
	otherUserID := uuid.New()

	for i := 0; i < tweeyosPerPage+1; i++ {
		if _, err := storage.Create(fmt.Sprintf("mask-%d", i), maskUserID, i%2 == 0); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}
	if _, err := storage.Create("other-user-post", otherUserID, true); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	firstPage, err := storage.GetByUserIDPage(maskUserID, 1)
	if err != nil {
		t.Fatalf("GetByUserIDPage() error = %v", err)
	}
	if len(firstPage) != tweeyosPerPage {
		t.Fatalf("first page length = %d, want %d", len(firstPage), tweeyosPerPage)
	}

	secondPage, err := storage.GetByUserIDPage(maskUserID, 2)
	if err != nil {
		t.Fatalf("GetByUserIDPage() error = %v", err)
	}
	if len(secondPage) != 1 {
		t.Fatalf("second page length = %d, want 1", len(secondPage))
	}

	for _, tweeyo := range append(firstPage, secondPage...) {
		ownerID, err := storage.GetUserIDByTweeyoID(tweeyo.ID)
		if err != nil {
			t.Fatalf("GetUserIDByTweeyoID() error = %v", err)
		}
		if ownerID != maskUserID {
			t.Fatalf("timeline included tweeyo from user %s, want only %s", ownerID, maskUserID)
		}
	}
}
