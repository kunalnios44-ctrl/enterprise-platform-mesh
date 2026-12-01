package wal

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestOpenAppendAndReadAllSurviveReopen(t *testing.T) {
	walPath := filepath.Join(t.TempDir(), "state.wal")

	w, err := Open(walPath)
	if err != nil {
		t.Fatalf("initial Open failed: %v", err)
	}

	r1 := []byte("epoch=1:leader=node-a")
	r2 := []byte("epoch=2:leader=node-b")

	if err := w.Append(r1); err != nil {
		t.Fatalf("Append 1 failed: %v", err)
	}
	if err := w.Append(r2); err != nil {
		t.Fatalf("Append 2 failed: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	reopened, err := Open(walPath)
	if err != nil {
		t.Fatalf("reopen failed: %v", err)
	}
	defer reopened.Close()

	records, err := reopened.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll failed: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("expected 2 recovered records, got %d", len(records))
	}
	if !bytes.Equal(records[0], r1) {
		t.Fatalf("record 0 mismatch: got %q, want %q", records[0], r1)
	}
	if !bytes.Equal(records[1], r2) {
		t.Fatalf("record 1 mismatch: got %q, want %q", records[1], r2)
	}

	r3 := []byte("epoch=2:quorum=ok")
	if err := reopened.Append(r3); err != nil {
		t.Fatalf("Append after reopen failed: %v", err)
	}

	recordsAfter, err := reopened.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll after append failed: %v", err)
	}
	if len(recordsAfter) != 3 || !bytes.Equal(recordsAfter[2], r3) {
		t.Fatalf("expected 3 records with third matching %q, got %d", r3, len(recordsAfter))
	}
}

func TestRecoverTruncatesTornTailAndAppendsCleanly(t *testing.T) {
	walPath := filepath.Join(t.TempDir(), "torn.wal")

	w, err := Open(walPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	first := []byte("committed-before-crash")
	if err := w.Append(first); err != nil {
		t.Fatalf("Append 1 failed: %v", err)
	}
	if err := w.Append([]byte("partial-write-target")); err != nil {
		t.Fatalf("Append 2 failed: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	info, err := os.Stat(walPath)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if info.Size() < 12 {
		t.Fatalf("unexpected WAL file size %d", info.Size())
	}

	// Simulate torn tail left by sudden crash
	if err := os.Truncate(walPath, info.Size()-5); err != nil {
		t.Fatalf("Truncate failed: %v", err)
	}

	recoveredWAL, err := Open(walPath)
	if err != nil {
		t.Fatalf("Open after torn tail failed: %v", err)
	}
	defer recoveredWAL.Close()

	records, err := recoveredWAL.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll after torn tail failed: %v", err)
	}
	if len(records) != 1 || !bytes.Equal(records[0], first) {
		t.Fatalf("expected only first valid record after torn-tail truncation, got %q", records)
	}

	after := []byte("after-recovery")
	if err := recoveredWAL.Append(after); err != nil {
		t.Fatalf("Append after torn-tail recovery failed: %v", err)
	}

	finalRecords, err := recoveredWAL.ReadAll()
	if err != nil {
		t.Fatalf("final ReadAll failed: %v", err)
	}
	if len(finalRecords) != 2 || !bytes.Equal(finalRecords[1], after) {
		t.Fatalf("expected 2 records after recovery append, got %d", len(finalRecords))
	}
}

func TestConcurrentAppends(t *testing.T) {
	walPath := filepath.Join(t.TempDir(), "concurrent.wal")

	w, err := Open(walPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer w.Close()

	const workers = 8
	var wg sync.WaitGroup
	errs := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if err := w.Append([]byte{byte('a' + id)}); err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatalf("concurrent Append error: %v", err)
	}

	records, err := w.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll failed: %v", err)
	}
	if len(records) != workers {
		t.Fatalf("expected %d records after concurrent appends, got %d", workers, len(records))
	}
}
