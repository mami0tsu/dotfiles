local commands = require("commands")

return function()
  local items = {}
  local seen = {}
  local function add(path, title)
    if path and path ~= "" and not seen[path] then
      seen[path] = true
      table.insert(items, {
        id = path,
        title = title,
        subtitle = path,
        icon = "folder",
      })
    end
  end

  local process = rex.block.call("com.superlogical.terminal", "process", {})
  if process then
    local foreground = process.foreground or {}
    local child = process.child or {}
    add(foreground.cwd or child.cwd, "Current directory")
  end
  add(os.getenv("HOME"), "Home")

  local repos = rex.exec({ commands.ghq, "list", "--full-path" })
  if not repos or not repos.ok then
    rex.log("warn", "Could not list ghq repositories")
    return items
  end
  -- リポジトリ内の複数のプロジェクトを個別に選べるよう、roots で各プロジェクトのルートを探す。
  local paths = rex.exec({
    commands.roots,
    "--root-file", ".git/config",
    "--root-file", "main.tf",
    "--depth", "5",
  }, { stdin = repos.stdout, timeout = 10 })
  -- roots が失敗したときは、ghq が返したリポジトリを候補にする。
  if not paths or not paths.ok then
    rex.log("warn", "Could not find project roots; using ghq repositories")
    paths = repos
  end
  -- Rex の選択画面に渡す候補は最大2000件とする。
  for path in paths.stdout:gmatch("[^\r\n]+") do
    if #items == 2000 then break end
    add(path, path:match("[^/]+$"))
  end
  return items
end
