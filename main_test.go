package main

import "testing"

func TestAdd(t *testing.T) {
	t.Run("sets description and default todo status", func(t *testing.T) {
		store := &TaskStore{}
		desc := "Test Desc and Todo status"
		err := store.Add(desc)

		if err != nil {
			t.Fatal("should find added task:", err)
		}

		if len(store.Tasks) != 1 {
			t.Fatalf("got %d tasks, want 1", len(store.Tasks))
		}

		got := store.Tasks[0]
		if got.Description != desc {
			t.Errorf("got description %q, want %q:", got.Description, desc)
		}
		if got.Status != StatusTodo {
			t.Errorf("got status %q, want %q", got.Status, StatusTodo)
		}
	})

	t.Run("sets matching CreatedAt and UpdatedAt on creation", func(t *testing.T) {
		store := &TaskStore{}
		err := store.Add("Test CreatedAt and UpdatedAt on creation")

		if err != nil {
			t.Fatal("should find added task:", err)
		}

		got := store.Tasks[0]
		if got.CreatedAt != got.UpdatedAt {
			t.Errorf("got CreatedAt %q and UpdatedAt %q, want them equal on creation", got.CreatedAt, got.UpdatedAt)
		}
	})

	t.Run("handling empty description", func(t *testing.T) {
		store := &TaskStore{}
		err := store.Add("")

		if err != ErrEmptyDesc {
			t.Fatalf("got error %v, want %v", err, ErrEmptyDesc)
		}
		if len(store.Tasks) != 0 {
			t.Fatalf("got %d tasks, want 0", len(store.Tasks))
		}
	})

	t.Run("assign sequential IDs", func(t *testing.T) {
		store := &TaskStore{}
		if err := store.Add("First task"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if err := store.Add("Second task"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if store.Tasks[0].ID != 1 {
			t.Errorf("got first task ID %d, want 1", store.Tasks[0].ID)
		}

		if store.Tasks[1].ID != 2 {
			t.Errorf("got second task ID %d, want 2", store.Tasks[1].ID)
		}
	})
}
