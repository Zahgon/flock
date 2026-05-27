// Copyright 2015 Tim Heckman. All rights reserved.
// Copyright 2018-2026 The Gofrs. All rights reserved.
// Use of this source code is governed by the BSD 3-Clause
// license that can be found in the LICENSE file.

// Package flock implements a thread-safe interface for file locking.
// It also includes a non-blocking TryLock() function to allow locking
// without blocking execution.
//
// Package flock is released under the BSD 3-Clause License. See the LICENSE file
// for more details.
//
// While using this library, remember that the locking behaviors are not
// guaranteed to be the same on each platform. For example, some UNIX-like
// operating systems will transparently convert a shared lock to an exclusive
// lock. If you Unlock() the flock from a location where you believe that you
// have the shared lock, you may accidentally drop the exclusive lock.
package flock

import (
	"context"
	"io/fs"
	"os"
	"sync"
	"time"
)

type Option func(f *Flock)

// SetFlag sets the flag used to create/open the file.
func SetFlag(flag int) Option { _ = "STUB: not implemented"; return *new(Option) }

// SetPermissions sets the OS permissions to set on the file.
func SetPermissions(perm fs.FileMode) Option { _ = "STUB: not implemented"; return *new(Option) }

// Flock is the struct type to handle file locking. All fields are unexported,
// with access to some of the fields provided by getter methods (Path() and Locked()).
type Flock struct {
	path string
	m    sync.RWMutex
	fh   *os.File
	l    bool
	r    bool

	// flag is the flag used to create/open the file.
	flag int
	// perm is the OS permissions to set on the file.
	perm fs.FileMode
}

// New returns a new instance of *Flock. The only parameter
// it takes is the path to the desired lockfile.
func New(path string, opts ...Option) *Flock {
	_ = "STUB: not implemented"
	// create it if it doesn't exist, and open the file read-only.
	return nil
}

// AIX cannot preform write-lock (i.e. exclusive) on a read-only file.

// NewFlock returns a new instance of *Flock. The only parameter
// it takes is the path to the desired lockfile.
//
// Deprecated: Use New instead.
func NewFlock(path string) *Flock {
	_ = "STUB: not implemented"

	// Close is equivalent to calling Unlock.
	//
	// This will release the lock and close the underlying file descriptor.
	// It will not remove the file from disk, that's up to your application.
	return nil
}

func (f *Flock) Close() error {
	_ = "STUB: not implemented"

	// Path returns the path as provided in New().
	return nil
}

func (f *Flock) Path() string {
	_ = "STUB: not implemented"

	// Locked returns the lock state (locked: true, unlocked: false).
	//
	// Warning: by the time you use the returned value, the state may have changed.
	return ""
}

func (f *Flock) Locked() bool { _ = "STUB: not implemented"; return false }

// RLocked returns the read lock state (locked: true, unlocked: false).
//
// Warning: by the time you use the returned value, the state may have changed.
func (f *Flock) RLocked() bool { _ = "STUB: not implemented"; return false }

// Stat returns the FileInfo structure describing the lock file.
// If the lock file does not exist or cannot be accessed, an error is returned.
//
// This can be used to check the modification time of the lock file,
// which is useful for detecting stale locks.
func (f *Flock) Stat() (fs.FileInfo, error) {
	_ = "STUB: not implemented"
	return *new(fs.FileInfo), nil
}

func (f *Flock) String() string {
	_ = "STUB: not implemented"

	// TryLockContext repeatedly tries to take an exclusive lock until one of the conditions is met:
	// - TryLock succeeds
	// - TryLock fails with error
	// - Context Done channel is closed.
	return ""
}

func (f *Flock) TryLockContext(ctx context.Context, retryDelay time.Duration) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// TryRLockContext repeatedly tries to take a shared lock until one of the conditions is met:
// - TryRLock succeeds
// - TryRLock fails with error
// - Context Done channel is closed.
func (f *Flock) TryRLockContext(ctx context.Context, retryDelay time.Duration) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func tryCtx(ctx context.Context, fn func() (bool, error), retryDelay time.Duration) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (f *Flock) setFh(flag int) error {
	_ = "STUB: not implemented"
	// open a new os.File instance
	return nil
}

// set the file handle on the struct

// resetFh resets file handle:
// - tries to close the file (ignore errors)
// - sets fh to nil.
func (f *Flock) resetFh() { _ = "STUB: not implemented"; return }

// ensure the file handle is closed if no lock is held.
func (f *Flock) ensureFhState() { _ = "STUB: not implemented"; return }

func (f *Flock) reset() { _ = "STUB: not implemented"; return }
