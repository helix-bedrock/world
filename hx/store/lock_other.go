//go:build !windows && !linux && !darwin && !freebsd && !netbsd && !openbsd && !dragonfly

package store

import "os"

// lockFile has no lock on systems without flock or Windows' share modes: it
// only creates the file, so Open still works there, unprotected.
func lockFile(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644) //nolint:gosec // the store's own folder
}
