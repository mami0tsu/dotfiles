package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testID = "01234567-89ab-4cde-8abc-123456789abc"
const repo = "host/owner/app"

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	must(t, os.MkdirAll(filepath.Dir(path), 0700))
	must(t, os.WriteFile(path, []byte(text), 0700))
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	must(t, err)
	return string(data)
}

func testClient(t *testing.T) *client {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("PATH", home+":"+os.Getenv("PATH"))
	t.Setenv("REX_MCP_TOKEN", "home-token")
	t.Setenv("REX_BLOCK", "block:inbox")
	t.Setenv("REX_EXECUTABLE", filepath.Join(home, "rex"))
	c := newClient(home, filepath.Join(home, "rex-agent"))
	c.http.Transport = transport(func(r *http.Request) string { t.Fatalf("unexpected API request %s", r.URL); return "" })
	writeFile(t, filepath.Join(c.state, "home"), "home-token")
	writeFile(t, filepath.Join(c.state, "inbox"), "inbox-token")
	return c
}

type transport func(*http.Request) string

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) {
	body := f(r)
	if body == "" {
		return nil, errors.New("offline")
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func testRepo(t *testing.T, c *client) string {
	project := filepath.Join(c.home, repo)
	writeFile(t, filepath.Join(project, ".gitignore"), "ignored\n.worktrees/\n")
	_, err := git(project, "init", "-q", "-b", "main")
	must(t, err)
	_, err = git(project, "add", ".gitignore")
	must(t, err)
	_, err = git(project, "-c", "user.email=test@example.invalid", "-c", "user.name=Test", "commit", "-qm", "initial")
	must(t, err)
	writeFile(t, filepath.Join(c.home, "ghq"), `#!/bin/sh
case "$1" in
 list) echo "$HOME/host/owner/app"; echo "$HOME/second/host/owner/app";;
 root) echo "$HOME"; if test -d "$HOME/second"; then echo "$HOME/second"; fi;;
esac
`)
	return project
}

func TestGHQExactAndUnique(t *testing.T) {
	c := testClient(t)
	project := testRepo(t, c)
	got, err := c.projectFor(repo)
	must(t, err)
	if got != project {
		t.Fatal(got)
	}
	for _, invalid := range []string{"app", "../app", "/app", "host/owner", "host//owner/app", "host/owner/app\n"} {
		if _, err = c.projectFor(invalid); err == nil {
			t.Fatal(invalid)
		}
	}
	must(t, os.MkdirAll(filepath.Join(c.home, "second", repo), 0700))
	if _, err = c.projectFor(repo); err == nil {
		t.Fatal("accepted ambiguous ghq ID")
	}
}

func TestLaunchAndRegister(t *testing.T) {
	c := testClient(t)
	project := testRepo(t, c)
	writeFile(t, c.rex, `#!/bin/sh
echo "$* $REX_MCP_TOKEN" > "$HOME/args"
echo '{"session_id":"session:test"}'
`)
	calls := 0
	c.http.Transport = transport(func(r *http.Request) string {
		calls++
		switch r.URL.RequestURI() {
		case "/v1/result?method=assign&operation_id=abc":
			return fmt.Sprintf(`{"repo":%q,"run_id":%q}`, repo, testID)
		case "/v1/launch":
			return fmt.Sprintf(`{"repo":%q,"run_id":%q,"agent":"codex","token":"secret"}`, repo, testID)
		case "/v1/sessions":
			var body fields
			must(t, json.NewDecoder(r.Body).Decode(&body))
			if r.Header.Get("Authorization") != "Bearer secret" || body["block"] != "block:inbox" || body["agent"] != "codex" {
				t.Fatal(body)
			}
			return "{}"
		}
		t.Fatal(r.URL)
		return ""
	})
	input := `{"hook_event_name":"PostToolUse","tool_name":"mcp__rex__assign","tool_input":{"operation_id":"abc"},"tool_response":{"repo":"untrusted"}}`
	must(t, c.hook(strings.NewReader(input), io.Discard, io.Discard, false))
	args := strings.TrimSpace(readFile(t, filepath.Join(c.home, "args")))
	if args != "--timeout 30s do new_session project="+project+" agent=codex run_id="+testID+" --json" {
		t.Fatal(args)
	}
	token, err := c.sessionToken("codex", testID)
	must(t, err)
	if token != "secret" || calls != 3 {
		t.Fatal("wrong worker registration")
	}
	if _, err = os.Stat(filepath.Join(c.state, testID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("token not consumed")
	}
}

func TestAgentArgs(t *testing.T) {
	c := testClient(t)
	writeFile(t, filepath.Join(c.home, ".claude/permissions.json"), `{"permissions":{"deny":["Bash"]},"hooks":{"Stop":[{"hooks":[{"command":"original"}]}]}}`)
	for _, agent := range []string{"codex", "claude"} {
		args, err := c.agentArgs(agent, true)
		must(t, err)
		command := strings.Join(args, " ")
		for _, s := range []string{"PostToolUse", "^mcp__rex__assign$", "REX_MCP_TOKEN", "ghq list"} {
			if !strings.Contains(command, s) {
				t.Fatal(command)
			}
		}
		if strings.Contains(command, "home-token") {
			t.Fatal("token leaked")
		}
		if agent == "claude" {
			if !json.Valid([]byte(args[5])) || !json.Valid([]byte(args[7])) || !strings.Contains(command, `"deny":["Bash"]`) || !strings.Contains(command, "original") || !strings.Contains(command, `"asyncRewake":true`) {
				t.Fatal(command)
			}
		}
		args, err = c.agentArgs(agent, false)
		must(t, err)
		if strings.Contains(strings.Join(args, " "), "PreToolUse") {
			t.Fatal("home hook added to worker")
		}
	}
}

func TestToolHooks(t *testing.T) {
	c := testClient(t)
	var out strings.Builder
	for _, input := range []string{
		`{"hook_event_name":"PreToolUse","tool_name":"mcp__rex__assign","tool_input":{"repo":"../bad"}}`,
		`{"hook_event_name":"PostToolUse","tool_name":"mcp__other__assign","tool_input":[]}`,
	} {
		must(t, c.hook(strings.NewReader(input), &out, io.Discard, false))
	}
	if !strings.Contains(out.String(), `"permissionDecision":"deny"`) {
		t.Fatal(out.String())
	}
}

func TestHookEvents(t *testing.T) {
	c := testClient(t)
	c.http.Transport = transport(func(r *http.Request) string {
		if r.URL.RequestURI() != "/v1/events?wait=40" && r.URL.RequestURI() != "/v1/sessions" {
			t.Fatal(r.URL)
		}
		return `{"ids":["event"],"body":"untrusted"}`
	})
	for _, wait := range []bool{true, false} {
		var out, stderr strings.Builder
		err := c.hook(strings.NewReader(`{"hook_event_name":"SessionStart","session_id":"thread"}`), &out, &stderr, wait)
		if wait {
			if !errors.Is(err, errRewake) || !strings.Contains(stderr.String(), "IDs: event") {
				t.Fatal(err, stderr.String())
			}
		} else {
			must(t, err)
			if !strings.Contains(out.String(), "additionalContext") || strings.Contains(out.String(), "untrusted") {
				t.Fatal(out.String())
			}
		}
	}
}

func TestComposeTokens(t *testing.T) {
	c := testClient(t)
	c.state = filepath.Join(c.home, "fresh")
	writeFile(t, filepath.Join(c.home, "docker"), `#!/bin/sh
echo "$* $HOME_HASH $INBOX_HASH" >> "$HOME/log"
`)
	for _, action := range []string{"up", "down", "up"} {
		must(t, c.compose(action))
	}
	lines := strings.Split(readFile(t, filepath.Join(c.home, "log")), "\n")
	if lines[0] != lines[2] || !strings.Contains(lines[1], "down unused unused") {
		t.Fatal(lines)
	}
	for _, role := range []string{"home", "inbox"} {
		token, err := c.token(role)
		must(t, err)
		if strings.Contains(lines[0], token) {
			t.Fatal("token leaked")
		}
	}
}

func TestOpenPane(t *testing.T) {
	c := testClient(t)
	writeFile(t, c.rex, `#!/bin/sh
echo "$*" >> "$HOME/log"
case "$1" in
 client) echo client:one; if test -n "$MULTIPLE"; then echo client:two; fi;;
 session) echo '{"session_id":"session:worker"}';;
esac
`)
	block := "block:" + testID
	must(t, c.openPane(block))
	t.Setenv("MULTIPLE", "1")
	if c.openPane(block) == nil {
		t.Fatal("ambiguous client")
	}
	log := readFile(t, filepath.Join(c.home, "log"))
	if strings.Count(log, "focus") != 1 || !strings.Contains(log, "focus -s session:worker "+block) || !strings.Contains(log, "-C client:one do session.select session_id=session:worker") {
		t.Fatal(log)
	}
}

func TestInbox(t *testing.T) {
	c := testClient(t)
	r, w := io.Pipe()
	defer r.Close()
	defer w.Close()
	calls := 0
	c.http.Transport = transport(func(req *http.Request) string {
		calls++
		if calls == 1 {
			return ""
		}
		if calls == 2 {
			go io.WriteString(w, "1\nanswer\nyes\nq\n")
		}
		if req.URL.Path == "/v1/decisions" {
			var answer fields
			must(t, json.NewDecoder(req.Body).Decode(&answer))
			if answer["request_id"] != "id" || answer["message"] != "yes" || answer["action"] != "answer" {
				t.Fatal(answer)
			}
			return "{}"
		}
		return `{"items":[{"kind":"question","repo":"host","body":"\u001b[31mtext","request_id":"id"}]}`
	})
	var out strings.Builder
	must(t, c.inbox(r, &out, time.Millisecond))
	if calls < 4 || !strings.Contains(out.String(), "再接続中") || !strings.Contains(out.String(), `\u001b[31mtext`) {
		t.Fatal(out.String())
	}
}
