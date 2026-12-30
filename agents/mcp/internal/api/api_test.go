package api

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mami0tsu/dotfiles/agents/mcp/internal/tasks"
)

type app struct {
	*testing.T
	s    *tasks.Store
	path string
}
type obj = map[string]any

func (a *app) open() {
	s, err := tasks.Open(a.path)
	if err != nil {
		a.Fatal(err)
	}
	a.s = s
}
func (a *app) call(key, path string, input obj, status int) obj {
	a.Helper()
	b, _ := json.Marshal(input)
	method := "POST"
	if input == nil {
		method = "GET"
	}
	req := httptest.NewRequest(method, "http://127.0.0.1:8787"+path, bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("MCP-Protocol-Version", "2025-11-25")
	rec := httptest.NewRecorder()
	New(a.s, tasks.Hash([]byte("home")), tasks.Hash([]byte("human"))).ServeHTTP(rec, req)
	if rec.Code != status {
		a.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
	}
	if status != 200 {
		return nil
	}
	raw := rec.Body.String()
	for _, line := range strings.Split(raw, "\n") {
		if strings.HasPrefix(line, "data:") {
			raw = strings.TrimPrefix(line, "data:")
		}
	}
	var out obj
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		a.Fatal(err, raw)
	}
	return out
}
func (a *app) tool(key, name string, args obj, fail bool) obj {
	a.Helper()
	result := a.call(key, "/mcp", obj{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": obj{"name": name, "arguments": args}}, 200)
	data, ok := result["result"].(obj)
	if !ok || (data["isError"] == true) != fail {
		a.Fatalf("%s: %v", name, result)
	}
	out, _ := data["structuredContent"].(obj)
	return out
}

func TestWorkflow(t *testing.T) {
	a := app{T: t, path: filepath.Join(t.TempDir(), "test.db")}
	a.open()
	defer func() { a.s.Close() }()
	const thread = "21006357-d20a-42e3-bb8e-4453e7ad35ac"
	a.call("invalid", "/v1/events", nil, 401)
	a.call("home", "/v1/inbox", nil, 403)
	a.call("human", "/mcp", obj{}, 403)
	in := obj{"repo": "repo", "instructions": "task", "agent": "codex", "criteria": "check", "operation_id": "op"}
	run := a.tool("home", "assign", in, false)["run_id"]
	if run == nil || run != a.tool("home", "assign", in, false)["run_id"] {
		t.Fatal("not idempotent")
	}
	in["criteria"] = "different"
	a.tool("home", "assign", in, true)
	launch := obj{"run_id": run}
	key := a.call("home", "/v1/launch", launch, 200)["token"].(string)
	a.call("home", "/v1/launch", launch, 409)
	a.call(key, "/v1/inbox", nil, 403)
	a.tool(key, "assign", in, true)
	a.call(key, "/v1/sessions", obj{"agent": "codex", "thread": "", "block": "block:a"}, 200)
	a.call(key, "/v1/sessions", obj{"agent": "codex", "thread": thread, "block": "block:b"}, 409)
	a.call(key, "/v1/sessions", obj{"agent": "codex", "thread": thread, "block": "block:a"}, 200)
	a.call(key, "/v1/sessions", obj{"agent": "codex", "thread": "", "block": "block:a"}, 409)
	read := func(who string) []any { return a.tool(who, "receive", obj{}, false)["events"].([]any) }
	ack := func(who, action string, id any, fail bool) {
		a.tool(who, "resolve", obj{"operation_id": action + id.(string), "event_id": id, "action": action, "message": "feedback"}, fail)
	}
	ack(key, "ack", read(key)[0].(obj)["event_id"], false)
	a.tool(key, "ask", obj{"operation_id": "q", "question": "why"}, false)
	if len(read("home")) != 0 {
		t.Fatal("before stop")
	}
	stop := func(op string) {
		a.call(key, "/v1/stop", obj{"operation_id": op, "thread": thread}, 200)
	}
	stop("s1")
	stop("s1")
	a.s.Close()
	a.open()
	q := read("home")[0].(obj)["event_id"]
	ack(key, "answer", q, true)
	ack("home", "answer", q, false)
	ack(key, "ack", read(key)[0].(obj)["event_id"], false)
	review := func(op string) any {
		req := a.tool(key, "submit", obj{"operation_id": op, "diff": "patch", "checks": "ok"}, false)
		stop("stop" + op)
		id := read("home")[0].(obj)["event_id"]
		ack("home", "approve", id, true)
		ack("home", "escalate", id, false)
		items := a.call("human", "/v1/inbox", nil, 200)["items"].([]any)
		if len(items) != 1 || items[0].(obj)["diff"] != "patch" {
			t.Fatal(items)
		}
		return req["request_id"]
	}
	old := review("first")
	a.call("human", "/v1/decisions", obj{"request_id": old, "action": "revise", "message": "fix"}, 200)
	latest := review("second")
	a.call("human", "/v1/decisions", obj{"request_id": old, "action": "approve"}, 409)
	decision := obj{"request_id": latest, "action": "approve"}
	a.call("human", "/v1/decisions", decision, 200)
	a.call("human", "/v1/decisions", decision, 409)
	if read("home")[0].(obj)["kind"] != "approve" {
		t.Fatal("not approved")
	}
}
