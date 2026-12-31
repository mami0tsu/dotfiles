package tasks

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

//go:embed migrations/001_initial.sql
var migrateV1 string

//go:embed migrations/002_task_status.sql
var migrateV2 string

var (
	Invalid   = errors.New("invalid input")
	Conflict  = errors.New("already handled or invalid state")
	Forbidden = errors.New("not authorized for this operation")
)

const Home = "home"
const Inbox = "inbox"

type Store struct {
	db            *sql.DB
	mu            sync.Mutex
	changed       chan struct{}
	permissionTTL time.Duration
}
type Result map[string]any
type Tx = sql.Tx

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(3000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, changed: make(chan struct{}), permissionTTL: 45 * time.Second}
	_, err = s.write(context.Background(), func(tx *Tx) (Result, error) {
		var version int
		if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
			return nil, err
		}
		migrations := []string{migrateV1, migrateV2}
		if version < 0 || version > len(migrations) {
			return nil, fmt.Errorf("unsupported database version %d", version)
		}
		for ; version < len(migrations); version++ {
			if _, err := tx.Exec(migrations[version]); err != nil {
				return nil, fmt.Errorf("migrate database to version %d: %w", version+1, err)
			}
		}
		_, err := tx.Exec("UPDATE requests SET state='expired' WHERE kind='permission' AND state='human'")
		return nil, err
	})
	if err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}
func (s *Store) Close() error { return s.db.Close() }
func Hash(data []byte) string { v := sha256.Sum256(data); return hex.EncodeToString(v[:]) }
func (s *Store) Worker(ctx context.Context, hash string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, "SELECT id FROM runs WHERE token_hash=?", hash).Scan(&id)
	return id, err
}
func valid(values ...string) bool {
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			return false
		}
	}
	return true
}
func one(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return Conflict
	}
	return nil
}
func (s *Store) watch() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.changed
}

// Waiters subscribe before reading. Only committed writes wake them.
func (s *Store) write(ctx context.Context, f func(*Tx) (Result, error)) (Result, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	out, err := f(tx)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	close(s.changed)
	s.changed = make(chan struct{})
	s.mu.Unlock()
	return out, nil
}
func (s *Store) once(ctx context.Context, actor, id, method string, input any, f func(*Tx) (Result, error)) (Result, error) {
	if !valid(id) || len(id) > 128 {
		return nil, Invalid
	}
	b, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	fingerprint := method + ":" + Hash(b)
	return s.write(ctx, func(tx *Tx) (Result, error) {
		var stored, raw string
		err := tx.QueryRow("SELECT fingerprint,result FROM operations WHERE actor=? AND id=?", actor, id).Scan(&stored, &raw)
		if err == nil {
			if stored != fingerprint {
				return nil, Conflict
			}
			var out Result
			err = json.Unmarshal([]byte(raw), &out)
			return out, err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		out, err := f(tx)
		if err != nil {
			return nil, err
		}
		data, err := json.Marshal(out)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec("INSERT INTO operations VALUES(?,?,?,?)", actor, id, fingerprint, string(data))
		return out, err
	})
}

// ResultFor returns only committed results. Hook payloads vary between CLIs.
func (s *Store) ResultFor(ctx context.Context, actor, method, id string) (Result, error) {
	if method != "assign" && method != "resolve" {
		return nil, Invalid
	}
	var raw string
	err := s.db.QueryRowContext(ctx, "SELECT result FROM operations WHERE actor=? AND id=? AND fingerprint LIKE ?", actor, id, method+":%").Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, Conflict
	}
	if err != nil {
		return nil, err
	}
	var result Result
	err = json.Unmarshal([]byte(raw), &result)
	return result, err
}

type Launch struct {
	Run string `json:"run_id"`
}

func (s *Store) LaunchRun(ctx context.Context, actor string, in Launch) (Result, error) {
	if actor != Home {
		return nil, Forbidden
	}
	return s.write(ctx, func(tx *Tx) (Result, error) {
		token := rand.Text()
		if err := one(tx.Exec("UPDATE runs SET token_hash=?,claimed_at=unixepoch() WHERE id=? AND id!='home' AND token_hash IS NULL", Hash([]byte(token)), in.Run)); err != nil {
			return nil, err
		}
		var agent, repo string
		if err := tx.QueryRow("SELECT agent,repo FROM runs JOIN tasks ON tasks.run=runs.id WHERE runs.id=?", in.Run).Scan(&agent, &repo); err != nil {
			return nil, err
		}
		return Result{"run_id": in.Run, "token": token, "agent": agent, "repo": repo}, nil
	})
}

type Session struct {
	Agent  string `json:"agent"`
	Thread string `json:"thread"`
	Block  string `json:"block"`
}

func (s *Store) Register(ctx context.Context, actor string, in Session) (Result, error) {
	if actor == Inbox {
		return nil, Forbidden
	}
	if !strings.HasPrefix(in.Block, "block:") || (in.Agent != "claude" && in.Agent != "codex") {
		return nil, Invalid
	}
	// A first-run trust prompt can block SessionStart. Keep the pane reachable
	// without treating the worker as ready or consuming its assignment.
	if in.Thread == "" && actor != Home {
		_, err := s.write(ctx, func(tx *Tx) (Result, error) {
			return nil, one(tx.Exec(`UPDATE runs SET block=? WHERE id=? AND agent=?
				AND thread IS NULL AND (block IS NULL OR block=?)`, in.Block, actor, in.Agent, in.Block))
		})
		return Result{}, err
	}
	if _, err := uuid.Parse(in.Thread); err != nil {
		return nil, Invalid
	}
	_, err := s.write(ctx, func(tx *Tx) (Result, error) {
		err := one(tx.Exec(`UPDATE runs SET agent=?,thread=?,block=? WHERE id=? AND
 (id='home' OR (agent=? AND (thread IS NULL OR thread=?) AND (block IS NULL OR block=?)))`,
			in.Agent, in.Thread, in.Block, actor, in.Agent, in.Thread, in.Block))
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec("UPDATE tasks SET status='started' WHERE run=? AND status='assigned'", actor)
		return nil, err
	})
	if err != nil {
		return nil, err
	}
	return s.Events(ctx, actor, 0)
}
