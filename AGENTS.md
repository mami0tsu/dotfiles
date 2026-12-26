# AGENTS.md

## ドキュメントを作成するとき

ドキュメントを作成するときは、必ず `authoring:workflow` skill を使う。

## Rex で作業セッションを作成するとき

Rex で新しい作業セッションを作るときは `rex do new_work` を使う。
Git リポジトリ内では、セッションごとに専用の worktree を作成する。
Git リポジトリ外では、指定したディレクトリでセッションを開始する。
`project` に作業ディレクトリの絶対パスを指定する。
`agent` には `codex`、`claude`、`shell` のいずれかを指定する。
