-- 左のサイドバーに作業状況をセッションごとにまとめて表示する。
rex.action{
  name = "show_work",
  title = "Show Work by Session",
  run = function()
    rex.client.queue("client.setting.interface.toolbar.layout", { value = "left" })
    rex.client.queue("client.sidebar.activity.by_session")
  end,
}
