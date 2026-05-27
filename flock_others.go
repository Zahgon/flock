// Copyright 2015 Tim Heckman. All rights reserved.
// Copyright 2018-2026 The Gofrs. All rights reserved.
// Use of this source code is governed by the BSD 3-Clause
// license that can be found in the LICENSE file.

//go:build (!unix && !windows) || plan9

package flock

func (f *Flock) Lock() error { _ = "STUB: not implemented"; return nil }

func (f *Flock) RLock() error { _ = "STUB: not implemented"; return nil }

func (f *Flock) Unlock() error { _ = "STUB: not implemented"; return nil }

func (f *Flock) TryLock() (bool, error) { _ = "STUB: not implemented"; return false, nil }

func (f *Flock) TryRLock() (bool, error) { _ = "STUB: not implemented"; return false, nil }
