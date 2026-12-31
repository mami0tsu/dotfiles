package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"
)

func notice(ids []string) string {
	return "Rex: call rex receive for pending events. IDs: " + strings.Join(ids, ", ")
}

func notify(result response) error {
	n := result.Notify
	if n == nil || n.Agent != "codex" || n.Thread == "" {
		return nil
	}
	if !uuidPattern.MatchString(n.Thread) || !uuidPattern.MatchString(n.EventID) {
		return errors.New("invalid notification IDs")
	}
	_, err := output("", 15*time.Second, "/bin/zsh", "-ilc", `command codex queue "$@"`, "rex-notify", "--thread", n.Thread, "--message", notice([]string{n.EventID}))
	return err
}

type hookInput struct {
	Event  string          `json:"hook_event_name"`
	Thread string          `json:"session_id"`
	Tool   string          `json:"tool_name"`
	Input  json.RawMessage `json:"tool_input"`
}

func (c *client) hook(in io.Reader, out, stderr io.Writer, wait bool) error {
	var h hookInput
	if err := json.NewDecoder(in).Decode(&h); err != nil {
		return err
	}
	token := os.Getenv("REX_MCP_TOKEN")
	if wait {
		result, err := c.api(token, "events?wait=40", nil)
		if err == nil && len(result.IDs) > 0 {
			fmt.Fprintln(stderr, notice(result.IDs))
			return errRewake
		}
		return err
	}
	reply := func(data fields) error {
		data["hookEventName"] = h.Event
		return json.NewEncoder(out).Encode(map[string]fields{"hookSpecificOutput": data})
	}
	var result response
	var err error
	switch h.Event {
	case "PreToolUse":
		if h.Tool != "mcp__rex__assign" {
			return nil
		}
		var input struct{ Repo string }
		if err = json.Unmarshal(h.Input, &input); err == nil {
			_, err = c.projectFor(input.Repo)
		}
		if err != nil {
			return reply(fields{"permissionDecision": "deny", "permissionDecisionReason": err.Error() + "。ghq list --vcs git で再確認してください。"})
		}
		return nil
	case "PostToolUse":
		if h.Tool != "mcp__rex__assign" && h.Tool != "mcp__rex__resolve" {
			return nil
		}
		// Use the committed server result, never the tool response supplied by the CLI.
		var input struct {
			Operation string `json:"operation_id"`
		}
		if err = json.Unmarshal(h.Input, &input); err != nil {
			return err
		}
		method := strings.TrimPrefix(h.Tool, "mcp__rex__")
		query := url.Values{"method": {method}, "operation_id": {input.Operation}}
		result, err = c.api(token, "result?"+query.Encode(), nil)
		if err != nil {
			return err
		}
		if method == "assign" {
			return c.launch(token, result.RunID, result.Repo)
		}
		return notify(result)
	case "Stop":
		result, err = c.api(token, "stop", fields{"thread": h.Thread, "operation_id": rand.Text()})
		if err != nil {
			return err
		}
		return notify(result)
	case "SessionStart":
		result, err = c.api(token, "sessions", fields{"agent": os.Getenv("REX_MCP_AGENT"), "thread": h.Thread, "block": os.Getenv("REX_BLOCK")})
	case "UserPromptSubmit":
		result, err = c.api(token, "events", nil)
	default:
		return nil
	}
	if err != nil || len(result.IDs) == 0 {
		return err
	}
	return reply(fields{"additionalContext": notice(result.IDs)})
}
