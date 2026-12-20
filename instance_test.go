//go:build darwin || (linux && !android)

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xmhrnx/giode/v2/app/host"
)

func TestLaunchAfterAdministrator(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	// Simulate a previous version's private root-owned lock.
	legacy := filepath.Join(dir, "giode-com-middlelan-app.lock")
	if err := os.WriteFile(legacy, []byte("1\n"), 0000); err != nil {
		t.Fatal(err)
	}

	admin := host.LockInstance(singleInstance(0).UniqueID)
	defer admin.Release()
	if admin.Running() {
		t.Fatal("administrator launch blocked by legacy lock")
	}
	userID := singleInstance(501).UniqueID
	user := host.LockInstance(userID)
	defer user.Release()
	if user.Running() {
		t.Fatal("ordinary launch blocked by administrator lock")
	}

	// The next launch as this user must still reach the existing window.
	received := make(chan struct{}, 1)
	user.Serve(func([]string) { received <- struct{}{} })
	second := host.LockInstance(userID)
	defer second.Release()
	if !second.Running() {
		t.Fatal("duplicate monitor allowed for the same account")
	}
	if err := second.Forward(nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-received:
	case <-time.After(3 * time.Second):
		t.Fatal("launch did not reach the first instance")
	}
	if _, err := os.Stat(legacy); err != nil {
		t.Fatalf("legacy lock was disturbed: %v", err)
	}
}
