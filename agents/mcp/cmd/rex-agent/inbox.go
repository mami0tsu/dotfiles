package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/rivo/tview"
)

func (c *client) openPane(block string) error {
	id, ok := strings.CutPrefix(block, "block:")
	if !ok || !uuidPattern.MatchString(id) {
		return errors.New("invalid Rex block ID")
	}
	rex := func(args ...string) (string, error) { return output("", 5*time.Second, c.rex, args...) }
	current, err := rex("client", "ls", "-s", os.Getenv("REX_BLOCK"), "-q", "--short=false")
	if err != nil {
		return err
	}
	if len(strings.Fields(current)) != 1 {
		return errors.New("home を表示中の Rex クライアントを特定できません")
	}
	data, err := rex("session", "inspect", block, "--json")
	if err != nil {
		return err
	}
	session, err := parseSession(data)
	if err != nil {
		return err
	}
	if _, err = rex("focus", "-s", session, block); err != nil {
		return err
	}
	_, err = rex("-C", current, "do", "session.select", "session_id="+session)
	return err
}

// Display multiline diffs without allowing terminal control sequences.
func safe(value any) string {
	var b strings.Builder
	for _, r := range fmt.Sprint(value) {
		if r == '\n' || unicode.IsPrint(r) {
			b.WriteRune(r)
		} else {
			fmt.Fprintf(&b, "\\u%04x", r)
		}
	}
	return b.String()
}

type inboxAction struct {
	id, block, action, message string
}

func (c *client) inbox() error {
	token, err := c.token("inbox")
	if err != nil {
		return err
	}
	app := tview.NewApplication().EnableMouse(true).EnablePaste(true)
	actions := make(chan inboxAction, 1)
	ui := newInbox(app, func(a inboxAction) { actions <- a })
	done := make(chan struct{})
	defer close(done)
	// Serialize reads and decisions so a stale poll cannot restore a handled item.
	go func() {
		tick := time.NewTicker(2 * time.Second)
		defer tick.Stop()
		var action inboxAction
		for {
			var message string
			if action.action != "" {
				message = c.handleAction(token, action)
			}
			result, err := c.api(token, "inbox", nil)
			select {
			case <-done:
				return
			default:
			}
			app.QueueUpdateDraw(func() {
				ui.update(result.Items, err, action, message)
			})
			select {
			case <-done:
				return
			case <-tick.C:
				action = inboxAction{}
			case action = <-actions:
			}
		}
	}()
	return app.Run()
}

func (c *client) handleAction(token string, a inboxAction) string {
	if a.action == "open" {
		if err := c.openPane(a.block); err != nil {
			return "ペインを開けません · " + safe(err)
		}
		return "担当ペインを開きました"
	}
	result, err := c.api(token, "decisions", fields{
		"request_id": a.id, "action": a.action, "message": a.message,
	})
	if err != nil {
		return "送信結果を確認してください · " + safe(err)
	}
	if err := notify(result); err != nil {
		return "回答は保存済みです。担当への通知に失敗しました"
	}
	return "送信しました"
}
