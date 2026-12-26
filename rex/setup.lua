local commands = require("commands")

-- Rex の起動時と設定の再読み込み時に、Codex と Claude Code のスキルとフックを設定する。
local setup, err = rex.exec({
  commands.rex, "skill", "setup", "--session-naming",
  "--agent", "codex", "--agent", "claude",
}, { timeout = 10 })
if not setup then
  rex.log("error", "rex skill setup: " .. err)
elseif not setup.ok then
  rex.log("error", "rex skill setup failed (exit " .. setup.code .. "): " .. setup.stderr)
end
