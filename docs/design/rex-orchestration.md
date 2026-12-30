# Rex で複数のエージェントに作業を依頼する設計案

人間は Rex の `home` セッションで作業を依頼し、質問や承認依頼に答える。
新たに常駐させるのはローカルコンテナの MCP サーバーだけとする。
Mac では Rex の Lua と各 CLI のフックを必要なときに実行する。
技術スタック、API、データの保存方法は[詳細設計案](rex-orchestration-implementation.md)にまとめた。

## 構成概要

`home` の一方のペインで **オーケストレーター** に指示し、もう一方の **Inbox** で人間の判断が必要な依頼を開く。
作業場所は [rex-workspaces](https://github.com/babarot/rex-workspaces) に合わせて、リポジトリごとにセッションを1つ、タスクごとにタブと Git worktree を1つずつ用意する。
オーケストレーターと各担当は Codex CLI または Claude Code の標準の対話画面を使う。

```mermaid
flowchart TB
    subgraph Mac["Mac 上の Rex"]
        subgraph Home["home セッション"]
            O["オーケストレーター"]
            I["Inbox"]
        end
        subgraph Repo["リポジトリごとのセッション"]
            W["担当 CLI<br/>タスクごとのタブ"]
        end
        O --> K["rex-agent hook"]
        W --> K
        K -->|起動| L["Rex の Lua"]
        L --> G["rex-agent worktrees"]
        G -->|起動| W
        I -->|ペインを選択| R["Rex CLI"]
    end
    subgraph Container["ローカルコンテナ"]
        S["MCP サーバー"]
        S --> D[("SQLite")]
    end
    O -->|MCP| S
    W -->|MCP| S
    K -->|HTTP API| S
    I -->|HTTP API| S
```

矢印は呼び出す側から利用する機能へ向かう。コンテナへの接続は Mac 側から始める。

| 構成要素 | 担当する処理 |
| - | - |
| Rex の Lua アクション | 起動先と CLI を選ぶ。人間が指定したときだけ表示を切り替える |
| `rex-agent worktrees` | worktree を管理し、セッションやタブを開いて CLI を起動する |
| `rex-agent hook` | 起動や応答の終了をサーバーに伝える。通知があれば該当する会話に届ける |
| Inbox | 依頼の詳細を表示し、人間の回答をサーバーに送る |
| MCP サーバー | タスク、通知先、提出内容、回答を保存し、依頼ごとに回答者と対象を検証する |

エージェントは Streamable HTTP で MCP ツールを呼び出す。
この設計で追加するツールは `assign`、`ask`、`submit`、`receive`、`resolve` の5つとする。
フックと Inbox は同じサーバーの HTTP API を使う。
サーバーと Mac 側の起動処理を [agents/mcp](../../agents/mcp/) に置く。
SQLite のデータは Docker の名前付きボリュームに残す。[^codex-mcp][^claude-mcp][^storage]

サーバーの公開範囲は Mac 内に限定し、OrbStack の LAN 公開設定も確認する。
サーバーは接続元を認証し、受け取った `Origin` を検証する。
人間用の認証情報は Inbox だけで使う。
コンテナには Mac の作業ディレクトリや Rex の制御ソケットをマウントしない。[^orb][^transport]

## タスクの起動から完了まで

オーケストレーターは依頼のたびに Mac の `ghq list --vcs git` で候補を検索する。
候補が複数あれば人間に確認し、選んだ相対パスを MCP ツール `assign` の `repo` に指定する。
`PreToolUse` は登録前に対象を照合する。
`PostToolUse` は登録後にもう一度確認し、起動権を取得できた場合に `rex do new_session` を呼ぶ。
`project` には Mac で解決した絶対パス、`agent` には `codex` または `claude` を渡す。
[new_session](../../rex/sessions.lua) は `run_id` を [rex-agent worktrees](../../agents/mcp/cmd/rex-agent/worktrees.go) に渡す。
同じリポジトリの担当用セッションがあれば `rex run` でタブを追加する。
手動での起動手順と [既存のフック](../../rex/setup.lua) は維持する。[^workspaces][^codex-hooks][^claude-hooks][^ghq]

```mermaid
sequenceDiagram
    actor H as 人間
    participant O as オーケストレーター
    participant R as Rex の Lua
    participant W as 担当 CLI
    participant S as MCP サーバー
    H->>O: 作業を依頼
    O->>O: ghq で検索し、登録前に対象を確認
    O->>S: assign で相対パスと作業内容を登録
    S-->>O: 実行 ID と相対パス
    O->>O: PostToolUse で ghq の一覧と再照合
    O->>S: 起動権を要求
    S-->>O: 初回のみ起動を許可
    O->>R: new_session
    R->>W: 専用のタブで起動
    W->>S: SessionStart で会話を登録
    W->>S: submit で成果物と検証結果を提出
    W->>S: Stop で応答の終了を報告
    Note over O,S: オーケストレーターに検証依頼を通知
    O->>S: 提出内容を取得して検証結果を登録
    alt 条件を満たす
        H->>S: Inbox で提出内容を確認
        H->>S: 承認または差し戻し
    else 条件を満たさない
        S->>S: 修正依頼を保存
    end
    alt 承認済み
        Note over O,S: オーケストレーターに完了を通知
        O-->>H: 作業結果を報告
    else 修正が必要
        Note over W,S: 担当の会話に修正理由を通知
    end
```

各 CLI のフックによる通信は起動元の CLI の列に含める。

サーバーは起動ごとに **実行 ID** を発行する。
`PostToolUse` フックはこの ID でサーバーに起動の可否を一度照会し、重複した要求なら処理を終える。
Lua は実行 ID を環境変数で担当 CLI に渡し、タスクを取得する初期指示を起動引数に指定する。
`SessionStart` フックは実行 ID、ペイン ID（`REX_BLOCK`）、CLI の種類と会話 ID をサーバーに登録する。
`home` のオーケストレーターも起動時に通知先を登録する。

`Stop` は CLI が応答を終えようとしたときに動く。
サーバーは同じ実行 ID で `submit` とその後の `Stop` がそろったら検証を依頼する。
人間が最新の有効な提出を承認した時点でタスクを完了とする。
[ソフトウェアファクトリー](software-factory.md) の方針に合わせて、承認とリリースの判断は分ける。[^codex-hooks][^claude-hooks]

## 待機中の会話への通知

サーバーは質問、検証依頼、回答を宛先の会話ごとに保存する。
通知にはイベント ID と取得手順だけを含める。
エージェントは `receive` で自分宛ての内容を取得し、`resolve` で処理結果を返す。
通知が重複しても処理済みのイベントは返さない。

**Codex CLI** への通知には `codex queue` を使う。
送信するのは、質問や提出を報告した `Stop` フック、`resolve` の結果を受け取った `PostToolUse` フック、人間の回答を登録した Inbox のいずれかである。
通知が必要な場合に限り、サーバーが返す宛先の UUID を `--thread` に指定し、`--message` で通知を渡す。
待機中の Codex CLI 0.179.0 では別セッションの `Stop` フックからの通知で新しいターンが始まることを確認した。[^queue][^probe]

**Claude Code** では `Stop` での状態報告とは別に、受信側の `Stop` に `asyncRewake` を設定したフックを登録する。
このフックは HTTP API で自分宛ての通知を一度だけ待つ。
通知が届いたらイベント ID と取得手順を標準エラー出力に書き、終了コード 2 で会話を再開する。
待ち時間が過ぎたらフックを終了し、次の入力か再開まで通知をサーバーに残す。[^claude-hooks]

`init.lua` では `rex.on` によるイベント監視や `rex.every` による定期実行ができない。
監視用の Lua スクリプトは常駐させず、次の `SessionStart` または `UserPromptSubmit` で未処理の依頼を確認する。
入力中の文章や許可画面に干渉しないよう、`rex send` と `rex send-key` による自動入力は行わない。[^lua][^send][^codex-hooks][^claude-hooks]

## 実行許可の承認と拒否

Inbox からの実行許可は人間用の操作をエージェントから分離できた段階で有効にする。
それまでは元の CLI で人間が判断する。
有効にした後は同期の `PermissionRequest` フックで扱う。
Inbox に依頼元、作業ディレクトリ、操作の内容と理由を表示する。
人間の回答は同じ HTTP リクエストへの応答として元のフックに返す。
エージェント用の `resolve` では実行許可や成果物の承認を受け付けない。

```mermaid
sequenceDiagram
    participant C as 標準 CLI
    participant K as 同期フック
    participant S as MCP サーバー
    actor H as 人間
    C->>K: PermissionRequest
    K->>S: 許可を照会し応答を待つ
    H->>S: Inbox で依頼の詳細を取得
    alt 期限内に回答
        H->>S: 今回だけ許可または拒否
        S->>S: 回答者と依頼 ID を検証して記録
        S-->>K: 決定を返す
        K-->>C: allow または deny
    else 回答期限を超過
        S-->>K: 依頼を失効
        K-->>C: deny
    end
```

回答期限はフックのタイムアウトより短くする。
途中で接続が切れたらサーバーは依頼を失効させ、Inbox に「要確認」と表示する。
Claude Code のサンドボックス内からの通信許可には `PermissionRequest` が発火しない。
`Notification` の `permission_prompt` や Rex の `blocked` で待機に気付いたら、元のペインを開いて直接回答する。[^codex-hooks][^claude-hooks][^rex]

## 仕様の質問と差し戻し

担当は `ask` で質問を登録し、応答を終える。
サーバーは担当の `Stop` を受け取ったらオーケストレーターに質問を回す。
オーケストレーターは合意済みの仕様に基づいて回答できる場合に根拠を添えて答え、新たな判断が必要な場合は人間に尋ねる。

```mermaid
sequenceDiagram
    participant W as 担当 CLI
    participant S as MCP サーバー
    participant O as オーケストレーター
    actor H as 人間
    W->>S: ask で質問を登録
    W->>S: Stop
    Note over S,O: 質問を通知
    O->>S: receive で質問を取得
    alt 合意済み
        O->>S: resolve で回答と根拠を登録
    else 未決
        O->>S: resolve で人間に判断を依頼
        H->>S: Inbox で質問を確認して回答
    end
    S->>S: 回答を依頼元の会話にひも付ける
    Note over W,S: 担当の会話に回答を通知
    W->>S: receive で回答を取得
    W->>W: 同じ worktree で作業を再開
```

レビューで差し戻す場合も、元の会話に修正理由を届ける。
サーバーは提出ごとに差分と検証結果を保存し、提出 ID を発行する。
差し戻した提出への承認は無効とし、再提出には新しい ID を割り当てる。

## 通知の失敗と再起動への対応

| 状況 | 対応 |
| - | - |
| タブの起動を確認できない | Inbox に「要確認」と表示する。再試行前に Rex で既存のタブを確認する |
| 質問も提出もなく担当の応答が終了した | 作業中のタスクを「要確認」とし、担当に状況を尋ねる |
| 通知を受け取れない | Inbox に未処理の依頼を残す。急ぐ場合は人間が対象ペインを開く |
| 同じ依頼に複数の回答が届いた | サーバーは有効な依頼 ID に対する最初の回答だけを採用する |
| コンテナを再起動した | 保存済みの質問とレビューを復元する。切断された実行許可には再申請を求める |

試作では待機中の Claude Code への通知を検証する。
両 CLI で入力中の文章を保持できるか、フックの期限切れ後に依頼を再取得できるかも確認する。
同じ OS ユーザーで動くエージェントから人間用の承認操作を制限できるかも検証する。

[^workspaces]: [rex\-workspaces のレイアウトとスクリプトからの起動](<https://github.com/babarot/rex-workspaces/blob/main/docs/reference.md#scripting>)
[^codex-hooks]: [Codex Hooks](<https://developers.openai.com/codex/hooks>)
[^queue]: [Codex CLI の codex queue](<https://developers.openai.com/codex/cli/reference#codex-queue>)
[^claude-hooks]: [Claude Code Hooks reference](<https://code.claude.com/docs/en/hooks>)
[^rex]: [Rex Program Status Protocol](<https://www.superlogical.com/rex/docs/build/program-status>)
[^send]: Rex 1\.0\.1 の rex send \-\-help と rex send\-key \-\-help
[^codex-mcp]: [Codex の MCP 接続設定](<https://developers.openai.com/codex/mcp>)
[^claude-mcp]: [Claude Code の MCP 接続設定](<https://code.claude.com/docs/en/mcp>)
[^orb]: [OrbStack のポート公開設定](<https://docs.orbstack.dev/docker/network>)
[^transport]: [MCP の Streamable HTTP と接続時の検証](<https://modelcontextprotocol.io/specification/2025-06-18/basic/transports>)
[^storage]: [Docker のボリュームとデータの保持](<https://docs.docker.com/engine/storage/volumes/>)
[^lua]: [Rex Lua API で関数を利用できる場所](<https://www.superlogical.com/rex/docs/reference/lua#where-each-function-works>)
[^probe]: Rex 1\.0\.1 と Codex CLI 0\.179\.0 での実測。送信側の Stop と受信側の task\_started を2回照合した
[^ghq]: Mac 上の ghq 1\.7\.1 の ghq list \-\-help と ghq root \-\-all の実行結果

## 参考情報

- [Codex Hooks](<https://developers.openai.com/codex/hooks>)
- [Claude Code Hooks reference](<https://code.claude.com/docs/en/hooks>)
