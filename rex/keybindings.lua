-- client は Mac のウィンドウと表示設定を操作する。
rex.bind("ctrl+g", "client.visibility.toggle")
rex.bind("ctrl+t>n", "client.window.new")
rex.bind("ctrl+t>w", "client.close")
rex.bind("ctrl+t>x", "client.close")

rex.bind("ctrl+t>shift+=", "client.font.increase")
rex.bind("ctrl+t>-", "client.font.decrease")
rex.bind("ctrl+t>0", "client.font.reset")

rex.bind("ctrl+t>,", "client.settings")
rex.bind("ctrl+t>shift+,", "client.config.reload")

-- session は一つの作業に関わるタブをまとめる。
rex.bind("cmd+n", "new_session")
rex.bind("ctrl+t>j", "new_session")
-- 管理用セッションが起動済みなら同じセッションに戻る。
rex.bind("ctrl+t>a", "new_session", {
  project = os.getenv("HOME") .. "/.local/share/rex/agent-home",
  run_id = "home",
})
rex.bind("ctrl+t>k", "find_session")
rex.bind("ctrl+t>i", "show_session_activity")
rex.bind("ctrl+t>u", "session.undo_close")

-- Rex の window は Mac アプリではタブとして表示される。
rex.bind("ctrl+t>c", "client.tab.new")
rex.bind("ctrl+t>l", "client.tab.next")
rex.bind("ctrl+t>h", "client.tab.previous")
rex.bind("ctrl+t>b", "client.tab.previous")

-- block はペインで動く端末を表す。
rex.bind("ctrl+t>s", "pane.split.right")
rex.bind("ctrl+t>shift+s", "pane.split.down")
rex.bind("ctrl+t>[", "pane.focus_previous")
rex.bind("ctrl+t>]", "pane.focus_next")

rex.bind("ctrl+t>y", "pane.copy")
rex.bind("ctrl+t>p", "pane.paste")
-- Ctrl+t を2回押すと、端末に Ctrl+t を1回送る。
rex.bind("ctrl+t>ctrl+t", "pane.send_key", { key = "ctrl+t" })
