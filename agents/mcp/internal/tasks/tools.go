package tasks

import (
	"context"
	"database/sql"
	"encoding/json"
	"io/fs"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

type Assignment struct {
	Operation    string `json:"operation_id"`
	Repo         string `json:"repo"`
	Agent        string `json:"agent"`
	Instructions string `json:"instructions"`
	Criteria     string `json:"criteria"`
}
type Question struct {
	Operation string `json:"operation_id"`
	Question  string `json:"question"`
}
type Submission struct {
	Operation string `json:"operation_id"`
	Diff      string `json:"diff"`
	Checks    string `json:"checks"`
}
type Receipt struct {
	Event string `json:"event_id,omitempty"`
}
type Resolution struct {
	Operation string `json:"operation_id"`
	Event     string `json:"event_id"`
	Action    string `json:"action"`
	Message   string `json:"message,omitempty"`
}

func emit(tx *Tx, to, kind, target string, payload Result) (Result, error) {
	id := uuid.NewString()
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec("INSERT INTO events(id,recipient,kind,target,payload) VALUES(?,?,?,?,?)", id, to, kind, target, string(b)); err != nil {
		return nil, err
	}
	var agent, thread string
	if err = tx.QueryRow("SELECT agent,coalesce(thread,'') FROM runs WHERE id=?", to).Scan(&agent, &thread); err != nil {
		return nil, err
	}
	return Result{"notify": Result{"event_id": id, "agent": agent, "thread": thread}}, nil
}
func (s *Store) Assign(ctx context.Context, actor string, in Assignment) (Result, error) {
	if actor != Home {
		return nil, Forbidden
	}
	if !fs.ValidPath(in.Repo) || in.Repo == "." || strings.Contains(in.Repo, "\\") ||
		strings.IndexFunc(in.Repo, unicode.IsControl) >= 0 ||
		!valid(in.Repo, in.Instructions, in.Criteria) || (in.Agent != "codex" && in.Agent != "claude") {
		return nil, Invalid
	}
	return s.once(ctx, actor, in.Operation, "assign", in, func(tx *Tx) (Result, error) {
		run, id := uuid.NewString(), uuid.NewString()
		if _, err := tx.Exec("INSERT INTO runs(id,agent) VALUES(?,?)", run, in.Agent); err != nil {
			return nil, err
		}
		if _, err := tx.Exec("INSERT INTO tasks(id,run,repo,instructions,criteria) VALUES(?,?,?,?,?)", id, run, in.Repo, in.Instructions, in.Criteria); err != nil {
			return nil, err
		}
		_, err := emit(tx, run, "assignment", id, Result{"instructions": in.Instructions, "criteria": in.Criteria, "repo": in.Repo})
		return Result{"task_id": id, "run_id": run, "repo": in.Repo, "agent": in.Agent}, err
	})
}
func (s *Store) Ask(ctx context.Context, actor string, in Question) (Result, error) {
	if !valid(in.Question) {
		return nil, Invalid
	}
	return s.draft(ctx, actor, in.Operation, "question", in.Question, nil)
}
func (s *Store) Submit(ctx context.Context, actor string, in Submission) (Result, error) {
	if !valid(in.Diff, in.Checks) {
		return nil, Invalid
	}
	return s.draft(ctx, actor, in.Operation, "review", "", &in)
}
func (s *Store) draft(ctx context.Context, actor, op, kind, body string, sub *Submission) (Result, error) {
	if actor == Home || actor == Inbox {
		return nil, Forbidden
	}
	return s.once(ctx, actor, op, kind, []any{body, sub}, func(tx *Tx) (Result, error) {
		if err := one(tx.Exec(`UPDATE tasks SET status='started'
 WHERE run=? AND status IN ('started','interrupted')
 AND NOT EXISTS (SELECT 1 FROM requests WHERE run=tasks.run AND state='draft')`, actor)); err != nil {
			return nil, err
		}
		id := uuid.NewString()
		out := Result{"request_id": id}
		var submission any
		if sub != nil {
			submission = uuid.NewString()
			out["submission_id"] = submission
			if _, err := tx.Exec("INSERT INTO submissions VALUES(?,?,?,?)", submission, actor, sub.Diff, sub.Checks); err != nil {
				return nil, err
			}
		}
		_, err := tx.Exec("INSERT INTO requests(id,run,kind,body,submission,state) VALUES(?,?,?,?,?,'draft')", id, actor, kind, body, submission)
		return out, err
	})
}

type Stop struct {
	Operation string `json:"operation_id"`
	Thread    string `json:"thread"`
}

func (s *Store) Stop(ctx context.Context, actor string, in Stop) (Result, error) {
	if actor == Inbox {
		return nil, Forbidden
	}
	return s.once(ctx, actor, in.Operation, "stop", in, func(tx *Tx) (Result, error) {
		var thread string
		if err := tx.QueryRow("SELECT coalesce(thread,'') FROM runs WHERE id=?", actor).Scan(&thread); err != nil {
			return nil, err
		}
		if thread == "" || in.Thread != thread {
			return nil, Forbidden
		}
		if actor == Home {
			return Result{}, nil
		}
		var id, kind, body, sub, diff, checks, task, repo, criteria string
		err := tx.QueryRow(`SELECT r.id,r.kind,r.body,coalesce(s.id,''),coalesce(s.diff,''),coalesce(s.checks,''),t.id,t.repo,t.criteria
 FROM requests r JOIN tasks t ON t.run=r.run LEFT JOIN submissions s ON r.submission=s.id
 WHERE r.run=? AND r.state='draft'`, actor).Scan(&id, &kind, &body, &sub, &diff, &checks, &task, &repo, &criteria)
		if err == sql.ErrNoRows {
			// A later Stop must not interrupt a blocked or completed task.
			_, err := tx.Exec("UPDATE tasks SET status='interrupted' WHERE run=? AND status='started'", actor)
			return Result{}, err
		}
		if err != nil {
			return nil, err
		}
		if _, err = tx.Exec("UPDATE requests SET state='review' WHERE id=?", id); err != nil {
			return nil, err
		}
		if err = one(tx.Exec("UPDATE tasks SET status='blocked' WHERE run=? AND status='started'", actor)); err != nil {
			return nil, err
		}
		return emit(tx, Home, kind, id, Result{"task_id": task, "repo": repo, "criteria": criteria, "body": body, "submission_id": sub, "diff": diff, "checks": checks})
	})
}
func (s *Store) Receive(ctx context.Context, actor string, in Receipt) (Result, error) {
	if actor == Inbox {
		return nil, Forbidden
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,kind,target,payload FROM events WHERE recipient=? AND processed IS NULL AND (?='' OR id=?) ORDER BY rowid LIMIT 50`, actor, in.Event, in.Event)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []Result{}
	for rows.Next() {
		var id, kind, target, raw string
		if err := rows.Scan(&id, &kind, &target, &raw); err != nil {
			return nil, err
		}
		events = append(events, Result{"event_id": id, "kind": kind, "target": target, "data": json.RawMessage(raw)})
	}
	return Result{"events": events}, rows.Err()
}
func (s *Store) Events(ctx context.Context, actor string, wait time.Duration) (Result, error) {
	if actor == Inbox {
		return nil, Forbidden
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	for {
		ch := s.watch()
		rows, err := s.db.QueryContext(ctx, "SELECT id FROM events WHERE recipient=? AND processed IS NULL ORDER BY rowid LIMIT 50", actor)
		if err != nil {
			return nil, err
		}
		ids := []string{}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return nil, err
			}
			ids = append(ids, id)
		}
		if err = rows.Err(); err != nil {
			return nil, err
		}
		if len(ids) > 0 || wait == 0 {
			return Result{"ids": ids}, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timer.C:
			return Result{"ids": ids}, nil
		case <-ch:
		}
	}
}
func (s *Store) Resolve(ctx context.Context, actor string, in Resolution) (Result, error) {
	if actor == Inbox {
		return nil, Forbidden
	}
	return s.once(ctx, actor, in.Operation, "resolve", in, func(tx *Tx) (Result, error) {
		var kind, target string
		err := tx.QueryRow("UPDATE events SET processed=unixepoch() WHERE id=? AND recipient=? AND processed IS NULL RETURNING kind,target", in.Event, actor).Scan(&kind, &target)
		if err != nil {
			return nil, Conflict
		}
		if kind != "question" && kind != "review" {
			if in.Action != "ack" {
				return nil, Forbidden
			}
			return Result{}, nil
		}
		if actor != Home {
			return nil, Forbidden
		}
		if in.Action == "escalate" {
			err := one(tx.Exec("UPDATE requests SET state='human',answer=? WHERE id=? AND state='review'", in.Message, target))
			return Result{}, err
		}
		return answer(tx, actor, target, in.Action, in.Message)
	})
}
