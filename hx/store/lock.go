package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// LockFile is the file in a store's folder that a writing store holds locked
// while it is open. The name starts with a dot so backups and copies of the
// world folder leave it out.
const LockFile = ".lock"

// ErrLocked is returned by Open when another store, in this process or another
// one, already has the folder open for writing: two servers on one world would
// overwrite each other's checkpoints and leave the world unreadable.
var ErrLocked = errors.New("store: the world is already open in another process (is another server still running?)")

// dirLock is a held lock on a store's folder; Close releases it. The operating
// system releases it too when the process ends, even when it is killed, so a
// crash never leaves a world locked.
type dirLock struct {
	f *os.File
}

// lockDir takes the exclusive lock on dir, or returns ErrLocked when another
// store holds it.
func lockDir(dir string) (*dirLock, error) {
	path := filepath.Join(dir, LockFile)
	f, err := lockFile(path)
	if err != nil {
		if errors.Is(err, errLockHeld) {
			return nil, fmt.Errorf("%w: %s", ErrLocked, dir)
		}
		return nil, fmt.Errorf("store: lock %s: %w", path, err)
	}
	return &dirLock{f: f}, nil
}

// errLockHeld is what lockFile returns when the lock is held elsewhere.
var errLockHeld = errors.New("lock held")

// Close releases the lock. It is safe on a nil lock.
func (l *dirLock) Close() error {
	if l == nil || l.f == nil {
		return nil
	}
	err := l.f.Close()
	l.f = nil
	return err
}
