package engine

import (
	"os"
	"path/filepath"
	"testing"
)

const (
	acctD = "dddddddd-0000-4000-8000-000000000000"
	org2  = "00000000-0000-4000-8000-0000000000bb"
)

func (f *fixture) orgDir(acct, o string) string {
	return filepath.Join(f.root, "Claude", "claude-code-sessions", acct, o)
}

// An org one account uses is prepared, with its sessions, for every other
// known account, so the app never reads it empty when that account first
// opens the org.
func TestOrgFolderPreparedForEveryAccount(t *testing.T) {
	f := newFixture(t, acctB)
	f.writeCard(acctA, sess1, f.clock, "cliSessionId", cli1, "title", "hello")
	f.settle()
	must(t, os.MkdirAll(f.orgDir(acctA, org2), 0o700))

	rep := f.run()
	for _, a := range []string{acctB, acctC} {
		dir := f.orgDir(a, org2)
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("%s/org2 not prepared: %v", a, err)
		}
		if info.Mode().Perm() != 0o700 {
			t.Errorf("%s/org2 mode = %v", a, info.Mode().Perm())
		}
		if _, err := os.Stat(filepath.Join(dir, "local_"+sess1+".json")); err != nil {
			t.Errorf("session not in %s/org2: %v", a, err)
		}
	}
	if _, err := os.Stat(filepath.Join(f.orgDir(acctA, org2), "local_"+sess1+".json")); err != nil {
		t.Errorf("session not in A/org2: %v", err)
	}
	// Folders we made have not been read by the app: no restart needed,
	// even in the signed-in account (B).
	if rep.Restart != 0 {
		t.Errorf("restart = %d, want 0", rep.Restart)
	}
	f.settle()
}

// A dry run reports the folders it would prepare and makes none.
func TestDryRunPreparesNoFolder(t *testing.T) {
	f := newFixture(t, acctA)
	f.writeCard(acctA, sess1, f.clock, "cliSessionId", cli1, "title", "hello")
	must(t, os.MkdirAll(f.orgDir(acctA, org2), 0o700))
	f.opts.DryRun = true
	rep := f.run()
	folders := 0
	for _, c := range rep.Changes {
		if c.Kind == "folder" {
			folders++
		}
	}
	if folders != 2 {
		t.Errorf("folder changes = %d, want 2: %v", folders, rep.Changes)
	}
	if _, err := os.Stat(f.orgDir(acctB, org2)); !os.IsNotExist(err) {
		t.Errorf("dry run created a folder: %v", err)
	}
}

// Signing in to a new account: the app makes and reads its folder before we
// can fill it, so the pass that fills it says a restart is needed, once.
func TestFirstSignInAsksForRestart(t *testing.T) {
	f := newFixture(t, acctA)
	f.writeCard(acctA, sess1, f.clock, "cliSessionId", cli1, "title", "hello")
	f.settle()

	must(t, os.MkdirAll(f.folder(acctD), 0o700))
	f.setActive(acctD)
	rep := f.run()
	if rep.Restart != 1 {
		t.Errorf("restart = %d, want 1", rep.Restart)
	}
	if f.card(acctD, sess1) == nil {
		t.Error("session not added to the new account")
	}
	if rep := f.run(); rep.Restart != 0 {
		t.Errorf("second pass restart = %d, want 0", rep.Restart)
	}
}
