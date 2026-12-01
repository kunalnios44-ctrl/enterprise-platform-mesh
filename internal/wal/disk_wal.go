package wal

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"sync"
)

var (
	ErrCorruptRecord = errors.New("wal: corrupt record checksum mismatch")
	ErrWALClosed     = errors.New("wal: closed")
)

const (
	headerSize    = 8                // 4 bytes length + 4 bytes CRC32
	maxRecordSize = 64 * 1024 * 1024 // 64MB max entry size
)

// DiskWAL is a thread-safe, append-only binary Write-Ahead Log with CRC32
// integrity checks and automatic torn-tail recovery.
type DiskWAL struct {
	mu     sync.Mutex
	file   *os.File
	path   string
	offset int64
	closed bool
}

// Open opens or creates a WAL file at the given path and recovers from any
// incomplete trailing writes left by a previous crash.
func Open(path string) (*DiskWAL, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("wal: mkdir failed: %w", err)
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("wal: open file failed: %w", err)
	}

	w := &DiskWAL{
		file: f,
		path: path,
	}

	// Scan existing records on startup and truncate any incomplete torn tail.
	if _, err := w.recoverAndReadAll(); err != nil {
		_ = f.Close()
		return nil, err
	}

	return w, nil
}

// Append writes a framed record to the WAL and calls fsync for durability.
func (w *DiskWAL) Append(data []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return ErrWALClosed
	}

	length := uint32(len(data))
	if length > maxRecordSize {
		return fmt.Errorf("wal: record size %d exceeds max %d", length, maxRecordSize)
	}

	checksum := crc32.ChecksumIEEE(data)

	buf := make([]byte, headerSize+len(data))
	binary.BigEndian.PutUint32(buf[0:4], length)
	binary.BigEndian.PutUint32(buf[4:8], checksum)
	copy(buf[8:], data)

	n, err := w.file.WriteAt(buf, w.offset)
	if err != nil {
		// Roll back partial write on failure.
		_ = w.file.Truncate(w.offset)
		return fmt.Errorf("wal: write failed: %w", err)
	}

	if err := w.file.Sync(); err != nil {
		return fmt.Errorf("wal: fsync failed: %w", err)
	}

	w.offset += int64(n)
	return nil
}

// ReadAll reads all valid records from the beginning of the WAL.
func (w *DiskWAL) ReadAll() ([][]byte, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return nil, ErrWALClosed
	}

	return w.recoverAndReadAll()
}

// recoverAndReadAll scans the WAL file sequentially, truncating any torn tail
// at the end while returning ErrCorruptRecord if mid-log corruption is detected.
func (w *DiskWAL) recoverAndReadAll() ([][]byte, error) {
	if _, err := w.file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("wal: seek failed: %w", err)
	}

	var records [][]byte
	var validOffset int64

	header := make([]byte, headerSize)

	for {
		_, err := io.ReadFull(w.file, header)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			if errors.Is(err, io.ErrUnexpectedEOF) {
				// Incomplete header at file tail due to crash -> truncate.
				if truncErr := w.truncateTo(validOffset); truncErr != nil {
					return nil, truncErr
				}
				break
			}
			return nil, fmt.Errorf("wal: read header failed: %w", err)
		}

		length := binary.BigEndian.Uint32(header[0:4])
		expectedCRC := binary.BigEndian.Uint32(header[4:8])

		if length > maxRecordSize {
			if truncErr := w.truncateTo(validOffset); truncErr != nil {
				return nil, truncErr
			}
			break
		}

		payload := make([]byte, length)
		_, err = io.ReadFull(w.file, payload)
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				// Incomplete payload at file tail due to crash -> truncate.
				if truncErr := w.truncateTo(validOffset); truncErr != nil {
					return nil, truncErr
				}
				break
			}
			return nil, fmt.Errorf("wal: read payload failed: %w", err)
		}

		actualCRC := crc32.ChecksumIEEE(payload)
		if actualCRC != expectedCRC {
			// If checksum fails on the very last entry, treat it as an uncompleted
			// trailing write (power loss) and truncate; otherwise report corruption.
			stat, statErr := w.file.Stat()
			if statErr == nil && validOffset+headerSize+int64(length) == stat.Size() {
				if truncErr := w.truncateTo(validOffset); truncErr != nil {
					return nil, truncErr
				}
				break
			}
			return nil, fmt.Errorf("%w at offset %d", ErrCorruptRecord, validOffset)
		}

		records = append(records, bytes.Clone(payload))
		validOffset += headerSize + int64(length)
	}

	w.offset = validOffset
	if _, err := w.file.Seek(w.offset, io.SeekStart); err != nil {
		return nil, fmt.Errorf("wal: seek to end failed: %w", err)
	}

	return records, nil
}

func (w *DiskWAL) truncateTo(offset int64) error {
	if err := w.file.Truncate(offset); err != nil {
		return fmt.Errorf("wal: truncate failed: %w", err)
	}
	if err := w.file.Sync(); err != nil {
		return fmt.Errorf("wal: sync after truncate failed: %w", err)
	}
	return nil
}

// Close flushes and closes the underlying WAL file.
func (w *DiskWAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return nil
	}
	w.closed = true
	if err := w.file.Sync(); err != nil {
		_ = w.file.Close()
		return err
	}
	return w.file.Close()
}
