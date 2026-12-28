package mcdb

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

// DefaultFlushInterval returns how often pending writes reach LevelDB: BDS
// 1.26.60 flushes one batch every 5 seconds, plus a last one on stop.
func DefaultFlushInterval() time.Duration {
	return 5 * time.Second
}

// pendingValue is a buffered Put, or a Delete if deleted is set. A Put of a big value put
// together as it is read has stream set instead of data (blockentities.go).
type pendingValue struct {
	data    []byte
	stream  *streamValue
	deleted bool
}

// open reads the value as a stream, with its size.
func (v pendingValue) open() (io.ReadCloser, int64, error) {
	if v.deleted {
		return nil, 0, ErrNotFound
	}
	if v.stream != nil {
		return v.stream.open()
	}
	return io.NopCloser(bytes.NewReader(v.data)), int64(len(v.data)), nil
}

// bytes returns the value whole, reading a stream into memory.
func (v pendingValue) bytes() ([]byte, error) {
	if v.stream == nil {
		return v.data, nil
	}
	rc, _, err := v.stream.open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	return io.ReadAll(rc)
}

// writeBuffer collects writes, like BDS's pending batch, and flushes them as
// one LevelDB batch. Reads check it first, so a value is visible as soon as
// it is stored. Safe for concurrent use.
type writeBuffer struct {
	kv KV
	// flushMu lets one flush run at a time, and none while a chunk is read
	// (chunkReader holds it for reading).
	flushMu sync.RWMutex
	mu      sync.Mutex
	pending map[string]pendingValue
	// flushing holds the batch being written, still visible to reads until
	// LevelDB has it.
	flushing map[string]pendingValue
}

func newWriteBuffer(kv KV) *writeBuffer {
	return &writeBuffer{kv: kv, pending: map[string]pendingValue{}}
}

// txn is a set of writes applied to the buffer at once, so a flush never
// holds half of a chunk.
type txn struct {
	keys [][]byte
	vals []pendingValue
}

func (t *txn) Put(key, value []byte) {
	t.keys = append(t.keys, key)
	t.vals = append(t.vals, pendingValue{data: value})
}

// PutStream puts a value read as a stream when flushed.
func (t *txn) PutStream(key []byte, s *streamValue) {
	t.keys = append(t.keys, key)
	t.vals = append(t.vals, pendingValue{stream: s})
}

func (t *txn) Delete(key []byte) {
	t.keys = append(t.keys, key)
	t.vals = append(t.vals, pendingValue{deleted: true})
}

// apply adds t's writes to the next flush.
func (w *writeBuffer) apply(t *txn) {
	w.mu.Lock()
	for i, k := range t.keys {
		w.pending[string(k)] = t.vals[i]
	}
	w.mu.Unlock()
}

// get returns the value of key, buffered or on disk. A missing key gives
// ErrNotFound.
func (w *writeBuffer) get(key []byte) ([]byte, error) {
	w.mu.Lock()
	v, ok := w.pending[string(key)]
	if !ok {
		v, ok = w.flushing[string(key)]
	}
	w.mu.Unlock()
	if ok {
		if v.deleted {
			return nil, ErrNotFound
		}
		return v.bytes()
	}
	return w.kv.Get(key)
}

// buffered returns the write of key waiting in the buffer, if there is one.
func (w *writeBuffer) buffered(key []byte) (pendingValue, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	v, ok := w.pending[string(key)]
	if !ok {
		v, ok = w.flushing[string(key)]
	}
	return v, ok
}

// has reports whether key exists, buffered or on disk.
func (w *writeBuffer) has(key []byte) (bool, error) {
	_, err := w.get(key)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

// flush writes everything pending as one batch, with extra written last.
// On failure the writes stay pending for the next flush.
func (w *writeBuffer) flush(extra *txn) error {
	w.flushMu.Lock()
	defer w.flushMu.Unlock()

	w.mu.Lock()
	if extra != nil {
		for i, k := range extra.keys {
			w.pending[string(k)] = extra.vals[i]
		}
	}
	if len(w.pending) == 0 {
		w.mu.Unlock()
		return nil
	}
	w.flushing, w.pending = w.pending, map[string]pendingValue{}
	w.mu.Unlock()

	writes := make([]KVWrite, 0, len(w.flushing))
	for k, v := range w.flushing {
		wr := KVWrite{Key: []byte(k), Value: v.data, Delete: v.deleted}
		if v.stream != nil {
			wr.Stream, wr.Size = v.stream.open, v.stream.size
		}
		writes = append(writes, wr)
	}
	err := w.kv.Write(writes)

	w.mu.Lock()
	if err != nil {
		// Writes stored since the swap are newer and win.
		for k, v := range w.flushing {
			if _, ok := w.pending[k]; !ok {
				w.pending[k] = v
			}
		}
	}
	w.flushing = nil
	w.mu.Unlock()
	if err != nil {
		return fmt.Errorf("flush: %w", err)
	}
	return nil
}
