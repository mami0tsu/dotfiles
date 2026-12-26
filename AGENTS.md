# AGENTS.md

## ドキュメントを作成するとき

ドキュメントを作成するときは、必ず `authoring:workflow` skill を使う。

## Rex で作業セッションを作成するとき

Rex で新しい作業セッションを作るときは `rex do new_session` を使う。
`project` に作業ディレクトリの絶対パスを指定する。
`agent` には `codex`、`claude`、`shell` のいずれかを指定する。
