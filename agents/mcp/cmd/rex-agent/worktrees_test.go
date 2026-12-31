package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mockRex(t *testing.T, c *client) {
	writeFile(t, c.rex, `#!/bin/sh
echo "$*" >> "$HOME/log"
case "$1" in
 ls) echo "$SESSIONS";;
 new) echo session:one;;
 run) exit 0;;
 *) exit 1;;
esac
`)
	t.Setenv("SESSIONS", `{"sessions":[]}`)
}

func TestHomeReuse(t *testing.T) {
	c := testClient(t)
	mockRex(t, c)
	c.http.Transport = transport(func(r *http.Request) string { return "{}" })
	id, err := c.create(c.state, c.home, "claude", "home")
	must(t, err)
	if id != "session:one" {
		t.Fatal(id)
	}
	t.Setenv("SESSIONS", `{"sessions":[{"session_id":"session:one","label":"renamed"}]}`)
	id, err = c.create(c.state, c.home, "codex", "home")
	must(t, err)
	log := readFile(t, filepath.Join(c.home, "log"))
	if id != "session:one" || strings.Count(log, "new home") != 1 || !strings.Contains(log, c.self+" claude home\n") || !strings.Contains(log, c.self+" inbox\n") {
		t.Fatal(log)
	}
}

func TestManagedSessionAndCleanup(t *testing.T) {
	c := testClient(t)
	mockRex(t, c)
	root := testRepo(t, c)
	remote := filepath.Join(c.home, "upstream")
	_, err := git(root, "clone", "-q", root, remote)
	must(t, err)
	_, err = git(root, "remote", "add", "origin", remote)
	must(t, err)
	_, err = git(root, "fetch", "origin")
	must(t, err)
	_, err = git(root, "remote", "set-head", "origin", "main")
	must(t, err)
	// The default branch changes after the local origin/HEAD was set.
	_, err = git(remote, "switch", "-c", "trunk")
	must(t, err)
	_, err = git(remote, "-c", "user.email=test@example.invalid", "-c", "user.name=Test", "commit", "--allow-empty", "-qm", "remote only")
	must(t, err)
	want, err := git(remote, "rev-parse", "HEAD")
	must(t, err)
	before, err := git(root, "rev-parse", "HEAD")
	must(t, err)
	fetchHead := filepath.Join(root, ".git", "FETCH_HEAD")
	original := readFile(t, fetchHead)
	id, err := c.create(c.state, root, "codex", testID)
	must(t, err)
	paths, err := recordPaths(c.state)
	must(t, err)
	if len(paths) != 1 || id != "session:one" {
		t.Fatal(paths, id)
	}
	path := paths[0]
	branch := strings.TrimSuffix(filepath.Base(path), ".json")
	dir := filepath.Join(root, ".worktrees", branch)
	got, err := git(dir, "rev-parse", "HEAD")
	must(t, err)
	current, err := git(root, "rev-parse", "HEAD")
	must(t, err)
	refs, err := git(root, "for-each-ref", "refs/rex/bases")
	must(t, err)
	if got != want || before != current || readFile(t, fetchHead) != original || refs != "" {
		t.Fatalf("worktree=%s want=%s local=%s refs=%s", got, want, current, refs)
	}
	// Simulate an existing record from the Python version, including a fractional timestamp.
	writeFile(t, path, fmt.Sprintf(`{"session":"session:one","root":%q,"managed":true,"closed_at":123.456}`, root))
	t.Setenv("SESSIONS", `{"sessions":[{"session_id":"session:one"}]}`)
	id, err = c.create(c.state, root, "claude", "11234567-89ab-4cde-8abc-123456789abc")
	must(t, err)
	log := readFile(t, filepath.Join(c.home, "log"))
	if id != "session:one" || strings.Count(log, "new ") != 1 || !strings.Contains(log, "run -s session:one --cwd") {
		t.Fatal(log)
	}
	now := time.Now()
	must(t, c.cleanup(c.state, now))
	r, err := readRecord(path)
	must(t, err)
	if r.ClosedAt != 0 {
		t.Fatal("undo timer still running")
	}
	t.Setenv("SESSIONS", `{"sessions":[]}`)
	must(t, c.cleanup(c.state, now))
	must(t, c.cleanup(c.state, now.Add(undoWindow-time.Second)))
	if _, err = os.Stat(dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ignored", "untracked", ".gitignore"} {
		file := filepath.Join(dir, name)
		writeFile(t, file, "keep\n")
		must(t, c.cleanup(c.state, now.Add(undoWindow+time.Second)))
		if readFile(t, file) != "keep\n" {
			t.Fatal("lost file")
		}
		if name == ".gitignore" {
			_, err = git(dir, "restore", "--", ".gitignore")
			must(t, err)
		} else {
			must(t, os.Remove(file))
		}
	}
	must(t, c.cleanup(c.state, now.Add(undoWindow+time.Minute)))
	for _, p := range []string{dir, path} {
		if _, err = os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("not removed: %s", p)
		}
	}
}

func TestManualSession(t *testing.T) {
	c := testClient(t)
	mockRex(t, c)
	plain := filepath.Join(c.home, "plain")
	must(t, os.Mkdir(plain, 0700))
	_, err := c.create(c.state, plain, "shell", "")
	must(t, err)
	if _, err = c.create(c.state, plain, "codex", testID); err == nil {
		t.Fatal("managed task outside git")
	}
	writeFile(t, filepath.Join(plain, ".git"), "broken")
	if _, err = c.create(c.state, plain, "shell", ""); err == nil {
		t.Fatal("broken checkout")
	}
	root := testRepo(t, c)
	if _, err = c.create(c.state, root, "codex", testID); err == nil {
		t.Fatal("managed task without origin")
	}
	_, err = git(root, "remote", "add", "origin", filepath.Join(c.home, "missing"))
	must(t, err)
	if _, err = c.create(c.state, root, "codex", testID); err == nil {
		t.Fatal("managed task fell back to local HEAD after fetch failed")
	}
	_, err = c.create(c.state, root, "codex", "")
	must(t, err)
	log := readFile(t, filepath.Join(c.home, "log"))
	if !strings.Contains(log, "new --cwd "+plain+" plain\n") || !strings.Contains(log, "/bin/zsh -ilc codex") {
		t.Fatal(log)
	}
	paths, err := recordPaths(c.state)
	must(t, err)
	if len(paths) != 1 {
		t.Fatal(paths)
	}
	r, err := readRecord(paths[0])
	must(t, err)
	if r.Managed || r.Root != root {
		t.Fatal(r)
	}
}
