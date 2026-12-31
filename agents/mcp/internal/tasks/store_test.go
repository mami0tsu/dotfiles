package tasks

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
)

func setup(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func TestAssignRequiresRelativeRepoID(t *testing.T) {
	s := setup(t)
	for _, repo := range []string{"", ".", "/src/example", "host/../repo", "a//b", "a\\b", "a\nb"} {
		in := Assignment{uuid.NewString(), repo, "codex", "task", "test"}
		if _, err := s.Assign(t.Context(), Home, in); !errors.Is(err, Invalid) {
			t.Errorf("assign(%q): got %v, want invalid input", repo, err)
		}
	}
}

func TestClaimOnce(t *testing.T) {
	s := setup(t)
	ctx := t.Context()
	in := Assignment{uuid.NewString(), "example.org/team/test", "codex", "task", "test"}
	result, err := s.Assign(ctx, Home, in)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := s.ResultFor(ctx, Home, "assign", in.Operation)
	if err != nil || stored["run_id"] != result["run_id"] || stored["repo"] != in.Repo {
		t.Fatal(stored, err)
	}
	run := result["run_id"].(string)
	if _, err := s.ResultFor(ctx, run, "assign", in.Operation); !errors.Is(err, Conflict) {
		t.Fatal(err)
	}
	done := make(chan error, 2)
	for range 2 {
		go func() { _, err := s.LaunchRun(ctx, Home, Launch{run}); done <- err }()
	}
	a, b := <-done, <-done
	if !(a == nil && errors.Is(b, Conflict) || b == nil && errors.Is(a, Conflict)) {
		t.Fatal(a, b)
	}
}
func TestPermission(t *testing.T) {
	s := setup(t)
	ctx := t.Context()
	in := Permission{uuid.NewString(), "/test", "pwd", "test"}
	if _, err := s.Register(ctx, Home, Session{"codex", in.Thread, "block:1"}); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"deny", "cancel"} {
		req, cancel := context.WithCancel(ctx)
		ch := s.watch()
		done := make(chan error, 1)
		go func() {
			result, err := s.Permission(req, Home, in)
			if err == nil && result["decision"] != "deny" {
				err = errors.New("expected denial")
			}
			done <- err
		}()
		select {
		case <-ch:
		case <-time.After(2 * time.Second):
			cancel()
			t.Fatal("permission not saved")
		}
		list, err := s.List(ctx, Inbox)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		id := list["items"].([]Result)[0]["request_id"].(string)
		if _, err := s.Decide(ctx, Inbox, Decision{id, "allow", ""}); !errors.Is(err, Forbidden) {
			cancel()
			t.Fatal(err)
		}
		if action == "cancel" {
			cancel()
		} else {
			if _, err := s.Decide(ctx, Inbox, Decision{id, "deny", ""}); err != nil {
				cancel()
				t.Fatal(err)
			}
		}
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				cancel()
				t.Fatal(err)
			}
		case <-time.After(2 * time.Second):
			cancel()
			t.Fatal("waiter blocked")
		}
		cancel()
		if _, err := s.Decide(ctx, Inbox, Decision{id, "deny", ""}); !errors.Is(err, Conflict) {
			t.Fatal(err)
		}
	}
	s.permissionTTL = 10 * time.Millisecond
	out, err := s.Permission(ctx, Home, in)
	if err != nil || out["decision"] != "deny" {
		t.Fatal(out, err)
	}
}
