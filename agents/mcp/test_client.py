import io
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
import uuid

import client
import manage


class ClientTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.state = Path(temp.name)
        self.enterContext(patch.object(client, "STATE", self.state))
        self.enterContext(patch.dict(os.environ))
        self.run_id = str(uuid.uuid4())
        self.thread = str(uuid.uuid4())

    def test_claim_does_not_pass_secret_to_rex(self):
        result = {"token": "secret", "agent": "codex", "repo": "host/owner/test", "run_id": self.run_id}
        with patch.object(client, "api", return_value=result), patch("subprocess.run") as launch, \
                patch.object(client, "project_for", return_value=Path("/tmp/test")):
            launch.return_value.stdout = '{"session_id":"session:test"}'
            client.launch(self.run_id, result["repo"])
        self.assertEqual(launch.call_args.args[0], [
            client.REX, "--timeout", "30s", "do", "new_session", "project=/tmp/test", "agent=codex",
            f"run_id={self.run_id}", "--json",
        ])
        os.environ["REX_BLOCK"] = "block:worker"
        with patch("os.execv") as cli, patch.object(client, "api") as register:
            client.start("codex", self.run_id)
        register.assert_called_once_with("sessions", {
            "agent": "codex", "thread": "", "block": "block:worker"
        })
        self.assertFalse((self.state / self.run_id).exists())
        self.assertEqual(os.environ["REX_MCP_TOKEN"], "secret")
        self.assertNotIn("secret", str(cli.call_args))
        self.assertIn("hooks.PostToolUse", str(cli.call_args))

    def test_ghq_lookup_uses_current_list_and_exact_id(self):
        root = self.state.resolve()
        repo = "example.org/team/app"
        project = root / repo
        project.mkdir(parents=True)
        listed = f"{project}-other\n{root}/org/app\n"
        with patch("subprocess.check_output", side_effect=[
            listed, str(root), listed + str(project), str(root), f"{project}\ncommit",
            listed, str(root),
        ]):
            with self.assertRaises(ValueError):
                client.project_for(repo)
            self.assertEqual(client.project_for(repo), project)
            with patch.object(client, "api") as claim, self.assertRaises(ValueError):
                client.launch(self.run_id, repo)
            claim.assert_not_called()

    def test_ambiguous_ghq_roots_are_rejected(self):
        roots = [self.state.resolve() / name for name in ("one", "two")]
        repo = "example.org/team/app"
        for root in roots:
            (root / repo).mkdir(parents=True)
        with patch("subprocess.check_output", side_effect=[
            "\n".join(str(p / repo) for p in roots), "\n".join(map(str, roots))
        ]), self.assertRaises(ValueError):
            client.project_for(repo)

    def test_invalid_repo_denied_before_assign(self):
        for name in ("/tmp", "../app", "host/./app", "host//app", "host/app\n"):
            with self.subTest(name=name), patch("sys.stdout", new_callable=io.StringIO) as stdout:
                client.hook({"hook_event_name": "PreToolUse", "session_id": self.thread,
                             "tool_name": "mcp__rex__assign", "tool_input": {"repo": name}})
                self.assertEqual(json.loads(stdout.getvalue())["hookSpecificOutput"]["permissionDecision"],
                                 "deny")

    def test_claude_preserves_settings(self):
        (self.state / "home").write_text("token-value")
        (self.state / ".claude").mkdir()
        (self.state / ".claude/permissions.json").write_text('{"permissions":{"deny":["Bash"]}}')
        with patch("pathlib.Path.home", return_value=self.state), patch("os.execv") as cli:
            client.start("claude", "home")
        args = cli.call_args.args[1]
        settings = json.loads(args[args.index("--settings") + 1])
        self.assertEqual(settings["permissions"]["deny"], ["Bash"])
        self.assertEqual(settings["hooks"]["PreToolUse"][0]["matcher"], "^mcp__rex__assign$")
        self.assertIn("ghq list", args[-1])
        self.assertTrue(settings["hooks"]["Stop"][1]["hooks"][0]["asyncRewake"])
        self.assertNotIn("token-value", str(cli.call_args))

    def test_hook_uses_committed_result(self):
        event = str(uuid.uuid4())
        response = {"notify": {"agent": "codex", "thread": self.thread, "event_id": event}}
        data = {"session_id": self.thread, "hook_event_name": "PostToolUse",
                "tool_name": "mcp__rex__resolve", "tool_input": {"operation_id": "abc"},
                "tool_response": "do not pass this to the terminal"}
        with patch.object(client, "api", return_value=response) as api, patch("subprocess.run") as send:
            client.hook(data)
        api.assert_called_once_with("result?method=resolve&operation_id=abc")
        self.assertEqual(send.call_args.args[0][-4:],
                         ["--thread", self.thread, "--message", client.notice([event])])

    def test_unrelated_tool_cannot_launch(self):
        with patch.object(client, "api") as api:
            client.hook({"hook_event_name": "PostToolUse", "session_id": self.thread,
                         "tool_name": "mcp__other__assign"})
            api.assert_not_called()

    def test_inbox_reconnects_after_server_stop(self):
        (self.state / "inbox").write_text("test")
        with patch.object(client, "api", side_effect=[ConnectionRefusedError(), {"items": []}]), \
                patch("select.select", side_effect=[([], [], []), ([True], [], [])]), \
                patch("builtins.input", return_value="q"), patch("builtins.print") as output:
            client.inbox()
        self.assertIn("再接続中", output.call_args_list[0].args[0])
        self.assertIn("回答待ち", output.call_args.args[0])

    def test_start_without_repository_keeps_tokens_on_restart(self):
        self.enterContext(patch.object(manage, "STATE", self.state))
        self.enterContext(patch.object(manage, "WORKSPACE", self.state / "workspace"))
        self.enterContext(patch("os.umask"))
        run = self.enterContext(patch("subprocess.run"))
        for args in (["up"], ["down"], ["up"]):
            with patch("sys.argv", ["manage.py", *args]):
                manage.main()
        start, stop, restart = run.call_args_list[-3:]
        self.assertEqual(stop.args[0], ["docker", "compose", "down"])
        self.assertEqual(start.args[0], restart.args[0])
        self.assertFalse((self.state / "projects.json").exists())
        for key in ("HOME_HASH", "INBOX_HASH"):
            self.assertEqual(start.kwargs["env"][key], restart.kwargs["env"][key])

    def test_open_uses_attached_client_and_target_session(self):
        block = "block:" + self.thread
        os.environ["REX_BLOCK"] = "block:inbox"
        with patch("subprocess.check_output", side_effect=[
            "client:desk\n", '{"session_id":"session:target"}'
        ]) as read, patch("subprocess.run") as run:
            client.open_pane(block)
        self.assertIn("block:inbox", read.call_args_list[0].args[0])
        self.assertEqual(run.call_args_list[0].args[0],
                         [client.REX, "focus", "-s", "session:target", block])
        self.assertEqual(run.call_args_list[1].args[0],
                         [client.REX, "-C", "client:desk", "do", "session.select",
                          "session_id=session:target"])

    def test_open_avoids_ambiguous_client(self):
        os.environ["REX_BLOCK"] = "block:inbox"
        with patch("subprocess.check_output", return_value="a\nb\n"), patch("subprocess.run") as run:
            with self.assertRaises(RuntimeError):
                client.open_pane("block:" + self.thread)
            run.assert_not_called()


if __name__ == "__main__":
    unittest.main()
