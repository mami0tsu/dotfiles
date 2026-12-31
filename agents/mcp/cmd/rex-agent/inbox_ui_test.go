package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type inboxScreen struct {
	*inboxUI
	sent []inboxAction
}

func testInbox(t *testing.T) *inboxScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	app := tview.NewApplication().SetScreen(screen).EnableMouse(true)
	t.Cleanup(screen.Fini)
	screen.SetSize(56, 18)
	s := &inboxScreen{}
	s.inboxUI = newInbox(app, func(a inboxAction) { s.sent = append(s.sent, a) })
	s.update([]map[string]any{
		{"kind": "question", "request_id": "q", "repo": "a", "body": "\x1b[31mtext"},
		{"kind": "review", "request_id": "r", "repo": "b", "block": "block:" + testID},
		{"kind": "permission", "request_id": "p", "repo": "c"},
	}, nil, inboxAction{}, "")
	app.ForceDraw()
	return s
}

func (s *inboxScreen) focus(p tview.Primitive) { s.app.SetFocus(p) }

func (s *inboxScreen) press(key tcell.Key, r rune) {
	if e := s.key(tcell.NewEventKey(key, r, 0)); e != nil {
		s.root.InputHandler()(e, s.focus)
	}
	s.app.ForceDraw()
}

func (s *inboxScreen) click(p tview.Primitive, line int) {
	x, y, w, _ := p.GetRect()
	for _, action := range []tview.MouseAction{tview.MouseLeftDown, tview.MouseLeftClick} {
		e, action := s.app.GetMouseCapture()(tcell.NewEventMouse(x+w/2, y+line, tcell.Button1, 0), action)
		if e != nil {
			s.root.MouseHandler()(action, e, s.focus)
		}
	}
	s.app.ForceDraw()
}

func TestInboxCollapseAndConfirm(t *testing.T) {
	s := testInbox(t)
	s.press(tcell.KeyRune, 'i')
	if !s.compact || !s.header.HasFocus() {
		t.Fatal("expected compact Inbox")
	}
	s.click(s.header, 0)
	s.click(s.list, 1)
	if s.compact || s.expanded != "r" {
		t.Fatal("review not opened")
	}
	s.click(s.list, 1)
	if s.expanded != "" {
		t.Fatal("expected collapsed review")
	}
	s.press(tcell.KeyEnter, 0)
	s.click(s.controls[1], 0)
	if s.pending != "approve" || len(s.sent) != 0 || !s.controls[0].HasFocus() {
		t.Fatal("approval must default to cancel")
	}
	s.press(tcell.KeyEnter, 0)
	if s.pending != "" || len(s.sent) != 0 {
		t.Fatal("expected cancellation")
	}
	s.press(tcell.KeyTab, 0)
	s.press(tcell.KeyEnter, 0)
	s.click(s.controls[1], 0)
	s.press(tcell.KeyEnter, 0)
	if len(s.sent) != 1 || s.sent[0].id != "r" || s.sent[0].action != "approve" {
		t.Fatal(s.sent)
	}
}

func TestInboxAnswerAcrossPolls(t *testing.T) {
	c := testClient(t)
	s := testInbox(t)
	s.press(tcell.KeyEnter, 0)
	if !strings.Contains(s.details.GetText(false), "\\u001b[31mtext") {
		t.Fatal(s.details.GetText(false))
	}
	s.press(tcell.KeyRight, 0)
	s.press(tcell.KeyEnter, 0)
	s.press(tcell.KeyEnter, 0)
	if len(s.sent) > 0 || !s.input.HasFocus() {
		t.Fatal("empty answer submitted")
	}
	const answer = "回答 qi1"
	for _, r := range answer {
		s.press(tcell.KeyRune, r)
	}
	s.update(nil, errors.New("offline"), inboxAction{}, "")
	s.press(tcell.KeyEnter, 0)
	if len(s.sent) > 0 || !strings.Contains(s.footer.GetText(false), "再接続中") {
		t.Fatal("offline submission")
	}
	s.update([]map[string]any{s.items[1], s.items[0]}, nil, inboxAction{}, "")
	s.app.ForceDraw()
	s.click(s.controls[1], 0)
	if len(s.sent) != 1 {
		t.Fatal(s.sent)
	}
	c.http.Transport = transport(func(req *http.Request) string {
		var body fields
		must(t, json.NewDecoder(req.Body).Decode(&body))
		if req.URL.Path != "/v1/decisions" || req.Header.Get("Authorization") != "Bearer inbox-token" || body["action"] != "answer" || body["request_id"] != "q" || body["message"] != answer {
			t.Fatal(req.URL, body)
		}
		return "{}"
	})
	if got := c.handleAction("inbox-token", s.sent[0]); got != "送信しました" {
		t.Fatal(got)
	}
}

func TestInboxRemovedRequest(t *testing.T) {
	s := testInbox(t)
	s.press(tcell.KeyDown, 0)
	s.press(tcell.KeyEnter, 0)
	s.click(s.controls[2], 0)
	s.press(tcell.KeyRune, '修')
	if s.pending != "revise" {
		t.Fatal(s.pending)
	}
	s.update(s.items[1:], nil, inboxAction{}, "")
	if s.input.GetText() != "修" || !s.input.HasFocus() {
		t.Fatal("draft lost")
	}
	s.update(s.items[1:], nil, inboxAction{}, "")
	s.press(tcell.KeyEnter, 0)
	if len(s.sent) != 0 || s.pending != "" || s.expanded != "p" {
		t.Fatal("stale submission", s.sent)
	}
	if len(s.controls) != 2 || s.controls[1].(*tview.Button).GetLabel() != "拒否" {
		t.Fatal("permissions must be deny-only")
	}
	s.click(s.controls[1], 0)
	s.press(tcell.KeyRight, 0)
	s.press(tcell.KeyEnter, 0)
	if len(s.sent) != 1 || s.sent[0].action != "deny" || s.sent[0].id != "p" || s.sent[0].message != "" {
		t.Fatal(s.sent)
	}
}
