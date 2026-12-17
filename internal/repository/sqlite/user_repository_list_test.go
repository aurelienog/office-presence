package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/repository"
)

func TestUserRepository_List(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	baseTime := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)

	users := []domain.User{
		{
			ID:           "user-3",
			Username:     "charlie",
			Email:        "charlie@example.com",
			DisplayName:  "Charlie",
			RegisteredAt: baseTime.Add(2 * time.Hour),
			UpdatedAt:    baseTime.Add(2 * time.Hour),
		},
		{
			ID:           "user-2",
			Username:     "bravo",
			Email:        "bravo@example.com",
			DisplayName:  "Bravo",
			RegisteredAt: baseTime.Add(time.Hour),
			UpdatedAt:    baseTime.Add(time.Hour),
		},
		{
			ID:           "user-1",
			Username:     "alpha",
			Email:        "alpha@example.com",
			DisplayName:  "Alpha",
			RegisteredAt: baseTime.Add(time.Hour),
			UpdatedAt:    baseTime.Add(time.Hour),
		},
	}

	for _, user := range users {
		if err := repo.Create(ctx, user); err != nil {
			t.Fatalf("failed to create user %q: %v", user.ID, err)
		}
	}

	tests := []struct {
		name          string
		filter        repository.UserFilter
		expectedIDs   []string
		expectedTotal int
	}{
		{
			name: "list all users in expected order",
			filter: repository.UserFilter{
				Limit:  10,
				Offset: 0,
			},
			expectedIDs:   []string{"user-3", "user-1", "user-2"},
			expectedTotal: 3,
		},
		{
			name: "respect limit",
			filter: repository.UserFilter{
				Limit:  2,
				Offset: 0,
			},
			expectedIDs:   []string{"user-3", "user-1"},
			expectedTotal: 3,
		},
		{
			name: "respect offset",
			filter: repository.UserFilter{
				Limit:  2,
				Offset: 1,
			},
			expectedIDs:   []string{"user-1", "user-2"},
			expectedTotal: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, total, err := repo.List(ctx, tt.filter)
			if err != nil {
				t.Fatalf("List() returned an unexpected error: %v", err)
			}

			if total != tt.expectedTotal {
				t.Errorf("expected total %d, got %d",
					tt.expectedTotal, total)
			}

			if len(got) != len(tt.expectedIDs) {
				t.Fatalf("expected %d users, got %d",
					len(tt.expectedIDs), len(got))
			}

			for i, expectedID := range tt.expectedIDs {
				if got[i].ID != expectedID {
					t.Errorf("user at index %d: expected ID %q, got %q",
						i, expectedID, got[i].ID)
				}
			}
		})
	}
}

func TestUserRepository_Count(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	// An empty database should return zero.
	total, err := repo.Count(ctx)
	if err != nil {
		t.Fatalf("Count() returned an unexpected error: %v", err)
	}

	if total != 0 {
		t.Fatalf("expected count 0, got %d", total)
	}

	// Insert two users.
	users := []domain.User{
		{
			ID:           "user-1",
			Username:     "alpha",
			Email:        "alpha@example.com",
			DisplayName:  "Alpha",
			RegisteredAt: time.Now().UTC(),
			UpdatedAt:    time.Now().UTC(),
		},
		{
			ID:           "user-2",
			Username:     "bravo",
			Email:        "bravo@example.com",
			DisplayName:  "Bravo",
			RegisteredAt: time.Now().UTC(),
			UpdatedAt:    time.Now().UTC(),
		},
	}

	for _, user := range users {
		if err := repo.Create(ctx, user); err != nil {
			t.Fatalf("failed to create user %q: %v", user.ID, err)
		}
	}

	total, err = repo.Count(ctx)
	if err != nil {
		t.Fatalf("Count() returned an unexpected error: %v", err)
	}

	if total != 2 {
		t.Errorf("expected count 2, got %d", total)
	}
}

func TestUserRepository_List_OffsetBeyondResults(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	user := domain.User{
		ID:           "user-1",
		Username:     "alpha",
		Email:        "alpha@example.com",
		DisplayName:  "Alpha",
		RegisteredAt: time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	if err := repo.Create(ctx, user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	users, total, err := repo.List(ctx, repository.UserFilter{
		Limit:  10,
		Offset: 5,
	})
	if err != nil {
		t.Fatalf("List() returned an unexpected error: %v", err)
	}

	if len(users) != 0 {
		t.Errorf("expected an empty result, got %d users", len(users))
	}

	if total != 1 {
		t.Errorf("expected total 1, got %d", total)
	}
}
