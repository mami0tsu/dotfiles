package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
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

const clearInbox = "\033[2J\033[HInbox    "

func (c *client) inbox(in io.Reader, out io.Writer, interval time.Duration) error {
	token, err := c.token("inbox")
	if err != nil {
		return err
	}
	lines := make(chan string)
	done := make(chan struct{})
	defer close(done)
	scanner := bufio.NewScanner(in)
	go func() {
		defer close(lines)
		for scanner.Scan() {
			select {
			case lines <- scanner.Text():
			case <-done:
				return
			}
		}
	}()
	var previous []map[string]any
	redraw := true
	offline := false
	for {
		result, err := c.api(token, "inbox", nil)
		if err != nil {
			if !offline {
				fmt.Fprintln(out, clearInbox+"MCP サーバーに再接続中 / q で終了")
			}
			offline = true
		} else if redraw || offline || !reflect.DeepEqual(result.Items, previous) {
			previous = result.Items
			redraw, offline = false, false
			fmt.Fprintln(out, clearInbox+"番号で詳細を開く / q で終了")
			for i, row := range previous {
				id := row["request_id"]
				if id == "" {
					id = row["run_id"]
				}
				fmt.Fprintln(out, i, safe(row["repo"]), safe(row["kind"]), safe(id))
			}
			if len(previous) == 0 {
				fmt.Fprintln(out, "回答待ちの依頼はありません")
			}
		}
		select {
		case <-time.After(interval):
			continue
		case line, ok := <-lines:
			if !ok || strings.TrimSpace(line) == "q" {
				return nil
			}
			n, err := strconv.Atoi(strings.TrimSpace(line))
			if offline || err != nil || n < 1 || n > len(previous) {
				continue
			}
			c.details(token, previous[n-1], lines, out)
			redraw = true
		}
	}
}

func (c *client) details(token string, item map[string]any, lines <-chan string, out io.Writer) {
	for _, key := range slices.Sorted(maps.Keys(item)) {
		if value := item[key]; value != "" && value != float64(0) && value != nil {
			fmt.Fprintln(out, safe(key), safe(value))
		}
	}
	kind, _ := item["kind"].(string)
	block, _ := item["block"].(string)
	options := map[string][]string{"question": {"answer"}, "review": {"approve", "revise"}, "permission": {"deny"}}[kind]
	if block != "" {
		options = append(options, "open")
	}
	if len(options) == 0 {
		fmt.Fprint(out, "ペインが未登録です。Enter で戻る ")
		<-lines
		return
	}
	fmt.Fprint(out, strings.Join(options, " / "), " (Enter で戻る) > ")
	action := strings.TrimSpace(<-lines)
	if !slices.Contains(options, action) {
		return
	}
	if action == "open" {
		if err := c.openPane(block); err != nil {
			fmt.Fprintf(out, "ペインを開けません (%s)。Enter で戻る ", safe(err))
			<-lines
		}
		return
	}
	message := ""
	if action == "answer" || action == "revise" {
		fmt.Fprint(out, "回答または理由 > ")
		message = <-lines
		if strings.TrimSpace(message) == "" {
			return
		}
	}
	id, _ := item["request_id"].(string)
	result, err := c.api(token, "decisions", fields{"request_id": id, "action": action, "message": message})
	if err == nil {
		err = notify(result)
	}
	if err != nil {
		fmt.Fprintf(out, "回答または通知の結果を確認してください (%s)。Enter で再読込 ", safe(err))
		<-lines
	}
}
