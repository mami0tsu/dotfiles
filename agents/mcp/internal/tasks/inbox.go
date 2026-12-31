package tasks

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Decision struct {
	Request string `json:"request_id"`
	Action  string `json:"action"`
	Message string `json:"message,omitempty"`
}

func (s *Store) Decide(ctx context.Context, actor string, in Decision) (Result, error) {
	if actor != Inbox {
		return nil, Forbidden
	}
	return s.write(ctx, func(tx *Tx) (Result, error) { return answer(tx, actor, in.Request, in.Action, in.Message) })
}
func answer(tx *Tx, actor, id, action, message string) (Result, error) {
	state := "review"
	if actor == Inbox {
		state = "human"
	}
	var kind, run string
	if err := tx.QueryRow("SELECT kind,run FROM requests WHERE id=? AND state=?", id, state).Scan(&kind, &run); err != nil {
		return nil, Conflict
	}
	switch kind {
	case "question":
		if action != "answer" || !valid(message) {
			return nil, Invalid
		}
	case "review":
		if action == "approve" {
			if actor != Inbox {
				return nil, Forbidden
			}
		} else if action != "revise" || !valid(message) {
			return nil, Invalid
		}
	case "permission":
		// This installation cannot isolate Inbox from agents running as the same OS user.
		if actor != Inbox || action != "deny" {
			return nil, Forbidden
		}
	default:
		return nil, Invalid
	}
	if err := one(tx.Exec(`UPDATE requests SET state=?,answer=?,actor=? WHERE id=? AND state=?
 AND (deadline IS NULL OR deadline>?)`, action, message, actor, id, state, time.Now().UnixMilli())); err != nil {
		return nil, err
	}
	if kind == "permission" {
		return Result{}, nil
	}
	status, to := "started", run
	if action == "approve" {
		status, to = "completed", Home
	}
	if err := one(tx.Exec("UPDATE tasks SET status=? WHERE run=? AND status='blocked'", status, run)); err != nil {
		return nil, err
	}
	var task, sub string
	if err := tx.QueryRow("SELECT t.id,coalesce(r.submission,'') FROM tasks t JOIN requests r ON t.run=r.run WHERE r.id=?", id).Scan(&task, &sub); err != nil {
		return nil, err
	}
	return emit(tx, to, action, id, Result{"task_id": task, "submission_id": sub, "message": message})
}

func (s *Store) List(ctx context.Context, actor string) (Result, error) {
	if actor != Inbox {
		return nil, Forbidden
	}
	rows, err := s.db.QueryContext(ctx, `SELECT r.id,r.kind,r.body,coalesce(r.answer,''),coalesce(r.deadline,0),
 coalesce(s.id,''),coalesce(s.diff,''),coalesce(s.checks,''),coalesce(t.repo,''),coalesce(t.criteria,''),coalesce(u.block,''),u.id
 FROM requests r JOIN runs u ON u.id=r.run LEFT JOIN tasks t ON t.run=u.id LEFT JOIN submissions s ON r.submission=s.id
 WHERE r.state='human' AND (r.deadline IS NULL OR r.deadline>?)
 UNION ALL SELECT '','attention',t.status,'',0,'','','',t.repo,t.criteria,coalesce(u.block,''),u.id FROM tasks t JOIN runs u ON t.run=u.id
 WHERE t.status='interrupted' OR (t.status='assigned' AND (u.claimed_at IS NULL OR u.claimed_at<unixepoch()-10))`, time.Now().UnixMilli())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Result{}
	for rows.Next() {
		var id, kind, body, note, sub, diff, checks, repo, criteria, block, run string
		var deadline int64
		if err := rows.Scan(&id, &kind, &body, &note, &deadline, &sub, &diff, &checks, &repo, &criteria, &block, &run); err != nil {
			return nil, err
		}
		items = append(items, Result{"request_id": id, "kind": kind, "body": body, "note": note, "deadline": deadline, "submission_id": sub, "diff": diff, "checks": checks, "repo": repo, "criteria": criteria, "block": block, "run_id": run})
	}
	return Result{"items": items}, rows.Err()
}

type Permission struct {
	Thread  string `json:"thread"`
	CWD     string `json:"cwd"`
	Command string `json:"command"`
	Reason  string `json:"reason"`
}

// Deny-only pending a separate trust boundary for human approval.
func (s *Store) Permission(ctx context.Context, actor string, in Permission) (Result, error) {
	if actor == Inbox || !valid(in.Command, in.Thread, in.CWD) {
		return nil, Forbidden
	}
	id := uuid.NewString()
	deadline := time.Now().Add(s.permissionTTL)
	body, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	_, err = s.write(ctx, func(tx *Tx) (Result, error) {
		return nil, one(tx.Exec(`INSERT INTO requests(id,run,kind,body,state,deadline)
 SELECT ?,id,'permission',?,'human',? FROM runs WHERE id=? AND thread=?`, id, string(body), deadline.UnixMilli(), actor, in.Thread))
	})
	if err != nil {
		return nil, err
	}
	defer s.write(context.Background(), func(tx *Tx) (Result, error) {
		_, err := tx.Exec("UPDATE requests SET state='expired' WHERE id=? AND state='human'", id)
		return nil, err
	})
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	deny := Result{"decision": "deny", "request_id": id}
	for {
		changed := s.watch()
		var state string
		if err := s.db.QueryRowContext(ctx, "SELECT state FROM requests WHERE id=?", id).Scan(&state); err != nil {
			return nil, err
		}
		if state != "human" {
			return deny, nil
		}
		select {
		case <-timer.C:
			return deny, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-changed:
		}
	}
}
