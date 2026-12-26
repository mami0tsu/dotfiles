local projects = require("projects")

-- 同名のセッションを区別するため、セッション ID を使って切り替える。
local function select_session(id)
  rex.client.queue("session.select", { session_id = id })
end

rex.action{
  name = "new_work",
  title = "New Session",
  args = { project = "string?", agent = "string?" },
  run = function(ctx, args)
    local cwd = args.project or rex.ui.pick{
      title = "New Session · Directory",
      placeholder = "Search projects or enter an absolute path",
      allow_other = true,
      items = projects(),
    }
    if not cwd then return end
    if type(cwd) == "table" then cwd = cwd.text end

    local agent = args.agent or rex.ui.pick{
      title = "New Session · Start",
      items = {
        { id = "codex", title = "Codex", icon = "code" },
        { id = "claude", title = "Claude Code", icon = "code" },
        { id = "shell", title = "Shell", icon = "terminal" },
      },
    }
    if not agent then return end

    local options = { cwd = cwd }
    if agent ~= "shell" then
      -- GitHub の認証情報を渡す zsh 関数を使うため、エージェントを対話シェルで起動する。
      options.command = { "/bin/zsh", "-ilc", agent }
      options.shell = "none"
    end
    local session, err = rex.call("session.create", {
      label = cwd:match("[^/]+$"),
      initial_windows = {
        {
          layout = rex.layout.block{
            flavor = "com.superlogical.terminal.shell",
            options = options,
          },
        },
      },
    })
    if not session then error(err, 0) end
    local id = session.session_id
    if ctx.origin == "key" or ctx.origin == "palette" then
      select_session(id)
    end
    return { session_id = id }
  end,
}

rex.action{
  name = "find_work",
  title = "Find Session",
  run = function()
    local result, err = rex.call("session.list")
    if not result then error(err, 0) end
    local items = {}
    -- Rex の選択画面に渡す候補は最大2000件とする。
    for _, session in ipairs(result.sessions) do
      if #items == 2000 then break end
      table.insert(items, {
        id = session.session_id,
        title = session.label,
        icon = "terminal",
      })
    end
    local id = rex.ui.pick{
      title = "Find Session",
      placeholder = "Search sessions",
      items = items,
    }
    if id then select_session(id) end
  end,
}
