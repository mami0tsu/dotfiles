# Rex で複数のエージェントに作業を依頼する設計

人間は Rex の `home` セッションで作業を依頼し、仕様の質問に答え、成果物を承認する。
コマンドの実行許可を求められたときは、対象の CLI で判断する。

連携用に常駐するのはローカルコンテナの MCP サーバーだけである。
[起動手順と詳細設計](rex-orchestration-implementation.md)に、設定やデータの保存先をまとめた。

## `home` の画面

左のペインで **オーケストレーター** に指示し、右の **Inbox** で人間の判断が必要な依頼を開く。

![Rex の home。左はオーケストレーターとの対話、右は Inbox で2番のレビューを開いた状態](rex-home.svg)

図は `home` の画面イメージで、依頼 ID と詳細の一部を省略している。
`i` キーを押すか Inbox の見出しをクリックすると、一覧を折りたたんで件数だけを表示できる。
一覧では矢印キーで依頼を選び、Enter で詳細を開閉する。
ボタンは Tab で選んで Enter で決定する。
マウスを使う場合は、依頼の行やボタンを直接クリックする。
詳しい操作は[Inbox の操作と実行許可の制約](rex-orchestration-implementation.md#inbox-の操作と実行許可の制約)を参照。

## 構成概要

リポジトリごとにセッションを1つ、タスクごとにタブと Git worktree を1つずつ用意する。

**担当エージェント**はオーケストレーターから依頼を受けて作業する。
オーケストレーターと担当エージェントには、それぞれ Codex CLI または Claude Code を選べる。
Mac 側の連携コマンド `rex-agent` は作業場所の準備、エージェントの起動、通知、Inbox の表示を受け持つ。
各エージェントは MCP サーバーに直接接続する。

```mermaid
flowchart TB
    subgraph Mac["Mac"]
        subgraph Home["Rex の home セッション"]
            O["オーケストレーター"]
            I["Inbox<br/>rex-agent inbox"]
        end
        subgraph Repo["リポジトリごとの Rex セッション"]
            W["担当エージェント<br/>タスクごとのタブ"]
        end
        O --> K["rex-agent hook"]
        W --> K
        K -->|依頼の確定後| L["Rex Lua<br/>new_session"]
        L --> G["rex-agent worktrees"]
        G -->|作成| T["Git worktree"]
        G -->|タブで起動| W
        I -->|open| R["Rex CLI"]
    end
    subgraph Container["ローカルコンテナ"]
        S["Go 製 MCP サーバー"]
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
利用するツールは `assign`、`ask`、`submit`、`receive`、`resolve` の5つである。
フックと Inbox は同じサーバーの HTTP API を使う。
サーバーと Mac 側の起動処理を [agents/mcp](../../agents/mcp/) に置く。
SQLite のデータは Docker の名前付きボリュームに残す。[^codex-mcp][^claude-mcp][^storage]

サーバーの公開範囲は Mac 内に限定し、OrbStack の LAN 公開設定も確認する。
サーバーは接続元を認証し、受け取った `Origin` を検証する。
オーケストレーター、Inbox、担当エージェントはそれぞれ別のトークンで接続する。
コンテナには Mac の作業ディレクトリや Rex の制御ソケットをマウントしない。[^orb][^transport]

## タスクの起動

オーケストレーターは依頼のたびに Mac の `ghq list --vcs git` で候補を検索する。
候補が複数あれば人間に確認し、選んだ相対パスを MCP ツール `assign` の `repo` に指定する。
`PreToolUse` は登録前に対象を照合する。
`PostToolUse` は登録後にもう一度確認し、起動権を取得できた場合に `rex do new_session` を呼ぶ。
`project` には Mac で解決した絶対パス、`agent` には `codex` または `claude` を渡す。
[new_session](../../rex/sessions.lua) は `run_id` を [rex-agent worktrees](../../agents/mcp/cmd/rex-agent/worktrees.go) に渡す。
`origin` の最新のデフォルトブランチを取得し、タスク専用の worktree を作る。
同じリポジトリの担当エージェントのセッションがあれば `rex run` でタブを追加する。
手動での起動手順と [既存のフック](../../rex/setup.lua) は維持する。[^codex-hooks][^claude-hooks][^ghq]

```mermaid
sequenceDiagram
    participant O as オーケストレーター
    participant K as rex-agent hook
    participant S as MCP サーバー
    participant R as Rex Lua
    participant G as rex-agent worktrees
    participant W as 担当エージェント
    O->>K: PreToolUse で ghq の登録先を照合
    O->>S: assign で依頼を登録
    S-->>O: タスク ID と実行 ID
    O->>K: PostToolUse で操作 ID を渡す
    K->>S: 操作 ID で確定結果を照会
    S-->>K: 実行 ID とリポジトリの相対パス
    K->>K: ghq で絶対パスを再確認
    K->>S: 実行 ID で起動権を取得
    S-->>K: 初回のみ担当エージェント用トークンを発行
    K->>R: rex do new_session
    R->>G: project、agent、run_id を渡す
    G->>G: origin の最新のデフォルトブランチから worktree を作成
    G->>W: 新規または既存のセッションにタブを開いて起動
    W->>S: SessionStart で会話とペインを登録
    W->>S: receive で指示と受け入れ条件を取得
    W->>S: resolve で受領を記録（ack）
```

サーバーは `assign` を確定するときに **実行 ID**（`run_id`）を発行する。
Rex の Lua はこの ID を `rex-agent worktrees` の引数に渡す。
起動処理は実行 ID を使って一時ファイルからトークンを読み、CLI の起動前にペイン ID（`REX_BLOCK`）を仮登録する。
`SessionStart` で会話 ID が加わると、サーバーは担当エージェントのトークンから実行を特定し、通知先を確定する。
`home` のオーケストレーターも起動時に通知先を登録する。

## 成果物のレビューと完了

担当エージェントが `submit` で提出した差分と検証結果は、次の `Stop` まで保留される。
`Stop` は CLI が応答を終えるときに動くフックである。
タスクが完了するのは、人間が Inbox で有効な提出を承認したときである。[^codex-hooks][^claude-hooks]

```mermaid
sequenceDiagram
    participant W as 担当エージェント
    participant S as MCP サーバー
    participant O as オーケストレーター
    participant I as Inbox
    actor H as 人間
    W->>S: submit で差分と検証結果を保存
    W->>S: Stop フックで応答の終了を報告
    S->>S: オーケストレーター宛てのイベントを保存
    O->>S: receive で提出内容と受け入れ条件を取得
    alt オーケストレーターが修正を求める
        O->>S: resolve で差し戻す（revise）
    else 人間に判断を求める
        O->>S: resolve で Inbox に回す（escalate）
        I->>S: レビュー依頼を取得
        H->>I: 提出内容を確認して判断
        I->>S: 承認（approve）または差し戻し（revise）
    end
    alt 承認
        S->>S: タスクを完了にして承認イベントを保存
        O->>S: receive で承認を取得し、resolve で受領
        O-->>H: 完了を報告
    else 差し戻し
        W->>S: receive で修正理由を取得し、resolve で受領
        W->>W: 同じ worktree で修正して再提出
    end
```

サーバーは提出ごとに差分と検証結果を保存し、新しい提出 ID を発行する。
差し戻しが確定した提出を後から承認できない。
[ソフトウェアファクトリー](software-factory.md) の方針に合わせて、承認とリリースの判断は分ける。

## 仕様の質問と回答

担当エージェントは `ask` で質問を登録し、応答を終える。
サーバーは担当エージェントの `Stop` を受け取ったらオーケストレーターに質問を回す。
オーケストレーターは合意済みの仕様に基づいて回答できる場合に根拠を添えて答え、新たな判断が必要な場合は人間に尋ねる。

```mermaid
sequenceDiagram
    participant W as 担当エージェント
    participant S as MCP サーバー
    participant O as オーケストレーター
    participant I as Inbox
    actor H as 人間
    W->>S: ask で質問を保存
    W->>S: Stop フックで応答の終了を報告
    O->>S: receive で質問を取得
    alt 合意済みの仕様で回答できる
        O->>S: resolve で回答（answer）
    else 人間の判断が必要
        O->>S: resolve で人間に依頼（escalate）
        I->>S: 質問を取得
        H->>I: 回答を入力
        I->>S: 依頼 ID と回答を送信（answer）
    end
    S->>S: 担当エージェント宛ての回答イベントを保存
    W->>S: receive で回答を取得
    W->>S: resolve で受領を記録（ack）
    W->>W: 同じ worktree で作業を再開
```

## 待機中の会話への通知

サーバーは質問、検証依頼、回答を宛先の実行 ID ごとに保存する。
通知にはイベント ID と取得手順だけを含める。
エージェントは `receive` で自分宛ての内容を取得し、`resolve` で処理結果を返す。
通知が重複しても処理済みのイベントは返さない。

**Codex CLI** への通知には `codex queue` を使う。
送信するのは、質問や提出を報告した `Stop` フック、`resolve` の結果を受け取った `PostToolUse` フック、人間の回答を登録した Inbox のいずれかである。
通知が必要な場合に限り、サーバーが返す宛先の UUID を `--thread` に指定し、`--message` で通知を渡す。
待機中の Codex CLI 0.179.0 では別セッションの `Stop` フックからの通知で新しいターンが始まることを確認した。[^queue][^probe]

**Claude Code** では `Stop` での状態報告とは別に、受信側の `Stop` に `asyncRewake` を設定したフックを登録する。
このフックは HTTP API で自分宛ての通知を最長40秒間、1回だけ待つ。
通知が届いたらイベント ID と取得手順を標準エラー出力に書き、終了コード 2 で会話の再開を要求する。
待ち時間が過ぎたらフックを終了し、次の入力か再開まで通知をサーバーに残す。
この経路は実機での確認が残っている。[^claude-hooks]

監視用の Lua スクリプトは常駐させず、次の `SessionStart` または `UserPromptSubmit` で未処理の依頼を確認する。
入力中の文章や許可画面に干渉しないよう、`rex send` と `rex send-key` による自動入力は行わない。[^lua][^send][^codex-hooks][^claude-hooks]

## コマンドの実行許可

コマンドの実行を許可するか拒否するかは、操作を要求した CLI の画面で決める。
現在の起動設定は `PermissionRequest` フックを登録しない。
Inbox の `approve` は成果物の承認に限られ、コマンドの実行権限を与えない。

同じ OS ユーザーで動くエージェントから Inbox の認証情報や画面にアクセスできるため、人間の操作だけを識別できない。
サーバーの実行許可 API は拒否と失効の検証に限って使う。
[起動設定](../../agents/mcp/cmd/rex-agent/launch.go)と[サーバーの判定処理](../../agents/mcp/internal/tasks/inbox.go)に、この制約を反映している。

## 通知の失敗と再起動への対応

| 状況 | 確認先と対応 |
| - | - |
| 担当エージェントのタブが開かない | 起動権が未取得の間と、取得から10秒を過ぎても会話が未登録の場合は Inbox に `attention` が表示される。再依頼の前に Rex でタブの有無を確認する |
| 担当エージェントが質問も提出もせずに応答を終えた | タスクは `interrupted` になる。Inbox では `attention` と表示されるので、ペインを開いて状況を確認する |
| 会話への通知を受け取れなかった | 宛先の CLI で `receive` を呼ぶ。次のセッション開始時や入力時にもフックが未処理のイベントを照会する |
| 同じ依頼に複数の回答が届いた | 最初の有効な回答だけが確定する。Inbox の一覧を再読込する |
| コンテナを再起動した | Inbox は再接続する。質問、提出内容、未処理のイベントは SQLite に残る |

[^codex-hooks]: [Codex Hooks](<https://developers.openai.com/codex/hooks>)
[^queue]: [Codex CLI の codex queue](<https://developers.openai.com/codex/cli/reference#codex-queue>)
[^claude-hooks]: [Claude Code Hooks reference](<https://code.claude.com/docs/en/hooks>)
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
