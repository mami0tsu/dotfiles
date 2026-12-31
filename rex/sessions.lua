local projects = require("projects")
local commands = require("commands")

-- 同名のセッションを区別するため、セッション ID を使って切り替える。
local function select_session(id)
  rex.client.queue("session.select", { session_id = id })
end

local function worktree_session(argv)
  local result, err = rex.exec(argv, { timeout = 25 })
  if not result then error(err, 0) end
  if not result.ok then error(result.stderr, 0) end
  if result.stdout:match("^%s*$") then return nil end
  local id = result.stdout:match("^%s*(session:[%w%-]+)%s*$")
  if not id then error("Invalid Rex session ID", 0) end
  return id
end

rex.action{
  name = "new_session",
  title = "New Session",
  args = { project = "string?", agent = "string?", run_id = "string?" },
  run = function(ctx, args)
    local cwd = args.project or rex.ui.pick{
      title = "New Session · Directory",
      placeholder = "Search projects or enter an absolute path",
      allow_other = true,
      items = projects(),
    }
    if not cwd then return end
    if type(cwd) == "table" then cwd = cwd.text end

    local agent = args.agent
    local id
    if args.run_id == "home" and not agent then
      id = worktree_session({ commands.worktrees, "find-home" })
    end
    if not id and not agent then
      local items = {
        { id = "codex", title = "Codex", icon = "code" },
        { id = "claude", title = "Claude Code", icon = "code" },
      }
      if not args.run_id then
        table.insert(items, { id = "shell", title = "Shell", icon = "terminal" })
      end
      agent = rex.ui.pick{
        title = args.run_id == "home" and "Home · Orchestrator" or "New Session · Start",
        items = items,
      }
      if not agent then return end
    end
    if not id then
      local argv = { commands.worktrees, "create", cwd, agent }
      if args.run_id then table.insert(argv, args.run_id) end
      id = worktree_session(argv)
      if not id then error("Missing Rex session ID", 0) end
    end
    if ctx.origin == "key" or ctx.origin == "palette" then
      select_session(id)
    end
    return { session_id = id }
  end,
}

rex.action{
  name = "find_session",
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
