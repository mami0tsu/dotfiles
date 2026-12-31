package tasks

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

func checkStatus(t *testing.T, s *Store, run, want string) {
	t.Helper()
	var got string
	if err := s.db.QueryRow("SELECT status FROM tasks WHERE run=?", run).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("run %s: status = %s, want %s", run, got, want)
	}
}

func TestTaskStatus(t *testing.T) {
	s := setup(t)
	ctx := t.Context()
	must := func(_ Result, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	task, err := s.Assign(ctx, Home, Assignment{"assign", "repo", "codex", "work", "check"})
	must(task, err)
	run := task["run_id"].(string)
	thread := uuid.NewString()
	must(s.Register(ctx, run, Session{"codex", "", "block:a"}))
	checkStatus(t, s, run, "assigned")
	must(s.Register(ctx, run, Session{"codex", thread, "block:a"}))
	checkStatus(t, s, run, "started")
	stop := func() { must(s.Stop(ctx, run, Stop{uuid.NewString(), thread})) }
	stop()
	checkStatus(t, s, run, "interrupted")
	list, err := s.List(ctx, Inbox)
	must(list, err)
	items := list["items"].([]Result)
	if len(items) != 1 || items[0]["kind"] != "attention" || items[0]["body"] != "interrupted" {
		t.Fatalf("unexpected Inbox: %v", items)
	}
	must(s.Ask(ctx, run, Question{"ask", "question"}))
	checkStatus(t, s, run, "started")
	if _, err = s.Submit(ctx, run, Submission{"duplicate", "diff", "checks"}); !errors.Is(err, Conflict) {
		t.Fatalf("duplicate draft: %v", err)
	}
	stop()
	stop()
	checkStatus(t, s, run, "blocked")
	answer := func(action string) {
		t.Helper()
		in, err := s.Receive(ctx, Home, Receipt{})
		must(in, err)
		events := in["events"].([]Result)
		if len(events) != 1 {
			t.Fatalf("unexpected events: %v", events)
		}
		must(s.Resolve(ctx, Home, Resolution{uuid.NewString(), events[0]["event_id"].(string), action, "feedback"}))
	}
	answer("answer")
	checkStatus(t, s, run, "started")
	for _, action := range []string{"revise", "approve"} {
		sub, err := s.Submit(ctx, run, Submission{uuid.NewString(), "diff", "checks"})
		must(sub, err)
		checkStatus(t, s, run, "started")
		stop()
		answer("escalate")
		checkStatus(t, s, run, "blocked")
		must(s.Decide(ctx, Inbox, Decision{sub["request_id"].(string), action, "feedback"}))
		if action == "revise" {
			checkStatus(t, s, run, "started")
		}
	}
	stop()
	checkStatus(t, s, run, "completed")
}

func legacyStore(t *testing.T, statuses ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "old.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(migrateV1); err != nil {
		t.Fatal(err)
	}
	for _, status := range statuses {
		if _, err = db.Exec("INSERT INTO runs(id,agent,thread) VALUES(?,'codex','thread')", status); err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec("INSERT INTO tasks VALUES(?,?,'repo','work','check',?)", status, status, status); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func TestMigrateTaskStatus(t *testing.T) {
	path := legacyStore(t, "assigned", "working", "draft", "waiting", "attention", "done")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO requests(id,run,kind,body,state) VALUES
 ('q1','draft','question','pending','draft'), ('q2','waiting','question','ready','human')`)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for old, want := range map[string]string{
		"assigned": "assigned", "working": "started", "draft": "started",
		"waiting": "blocked", "attention": "interrupted", "done": "completed",
	} {
		checkStatus(t, s, old, want)
	}
	if _, err := s.db.Exec("UPDATE tasks SET status='draft'"); err == nil {
		t.Fatal("legacy task status accepted")
	}
	if _, err = s.Stop(t.Context(), "draft", Stop{"stop", "thread"}); err != nil {
		t.Fatal(err)
	}
	checkStatus(t, s, "draft", "blocked")
	if _, err = s.Decide(t.Context(), Inbox, Decision{"q2", "answer", "yes"}); err != nil {
		t.Fatal(err)
	}
	checkStatus(t, s, "waiting", "started")
}

func TestMigrationRollsBackUnknownStatus(t *testing.T) {
	path := legacyStore(t, "working", "unknown")
	if s, err := Open(path); err == nil {
		s.Close()
		t.Fatal("accepted unknown status")
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var version, count int
	if err = db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 1 {
		t.Fatalf("version after rollback: %d, %v", version, err)
	}
	if err = db.QueryRow("SELECT count(*) FROM tasks WHERE status IN ('working','unknown')").Scan(&count); err != nil || count != 2 {
		t.Fatalf("rows after rollback: %d, %v", count, err)
	}
}
