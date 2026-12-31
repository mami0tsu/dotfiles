package main

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type inboxUI struct {
	app                    *tview.Application
	root                   *tview.Flex
	header                 *tview.Button
	list                   *tview.List
	details, footer        *tview.TextView
	input                  *tview.InputField
	controls               []tview.Primitive
	items                  []map[string]any
	expanded               string
	pending                string
	compact, offline, busy bool
	send                   func(inboxAction)
}

var (
	mint  = tcell.NewHexColor(0x70e0c1)
	panel = tcell.NewHexColor(0x233246)
)

func inboxButton(label string, press func()) *tview.Button {
	return tview.NewButton(label).SetSelectedFunc(press).
		SetStyle(tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(panel)).
		SetActivatedStyle(tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(mint).Bold(true))
}

// All widget state belongs to the tview event loop. Identify requests by ID
// across polls, never by their current position in the list.
func itemID(item map[string]any) string {
	if id, _ := item["request_id"].(string); id != "" {
		return id
	}
	run, _ := item["run_id"].(string)
	return run
}

func newInbox(app *tview.Application, send func(inboxAction)) *inboxUI {
	u := &inboxUI{
		app: app, send: send, offline: true,
		root: tview.NewFlex().SetDirection(tview.FlexRow),
		list: tview.NewList().ShowSecondaryText(false).SetHighlightFullLine(true).
			SetUseStyleTags(false, false).SetSelectedBackgroundColor(mint).SetSelectedTextColor(tcell.ColorBlack),
		details: tview.NewTextView().SetWrap(true).SetWordWrap(false),
		footer:  tview.NewTextView().SetTextColor(tcell.ColorSilver),
		input:   tview.NewInputField().SetFieldBackgroundColor(panel),
	}
	u.header = inboxButton("", u.toggleInbox)
	u.list.SetSelectedFunc(func(index int, _ string, _ string, _ rune) { u.toggleRow(index) })
	u.details.SetBorder(true).SetBorderColor(panel).SetTitle(" 詳細 ")
	u.input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			u.submit()
		}
	})
	app.SetRoot(u.root, true).SetInputCapture(u.key)
	app.SetMouseCapture(func(e *tcell.EventMouse, action tview.MouseAction) (*tcell.EventMouse, tview.MouseAction) {
		if u.busy {
			return nil, action
		}
		// tview also reports rapid clicks on different controls as double clicks.
		if action == tview.MouseLeftDoubleClick {
			action = tview.MouseLeftClick
		}
		return e, action
	})
	app.SetBeforeDrawFunc(func(s tcell.Screen) bool {
		_, h := s.Size()
		if u.expanded != "" && u.pending == "" {
			u.root.ResizeItem(u.list, min(len(u.items), max(1, h/3)), 0)
		}
		return false
	})
	u.layout()
	u.footer.SetText("接続中…")
	return u
}

func (u *inboxUI) update(items []map[string]any, err error, sent inboxAction, message string) {
	if u.busy && sent.action == "" {
		return
	}
	u.busy = false
	if err != nil {
		u.offline = true
		if sent.action != "" {
			u.layout()
		}
		u.footer.SetText(strings.TrimSpace("再接続中  " + message))
		return
	}
	reconnected := u.offline
	u.offline = false
	if !reconnected && sent.action == "" && reflect.DeepEqual(u.items, items) {
		return
	}
	var selected map[string]any
	if len(u.items) > 0 {
		selected = u.items[u.list.GetCurrentItem()]
	}
	u.items = items
	index := slices.IndexFunc(items, func(row map[string]any) bool { return itemID(row) == itemID(selected) })
	if index < 0 {
		if u.expanded != "" && message == "" {
			message = "依頼が一覧から外れました"
		}
		u.expanded, u.pending = "", ""
		index = 0
	}
	u.list.Clear()
	for i, item := range items {
		u.list.AddItem(rowTitle(i, item, u.expanded), "", 0, nil)
	}
	u.list.SetCurrentItem(index)
	// Keep focus, scroll position and any draft when another request arrives.
	if u.expanded != "" && !reconnected && sent.action == "" && reflect.DeepEqual(selected, items[index]) {
		u.setHeader()
	} else {
		u.layout()
	}
	if message != "" {
		u.footer.SetText(message)
	}
}

func rowTitle(i int, item map[string]any, expanded string) string {
	arrow := "▸"
	if itemID(item) == expanded {
		arrow = "▾"
	}
	return fmt.Sprintf(" %s %d  %-10s %s", arrow, i+1, safe(item["kind"]), safe(item["repo"]))
}

func (u *inboxUI) toggleInbox() {
	if u.busy || u.pending != "" {
		return
	}
	u.compact = !u.compact
	u.expanded = ""
	u.layout()
}

func (u *inboxUI) toggleRow(i int) {
	if u.busy || u.pending != "" || i < 0 || i >= len(u.items) {
		return
	}
	id := itemID(u.items[i])
	if u.expanded == id {
		id = ""
	}
	u.expanded = id
	u.list.SetCurrentItem(i)
	u.layout()
}

func (u *inboxUI) setHeader() {
	u.header.SetDisabled(u.pending != "")
	u.header.SetLabel(fmt.Sprintf("▾  Inbox   %d 件", len(u.items)))
	if u.compact {
		u.header.SetLabel(fmt.Sprintf("▸  Inbox   %d 件   [i]", len(u.items)))
	}
}

func (u *inboxUI) layout() {
	u.root.Clear()
	u.controls = nil
	u.setHeader()
	u.root.AddItem(u.header, 1, 0, false)
	u.footer.SetText(" ↑↓ 選択  Enter 開閉  i 折りたたみ  q 終了")
	if u.compact {
		u.footer.SetText(" i / Enter 展開  q 終了")
		u.root.AddItem(u.footer, 1, 0, false)
		u.app.SetFocus(u.header)
		return
	}
	if u.pending == "" {
		for i, item := range u.items {
			u.list.SetItemText(i, rowTitle(i, item, u.expanded), "")
		}
		u.root.AddItem(u.list, 0, 1, false)
		u.controls = append(u.controls, u.list)
	}
	if u.expanded != "" {
		row := u.items[u.list.GetCurrentItem()]
		u.showDetails(row)
		u.root.AddItem(u.details, 0, 1, false)
		u.actions(row)
	} else if len(u.items) == 0 {
		u.footer.SetText(" 依頼はありません · i 折りたたみ · q 終了")
	}
	u.root.AddItem(u.footer, 1, 0, false)
	u.app.SetFocus(u.controls[0])
	if u.offline {
		u.footer.SetText("再接続中 · q 終了")
	}
}

func (u *inboxUI) showDetails(row map[string]any) {
	var text strings.Builder
	for _, key := range []string{"repo", "kind", "body", "note", "criteria", "checks", "diff", "deadline", "request_id", "submission_id", "run_id", "block"} {
		v := row[key]
		if v == nil || v == "" || v == float64(0) {
			continue
		}
		fmt.Fprintf(&text, "%s  %s\n", key, safe(v))
	}
	u.details.SetText(text.String()).ScrollToBeginning()
}

func (u *inboxUI) actions(row map[string]any) {
	bar := tview.NewFlex()
	add := func(label string, press func()) {
		if bar.GetItemCount() > 0 {
			bar.AddItem(nil, 1, 0, false)
		}
		b := inboxButton(label, press)
		bar.AddItem(b, 0, 1, false)
		u.controls = append(u.controls, b)
	}
	u.footer.SetText(" Tab / ←→ 選択  Enter 決定  Esc 閉じる")
	switch u.pending {
	case "":
		switch row["kind"] {
		case "question":
			add("回答", func() { u.begin("answer") })
		case "review":
			add("承認", func() { u.begin("approve") })
			add("差し戻し", func() { u.begin("revise") })
		case "permission":
			add("拒否", func() { u.begin("deny") })
		}
		if block, _ := row["block"].(string); block != "" {
			add("ペインを開く", func() { u.begin("open") })
		}
	case "answer", "revise":
		u.input.SetLabel(map[string]string{"answer": " 回答  ", "revise": " 修正理由  "}[u.pending])
		u.root.AddItem(u.input, 1, 0, false)
		u.controls = append(u.controls, u.input)
		add("送信", u.submit)
		add("キャンセル", u.cancel)
		u.footer.SetText(" Enter 送信  Tab 移動  Esc キャンセル")
	case "approve", "deny":
		add("キャンセル", u.cancel)
		add(map[string]string{"approve": "承認を確定", "deny": "拒否を確定"}[u.pending], u.submit)
		u.footer.SetText(" ←→ 選択  Enter 決定  Esc キャンセル")
	}
	if bar.GetItemCount() > 0 {
		u.root.AddItem(bar, 1, 0, false)
	}
}

func (u *inboxUI) begin(action string) {
	if u.busy || u.offline || u.expanded == "" {
		return
	}
	u.pending = action
	u.input.SetText("")
	if action == "open" {
		u.submit()
		return
	}
	u.layout()
}

func (u *inboxUI) cancel() {
	if u.busy {
		return
	}
	u.pending = ""
	u.layout()
}

func (u *inboxUI) submit() {
	if u.busy || u.offline || u.pending == "" {
		return
	}
	message := strings.TrimSpace(u.input.GetText())
	if (u.pending == "answer" || u.pending == "revise") && message == "" {
		u.footer.SetText(" 本文を入力してください")
		u.app.SetFocus(u.input)
		return
	}
	row := u.items[u.list.GetCurrentItem()]
	if itemID(row) != u.expanded {
		return
	}
	block, _ := row["block"].(string)
	u.busy = true
	u.send(inboxAction{u.expanded, block, u.pending, message})
	u.pending = ""
	u.footer.SetText(" 処理中…")
}

func (u *inboxUI) key(e *tcell.EventKey) *tcell.EventKey {
	key := e.Key()
	if key == tcell.KeyCtrlC {
		return e
	}
	if u.busy {
		return nil
	}
	focus := u.app.GetFocus()
	if key == tcell.KeyEscape {
		switch {
		case u.pending != "":
			u.cancel()
		case u.expanded != "":
			u.expanded = ""
			u.layout()
		case !u.compact:
			u.toggleInbox()
		}
		return nil
	}
	if key == tcell.KeyPgUp || key == tcell.KeyPgDn {
		if u.expanded != "" {
			u.details.InputHandler()(e, nil)
			return nil
		}
	}
	if focus == u.input && key != tcell.KeyTab && key != tcell.KeyBacktab {
		return e
	}
	if key == tcell.KeyRune {
		switch e.Rune() {
		case 'q':
			if u.pending == "" {
				u.app.Stop()
			}
			return nil
		case 'i':
			u.toggleInbox()
			return nil
		case 'j':
			key = tcell.KeyDown
		case 'k':
			key = tcell.KeyUp
		case ' ':
			return tcell.NewEventKey(tcell.KeyEnter, 0, 0)
		default:
			if !u.compact && e.Rune() >= '1' && e.Rune() <= '9' {
				u.toggleRow(int(e.Rune() - '1'))
			}
			return nil
		}
	}
	if u.compact {
		return e
	}
	switch key {
	case tcell.KeyTab, tcell.KeyBacktab, tcell.KeyLeft, tcell.KeyRight:
		n := len(u.controls)
		i := slices.Index(u.controls, focus)
		step := 1
		if key == tcell.KeyBacktab || key == tcell.KeyLeft {
			step = -1
		}
		u.app.SetFocus(u.controls[(i+step+n)%n])
		return nil
	case tcell.KeyUp, tcell.KeyDown, tcell.KeyHome, tcell.KeyEnd:
		if u.pending != "" || focus == u.details {
			return tcell.NewEventKey(key, 0, 0)
		}
		u.expanded = ""
		u.layout()
		return tcell.NewEventKey(key, 0, 0)
	}
	return e
}
