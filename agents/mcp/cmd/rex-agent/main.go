// rex-agent is the Mac-side CLI for Rex actions, agent hooks and the Inbox.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

const endpoint = "http://127.0.0.1:8787"

var uuidPattern = regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$")
var sessionPattern = regexp.MustCompile("^session:[a-zA-Z0-9-]+$")
var errRewake = errors.New("pending events")

type client struct {
	home, state, self, rex string
	http                   *http.Client
}

func newClient(home, self string) *client {
	rex := os.Getenv("REX_EXECUTABLE")
	if rex == "" {
		rex = filepath.Join(os.Getenv("REX_BIN_DIR"), "rex")
	}
	return &client{
		home: home, state: filepath.Join(home, ".local/state/rex-agents"), self: self, rex: rex,
		// Local credentials must not go to a proxy or a redirect target.
		http: &http.Client{Transport: &http.Transport{}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
}

func main() {
	syscall.Umask(0077)
	home, err := os.UserHomeDir()
	if err == nil {
		var self string
		self, err = os.Executable()
		if err == nil {
			err = newClient(home, self).run(os.Args[1:])
		}
	}
	if errors.Is(err, errRewake) {
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func (c *client) run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "check":
			if len(args) == 1 {
				return c.check()
			}
		case "up", "down":
			if len(args) == 1 {
				return c.compose(args[0])
			}
		case "home":
			agent := "codex"
			if len(args) == 2 {
				agent = args[1]
			}
			if len(args) <= 2 && validAgent(agent) {
				id, err := c.newSession(c.workspace(), agent, "home")
				if err == nil {
					fmt.Println(id)
				}
				return err
			}
		case "worktrees":
			if len(args) >= 3 {
				return c.worktrees(args[1], args[2:])
			}
		case "codex", "claude":
			if len(args) == 2 {
				return c.start(args[0], args[1])
			}
		case "hook":
			if len(args) == 1 || (len(args) == 2 && args[1] == "wait") {
				return c.hook(os.Stdin, os.Stdout, os.Stderr, len(args) == 2)
			}
		case "inbox":
			if len(args) == 1 {
				return c.inbox(os.Stdin, os.Stdout, 2*time.Second)
			}
		}
	}
	return errors.New("usage: rex-agent up | down | check | home [codex|claude] | worktrees STATE ACTION ... | codex|claude RUN_ID | hook [wait] | inbox")
}

func validAgent(agent string) bool  { return agent == "codex" || agent == "claude" }
func (c *client) workspace() string { return filepath.Join(c.home, ".local/share/rex/agent-home") }

func output(dir string, timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "LC_ALL=C", "REX_MCP_TOKEN=", "GIT_TERMINAL_PROMPT=0")
	b, err := cmd.Output()
	if ctx.Err() != nil {
		return "", fmt.Errorf("%s: %w", name, ctx.Err())
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			return "", fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(exit.Stderr)))
		}
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return strings.TrimRight(string(b), "\n"), nil
}

func writePrivate(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

func (c *client) token(role string) (string, error) {
	data, err := os.ReadFile(filepath.Join(c.state, role))
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", fmt.Errorf("empty %s token", role)
	}
	return string(data), nil
}

func (c *client) compose(action string) error {
	if action == "up" {
		for _, dir := range []string{c.state, c.workspace()} {
			if err := os.MkdirAll(dir, 0700); err != nil {
				return err
			}
		}
	}
	args := []string{"compose", "-f", "compose.yaml", action}
	if action == "up" {
		args = append(args, "-d", "--build")
	}
	cmd := exec.Command("docker", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.Env = os.Environ()
	for _, role := range []string{"home", "inbox"} {
		hash := "unused" // Required by Compose even for down.
		if action == "up" {
			token, err := c.token(role)
			if errors.Is(err, os.ErrNotExist) {
				var b [32]byte
				rand.Read(b[:])
				token = base64.RawURLEncoding.EncodeToString(b[:])
				err = writePrivate(filepath.Join(c.state, role), []byte(token))
			}
			if err != nil {
				return err
			}
			hash = fmt.Sprintf("%x", sha256.Sum256([]byte(token)))
		}
		cmd.Env = append(cmd.Env, strings.ToUpper(role)+"_HASH="+hash)
	}
	return cmd.Run()
}

type fields map[string]string
type response struct {
	IDs                []string `json:"ids"`
	RunID              string   `json:"run_id"`
	Agent, Repo, Token string
	Notify             *struct {
		Agent, Thread string
		EventID       string `json:"event_id"`
	}
	Items []map[string]any
}

func (c *client) api(token, path string, body fields) (response, error) {
	var result response
	if token == "" {
		return result, errors.New("missing Rex MCP token")
	}
	var buf bytes.Buffer
	method := http.MethodGet
	if body != nil {
		method = http.MethodPost
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return result, err
		}
	}
	timeout := 5 * time.Second
	if path == "events?wait=40" {
		timeout = 45 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, endpoint+"/v1/"+path, &buf)
	if err != nil {
		return result, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return result, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	err = json.NewDecoder(res.Body).Decode(&result)
	return result, err
}

func (c *client) check() error {
	for role, path := range map[string]string{"home": "events", "inbox": "inbox"} {
		token, err := c.token(role)
		if err == nil {
			_, err = c.api(token, path, nil)
		}
		if err != nil {
			return fmt.Errorf("Rex MCP に接続できません (%w)。task mcp:up で起動してください", err)
		}
	}
	return nil
}
