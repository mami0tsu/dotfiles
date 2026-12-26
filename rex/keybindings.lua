rex.bind("ctrl+g", "client.visibility.toggle")
-- Ctrl+t を2回押すと、端末に Ctrl+t を1回送る。
rex.bind("ctrl+t>ctrl+t", "pane.send_key", { key = "ctrl+t" })

rex.bind("ctrl+t>u", "session.undo_close")
rex.bind("ctrl+t>y", "pane.copy")
rex.bind("ctrl+t>p", "pane.paste")
rex.bind("ctrl+t>n", "client.window.new")
rex.bind("ctrl+t>w", "client.close")
rex.bind("ctrl+t>x", "client.close")

rex.bind("ctrl+t>shift+=", "client.font.increase")
rex.bind("ctrl+t>-", "client.font.decrease")
rex.bind("ctrl+t>0", "client.font.reset")

rex.bind("ctrl+t>i", "show_work")
rex.bind("cmd+n", "new_work")
rex.bind("ctrl+t>j", "new_work")
rex.bind("ctrl+t>k", "find_work")

rex.bind("ctrl+t>c", "client.tab.new")
rex.bind("ctrl+t>l", "client.tab.next")
rex.bind("ctrl+t>h", "client.tab.previous")
rex.bind("ctrl+t>b", "client.tab.previous")

rex.bind("ctrl+t>s", "pane.split.right")
rex.bind("ctrl+t>shift+s", "pane.split.down")
rex.bind("ctrl+t>[", "pane.focus_previous")
rex.bind("ctrl+t>]", "pane.focus_next")

rex.bind("ctrl+t>,", "client.settings")
rex.bind("ctrl+t>shift+,", "client.config.reload")
