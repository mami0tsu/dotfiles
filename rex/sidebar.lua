-- 左のサイドバーに作業状況をセッションごとにまとめて表示する。
rex.action{
  name = "show_session_activity",
  title = "Show Session Activity in Left Sidebar",
  run = function()
    rex.client.queue("client.setting.interface.toolbar.layout", { value = "left" })
    rex.client.queue("client.sidebar.activity.by_session")
  end,
}
