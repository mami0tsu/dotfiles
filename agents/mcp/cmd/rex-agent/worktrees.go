package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

const undoWindow = 10 * time.Minute

var managedBranch = regexp.MustCompile("^rex-[a-f0-9]{32}$")

// Keep compatibility with records written by the previous launchd job.
type record struct {
	Root     string  `json:"root,omitempty"`
	Session  string  `json:"session"`
	Managed  bool    `json:"managed,omitempty"`
	ClosedAt float64 `json:"closed_at,omitempty"`
}

func readRecord(path string) (record, error) {
	var r record
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, &r)
	}
	if err == nil && !sessionPattern.MatchString(r.Session) {
		err = errors.New("invalid session ID")
	}
	return r, err
}
func (r record) save(path string) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "record-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

type sessions map[string]string

func (c *client) sessions() (sessions, error) {
	data, err := output("", 8*time.Second, c.rex, "ls", "--json")
	if err != nil {
		return nil, err
	}
	var listing struct {
		Sessions []struct {
			ID    string `json:"session_id"`
			Label string
		}
	}
	if err = json.Unmarshal([]byte(data), &listing); err != nil {
		return nil, err
	}
	if listing.Sessions == nil {
		return nil, errors.New("missing Rex sessions")
	}
	live := sessions{}
	for _, s := range listing.Sessions {
		if !sessionPattern.MatchString(s.ID) {
			return nil, errors.New("invalid Rex session ID")
		}
		live[s.ID] = s.Label
	}
	return live, nil
}

func (live sessions) findHome(state string) (string, error) {
	r, err := readRecord(filepath.Join(state, "home.json"))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if _, ok := live[r.Session]; ok {
		return r.Session, nil
	}
	return "", nil
}

func (c *client) worktrees(state string, args []string) error {
	if !filepath.IsAbs(state) {
		return errors.New("expected absolute state path")
	}
	if len(args) == 1 && args[0] == "cleanup" {
		if _, err := os.Stat(state); errors.Is(err, os.ErrNotExist) {
			return nil
		}
	} else if err := os.MkdirAll(state, 0700); err != nil {
		return err
	}
	// Serialize session reuse and cleanup, including simultaneous assignments.
	lock, err := os.OpenFile(filepath.Join(state, "agent.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	var id string
	switch {
	case len(args) == 1 && args[0] == "cleanup":
		return c.cleanup(state, time.Now())
	case len(args) == 1 && args[0] == "find-home":
		live, e := c.sessions()
		if e != nil {
			return e
		}
		id, err = live.findHome(state)
	case (len(args) == 3 || len(args) == 4) && args[0] == "create":
		runID := ""
		if len(args) == 4 {
			runID = args[3]
		}
		id, err = c.create(state, args[1], args[2], runID)
	default:
		return errors.New("expected create PROJECT AGENT [RUN_ID], cleanup or find-home")
	}
	if err == nil {
		fmt.Println(id)
	}
	return err
}

func (c *client) agentCommand(agent, runID string) []string {
	return []string{"--shell=none", "--", c.self, agent, runID}
}

func (c *client) homeSession(state, project, agent string) (string, error) {
	live, err := c.sessions()
	if err != nil {
		return "", err
	}
	if id, e := live.findHome(state); e != nil || id != "" {
		return id, e
	}
	for _, label := range live {
		if label == "home" {
			return "", errors.New("a separate session named home is already open")
		}
	}
	if err = c.check(); err != nil {
		return "", err
	}
	args := []string{"new", "home", "--cwd", project}
	id, err := output("", 10*time.Second, c.rex, append(args, c.agentCommand(agent, "home")...)...)
	if err != nil {
		return "", err
	}
	if !sessionPattern.MatchString(id) {
		return "", errors.New("missing home session ID")
	}
	if err = (record{Session: id}).save(filepath.Join(state, "home.json")); err != nil {
		return "", err
	}
	args = []string{"run", "-s", id, "--split=right", "--focus=false", "--label", "Inbox"}
	_, err = output("", 10*time.Second, c.rex, append(args, "--shell=none", "--", c.self, "inbox")...)
	return id, err
}

func git(dir string, args ...string) (string, error) {
	return output(dir, 8*time.Second, "git", args...)
}

func checkoutBase(dir, branch string, managed bool) (string, error) {
	if !managed {
		return git(dir, "rev-parse", "--verify", "HEAD")
	}
	// Fetch the remote's current HEAD without relying on a cached origin/HEAD
	// or overwriting FETCH_HEAD used by an unrelated fetch in this checkout.
	if _, err := git(dir, "remote", "get-url", "origin"); err != nil {
		return "", errors.New("担当エージェントの起動には origin が必要です")
	}
	ref := "refs/rex/bases/" + branch
	_, err := git(dir, "fetch", "--no-tags", "--no-recurse-submodules",
		"--no-write-fetch-head", "--refmap=", "origin", "HEAD:"+ref)
	if err != nil {
		return "", fmt.Errorf("origin のデフォルトブランチを取得できません: %w", err)
	}
	head, err := git(dir, "rev-parse", "--verify", ref+"^{commit}")
	_, cleanupErr := git(dir, "update-ref", "-d", ref)
	return head, errors.Join(err, cleanupErr)
}

func repoRoot(dir string) (string, error) {
	root, err := git(dir, "rev-parse", "--show-toplevel")
	if err == nil {
		return root, nil
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 128 || !strings.HasPrefix(string(exit.Stderr), "fatal: not a git repository") {
		return "", err
	}
	// A broken checkout must not silently become an unmanaged directory.
	for {
		if _, e := os.Lstat(filepath.Join(dir, ".git")); !errors.Is(e, os.ErrNotExist) {
			return "", err
		}
		if dir == filepath.Dir(dir) {
			return "", nil
		}
		dir = filepath.Dir(dir)
	}
}

func (c *client) create(state, project, agent, runID string) (string, error) {
	if !validAgent(agent) && !(agent == "shell" && runID == "") {
		return "", errors.New("invalid agent")
	}
	if !filepath.IsAbs(project) {
		return "", errors.New("expected an absolute project path")
	}
	project, err := filepath.EvalSymlinks(project)
	if err != nil {
		return "", err
	}
	if runID == "home" {
		return c.homeSession(state, project, agent)
	}
	if runID != "" && !uuidPattern.MatchString(runID) {
		return "", errors.New("invalid run ID")
	}
	source, err := repoRoot(project)
	if err != nil {
		return "", err
	}
	if source == "" {
		if runID != "" {
			return "", errors.New("managed tasks require a Git repository")
		}
		return c.startSession(project, project, agent, "", "")
	}
	list, err := git(source, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return "", err
	}
	first, _, _ := strings.Cut(list, "\x00")
	root, ok := strings.CutPrefix(first, "worktree ")
	if !ok || !filepath.IsAbs(root) {
		return "", errors.New("invalid Git worktree list")
	}
	rel, err := filepath.Rel(source, project)
	if err != nil || !filepath.IsLocal(rel) {
		return "", errors.New("project outside checkout")
	}
	var nonce [16]byte
	rand.Read(nonce[:])
	branch := fmt.Sprintf("rex-%x", nonce)
	head, err := checkoutBase(source, branch, runID != "")
	if err != nil {
		return "", err
	}
	cwd := filepath.Join(root, ".worktrees", branch, rel)
	_, err = output(root, 20*time.Second, "git-wt", "--nocd", "--basedir", ".worktrees", branch, head)
	var id string
	if err == nil {
		if info, e := os.Stat(cwd); e != nil || !info.IsDir() {
			err = fmt.Errorf("project missing from checkout: %s", cwd)
		} else if runID != "" {
			id, err = c.managedSession(state, root, cwd, branch, agent, runID)
		} else {
			id, err = c.startSession(project, cwd, agent, branch, "")
		}
	}
	if err != nil {
		_, cleanupErr := removeCheckout(root, branch)
		return "", errors.Join(err, cleanupErr)
	}
	if !sessionPattern.MatchString(id) {
		return "", errors.New("missing Rex session ID")
	}
	return id, (record{Root: root, Session: id, Managed: runID != ""}).save(filepath.Join(state, branch+".json"))
}

func (c *client) startSession(project, cwd, agent, branch, runID string) (string, error) {
	args := []string{"new", "--cwd", cwd}
	if branch != "" {
		args = append(args, "--window", branch)
	}
	label := filepath.Base(project)
	if !strings.HasPrefix(label, "-") {
		chars := []rune(label)
		args = append(args, string(chars[:min(len(chars), 128)]))
	} else if runID != "" {
		args = append(args, "repo")
	}
	if runID != "" {
		args = append(args, c.agentCommand(agent, runID)...)
	} else if agent != "shell" {
		args = append(args, "--shell=none", "--", "/bin/zsh", "-ilc", agent)
	}
	id, err := output("", 10*time.Second, c.rex, args...)
	if err == nil && !sessionPattern.MatchString(id) {
		return "", errors.New("missing Rex session ID")
	}
	return id, err
}

func recordPaths(state string) ([]string, error) {
	entries, err := os.ReadDir(state)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), ".json") && managedBranch.MatchString(strings.TrimSuffix(entry.Name(), ".json")) {
			paths = append(paths, filepath.Join(state, entry.Name()))
		}
	}
	return paths, nil
}

func (c *client) managedSession(state, root, cwd, branch, agent, runID string) (string, error) {
	live, err := c.sessions()
	if err != nil {
		return "", err
	}
	paths, err := recordPaths(state)
	if err != nil {
		return "", err
	}
	for _, p := range paths {
		r, e := readRecord(p)
		if e != nil {
			return "", e
		}
		if _, ok := live[r.Session]; ok && r.Managed && r.Root == root {
			args := []string{"run", "-s", r.Session, "--cwd", cwd, "--focus=false", "--label", branch}
			_, err = output("", 10*time.Second, c.rex, append(args, c.agentCommand(agent, runID)...)...)
			return r.Session, err
		}
	}
	return c.startSession(root, cwd, agent, branch, runID)
}

func removeCheckout(root, branch string) (bool, error) {
	if !filepath.IsAbs(root) || !managedBranch.MatchString(branch) {
		return false, errors.New("invalid worktree record")
	}
	dir := filepath.Join(root, ".worktrees", branch)
	actual, err := filepath.EvalSymlinks(dir)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil || actual != dir {
		return false, err
	}
	top, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil || top != dir {
		return false, err
	}
	common := []string{"rev-parse", "--path-format=absolute", "--git-common-dir"}
	a, err := git(root, common...)
	if err != nil {
		return false, err
	}
	b, err := git(dir, common...)
	if err != nil || a != b {
		return false, err
	}
	current, err := git(dir, "branch", "--show-current")
	if err != nil || current != branch {
		return false, err
	}
	status, err := git(dir, "status", "--porcelain", "--ignored=matching", "--untracked-files=all")
	if err != nil || status != "" {
		return false, err
	}
	if _, err = output(root, 20*time.Second, "git-wt", "--nocd", "--basedir", ".worktrees", "-d", branch); err != nil {
		return false, err
	}
	_, err = os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	return false, err
}

func (c *client) cleanup(state string, now time.Time) error {
	paths, err := recordPaths(state)
	if err != nil || len(paths) == 0 {
		return err
	}
	live, err := c.sessions()
	if err != nil {
		return err
	}
	for _, path := range paths {
		if err := cleanupRecord(path, live, now); err != nil {
			slog.Warn("worktree cleanup", "path", path, "error", err)
		}
	}
	return nil
}

func cleanupRecord(path string, live sessions, now time.Time) error {
	r, err := readRecord(path)
	if err != nil {
		return err
	}
	if _, ok := live[r.Session]; ok {
		if r.ClosedAt == 0 {
			return nil
		}
		r.ClosedAt = 0
		return r.save(path)
	}
	seconds := float64(now.UnixMilli()) / 1000
	if r.ClosedAt == 0 {
		r.ClosedAt = seconds
		return r.save(path)
	}
	if seconds-r.ClosedAt >= undoWindow.Seconds() {
		branch := strings.TrimSuffix(filepath.Base(path), ".json")
		removed, err := removeCheckout(r.Root, branch)
		if err != nil {
			return err
		}
		if removed {
			return os.Remove(path)
		}
	}
	return nil
}
