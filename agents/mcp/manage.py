"""Start the local MCP service and open a managed Rex home session."""

import argparse
import hashlib
import os
from pathlib import Path
import secrets
import subprocess

from client import STATE, WORKSPACE, new_session


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("up", help="Build and start the local server")
    commands.add_parser("down", help="Stop the service, keeping SQLite and tokens")
    home = commands.add_parser("home", help="Open the orchestrator and Inbox in Rex")
    home.add_argument("agent", choices=["codex", "claude"], default="codex", nargs="?")
    args = parser.parse_args()
    if args.command == "home":
        print(new_session(WORKSPACE, args.agent, "home"))
        return

    os.umask(0o077)
    if args.command == "up":
        STATE.mkdir(parents=True, exist_ok=True, mode=0o700)
        WORKSPACE.mkdir(parents=True, exist_ok=True, mode=0o700)
    env = os.environ.copy()
    for role in ("home", "inbox"):
        path = STATE / role
        if args.command == "down":
            # Compose still interpolates required variables when stopping.
            env[role.upper() + "_HASH"] = "unused"
            continue
        if not path.exists():
            with path.open("x") as f:
                f.write(secrets.token_urlsafe(32))
        env[role.upper() + "_HASH"] = hashlib.sha256(path.read_bytes()).hexdigest()
    action = ["up", "-d", "--build"] if args.command == "up" else ["down"]
    subprocess.run(["docker", "compose", *action], cwd=Path(__file__).parent, env=env, check=True)


if __name__ == "__main__":
    main()
