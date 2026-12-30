import fcntl
import json
import os
import re
import subprocess
import sys
import time
import uuid
from pathlib import Path


REX = os.environ["REX_EXECUTABLE"]
UNDO_SECONDS = 600
SESSION_ID = re.compile(r"session:[a-zA-Z0-9-]+")


def run(args, cwd=None):
    result = subprocess.run(args, cwd=cwd, capture_output=True, text=True)
    if result.returncode:
        raise RuntimeError(result.stderr.strip() or f"{args[0]} failed")
    return result.stdout.rstrip("\n")


def save(path, record):
    pending = path.with_suffix(".tmp")
    pending.write_text(json.dumps(record))
    pending.replace(path)


def repository_root(project):
    result = subprocess.run(
        ["git", "rev-parse", "--show-toplevel"],
        cwd=project,
        env={**os.environ, "LC_ALL": "C"},
        capture_output=True,
        text=True,
    )
    if result.returncode == 0:
        return Path(result.stdout.rstrip("\n"))

    # .git が残っている場合は、壊れたリポジトリを通常のディレクトリとして扱わない。
    if result.returncode == 128 and result.stderr.startswith("fatal: not a git repository"):
        for directory in (project, *project.parents):
            try:
                (directory / ".git").lstat()
            except FileNotFoundError:
                continue
            break
        else:
            return None
    raise RuntimeError(result.stderr.strip() or "Could not determine the Git repository")


def start_session(project, cwd, agent, branch=None):
    args = [REX, "new", "--cwd", str(cwd)]
    if branch:
        args.extend(["--window", branch])
    if not project.name.startswith("-"):
        args.append(project.name[:128])
    if agent != "shell":
        # GitHub の認証情報を渡す zsh 関数を使うため、対話シェルで起動する。
        args.extend(["--shell=none", "--", "/bin/zsh", "-ilc", agent])
    return run(args)


def remove(root, branch):
    checkout = root / ".worktrees" / branch
    if not checkout.is_dir() or checkout.resolve() != checkout:
        return False
    if run(["git", "rev-parse", "--show-toplevel"], checkout) != str(checkout):
        return False
    common_dir = ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"]
    if run(common_dir, checkout) != run(common_dir, root):
        return False
    if run(["git", "branch", "--show-current"], checkout) != branch:
        return False
    status = ["git", "status", "--porcelain", "--ignored=matching", "--untracked-files=all"]
    if run(status, checkout):
        return False
    run(["git-wt", "--nocd", "--basedir", ".worktrees", "-d", branch], root)
    return not checkout.exists()


def agent_command(agent, run_id):
    return [
        "--shell=none", "--",
        sys.executable, os.environ["REX_AGENT_SCRIPT"], agent, run_id,
    ]


def managed_session(state, root, cwd, branch, agent, run_id):
    # 同じリポジトリへの同時依頼でも最初のセッションを共有する。
    with (state / "agent.lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        active = {s["session_id"] for s in json.loads(run([REX, "ls", "--json"]))["sessions"]}
        for path in state.glob("rex-*.json"):
            record = json.loads(path.read_text())
            if (record.get("managed") and record["root"] == str(root)
                    and record["session"] in active):
                session = record["session"]
                run([REX, "run", "-s", session, "--cwd", str(cwd), "--focus=false",
                     "--label", branch, *agent_command(agent, run_id)])
                break
        else:
            label = root.name[:128] if not root.name.startswith("-") else "repo"
            session = run([REX, "new", "--cwd", str(cwd), "--window", branch,
                           label, *agent_command(agent, run_id)])
        if not SESSION_ID.fullmatch(session):
            raise RuntimeError(f"Missing session for {branch}")
        save(state / f"{branch}.json", {"root": str(root), "session": session, "managed": True})
        return session


def find_home(state, sessions):
    # セッション名は CLI のフックで変わることがある。
    record = state / "home.json"
    if record.exists():
        session = json.loads(record.read_text())["session"]
        if any(s["session_id"] == session for s in sessions):
            return session
    return None


def home_session(state, project, agent):
    state.mkdir(mode=0o700, parents=True, exist_ok=True)
    with (state / "agent.lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        # 選択画面を開いている間に別の起動が完了した場合も再利用する。
        sessions = json.loads(run([REX, "ls", "--json"]))["sessions"]
        session = find_home(state, sessions)
        if session:
            return session
        if any(s.get("label") == "home" for s in sessions):
            raise RuntimeError("A separate session named home is already open")
        run([sys.executable, os.environ["REX_AGENT_SCRIPT"], "check"])
        session = run([REX, "new", "home", "--cwd", str(project.resolve(strict=True)),
                       *agent_command(agent, "home")])
        if not SESSION_ID.fullmatch(session):
            raise RuntimeError("Missing home session ID")
        save(state / "home.json", {"session": session})
        run([REX, "run", "-s", session, "--split=right", "--focus=false",
             "--label", "Inbox", *agent_command("inbox", "home")])
        return session


def create(state, project, agent, run_id=None):
    if agent not in ("codex", "claude", "shell"):
        raise ValueError("Choose codex, claude or shell")
    project = Path(project)
    if not project.is_absolute():
        raise ValueError("Expected an absolute project path")
    if run_id:
        if agent == "shell":
            raise ValueError("Choose codex or claude for managed tasks")
        if run_id == "home":
            print(home_session(state, project, agent))
            return
        if str(uuid.UUID(run_id)) != run_id:
            raise ValueError("Invalid run ID")
    project = project.resolve(strict=True)
    source = repository_root(project)
    if source is None:
        if run_id:
            raise ValueError("Managed tasks require a Git repository")
        print(start_session(project, project, agent))
        return

    head = run(["git", "rev-parse", "--verify", "HEAD"], source)
    listing = run(["git", "worktree", "list", "--porcelain", "-z"], source)
    root = Path(listing.split("\0", 1)[0].removeprefix("worktree "))
    branch = "rex-" + uuid.uuid4().hex
    checkout = root / ".worktrees" / branch
    cwd = checkout / project.relative_to(source)
    state.mkdir(mode=0o700, parents=True, exist_ok=True)
    try:
        run(["git-wt", "--nocd", "--basedir", ".worktrees", branch, head], root)
        if not cwd.is_dir():
            raise RuntimeError(f"Project is missing from the checkout: {cwd}")
        if run_id:
            print(managed_session(state, root, cwd, branch, agent, run_id))
            return
        session = start_session(project, cwd, agent, branch)
    except (OSError, RuntimeError):
        remove(root, branch)
        raise

    if not SESSION_ID.fullmatch(session):
        raise RuntimeError(f"Cannot identify the new session for {checkout}")
    save(state / f"{branch}.json", {"root": str(root), "session": session})
    print(session)


def cleanup(state):
    records = list(state.glob("rex-*.json"))
    if not records:
        return
    sessions = json.loads(run([REX, "ls", "--json"]))["sessions"]
    active = {session["session_id"] for session in sessions}
    now = time.time()
    for path in records:
        if not re.fullmatch(r"rex-[0-9a-f]{32}", path.stem):
            continue
        try:
            record = json.loads(path.read_text())
            if not SESSION_ID.fullmatch(record["session"]):
                continue
            if record["session"] in active:
                if "closed_at" in record:
                    del record["closed_at"]
                    save(path, record)
            elif "closed_at" not in record:
                # Rex で閉じたセッションを復元できる間は、worktree を残す。
                record["closed_at"] = now
                save(path, record)
            elif now - record["closed_at"] >= UNDO_SECONDS:
                if remove(Path(record["root"]), path.stem):
                    path.unlink()
        except (OSError, ValueError, KeyError, RuntimeError) as error:
            print(f"{path}: {error}", file=sys.stderr)


if __name__ == "__main__":
    state = Path(sys.argv[1])
    try:
        if sys.argv[2] == "cleanup":
            cleanup(state)
        elif sys.argv[2] == "find-home":
            sessions = json.loads(run([REX, "ls", "--json"]))["sessions"]
            print(find_home(state, sessions) or "")
        else:
            create(state, *sys.argv[3:])
    except (OSError, ValueError, RuntimeError) as error:
        sys.exit(str(error))
