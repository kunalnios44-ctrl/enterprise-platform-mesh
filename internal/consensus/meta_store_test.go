package consensus

import (
	"path/filepath"
	"testing"
)

func TestMetaStoreSurvivesReopen(t *testing.T) {
	dir := t.TempDir()

	store, err := OpenMetaStore(dir)
	if err != nil {
		t.Fatalf("OpenMetaStore failed: %v", err)
	}

	want := PersistedState{
		CurrentTerm: 7,
		VotedFor:    "node-stockholm-01",
	}
	if err := store.Save(want); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	reopened, err := OpenMetaStore(filepath.Clean(dir))
	if err != nil {
		t.Fatalf("reopen OpenMetaStore failed: %v", err)
	}

	got := reopened.State()
	if got.CurrentTerm != want.CurrentTerm || got.VotedFor != want.VotedFor {
		t.Fatalf("state mismatch after reopen: got %+v, want %+v", got, want)
	}
}
