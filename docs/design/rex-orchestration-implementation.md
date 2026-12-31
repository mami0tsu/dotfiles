# Rex とローカル MCP サーバーの詳細設計

[Rex での作業の流れ](rex-orchestration.md)に沿って、タスクの登録から人間の承認までを1つの Go サーバーで扱う。
Mac からの接続が切れても、質問や提出内容は SQLite に残る。
Rex の操作と CLI への通知は Mac 側で行う。

## 起動と停止

OrbStack を起動し、[Home Manager の Rex 設定](../../nix/home-manager/rex.nix)を反映する。
Home Manager は `rex-agent` と Lua の設定を配布する。
コマンドのソースを変更したときも設定を反映し直す。

サーバーの起動と停止、ターミナルからの `home` の起動方法は [Taskfile](../../taskfiles/mcp.yaml) に定義している。
Rex から操作する場合は[キーバインド](../../rex/keybindings.lua)を参照する。
リポジトリは作業を依頼するときに選ぶ。
サーバーを起動してから `ghq` に追加したリポジトリも選択できる。

`home` の新規作成時にオーケストレーターとして Codex か Claude Code を選ぶ。
管理対象の `home` が既に開いていれば、そのセッションを再利用する。
切り替えるときは作業を終え、`home` を閉じてから選び直す。
初回にフォルダやフックの信頼確認を求められたら、対象のリポジトリと[フックの処理](../../agents/mcp/cmd/rex-agent/hooks.go)を確認して判断する。

サーバーを停止しても名前付きボリュームと Mac の認証情報は残る。
開いたままの Inbox はサーバーの再起動後に再接続する。

## 技術スタックと依存関係

| 対象 | 採用技術 | 選定理由 |
| - | - | - |
| サーバー | Go 標準の `net/http` と [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk) | 1つのポートで MCP と通常の HTTP API を受け付ける |
| 永続化 | `database/sql` と `modernc.org/sqlite`[^sqlite] | CGO を無効にしたまま SQLite を組み込める |
| 実行環境 | Docker Compose と `gcr.io/distroless/static-debian13:nonroot` | 静的バイナリを非 root で起動できる |
| Mac 上の操作 | Rex の Lua と Go（`tview`、`tcell`） | worktree の管理、フック、Inbox を1つのコマンドで配布できる |

```mermaid
flowchart TB
    subgraph Mac["Mac"]
        C["標準 CLI"] --> H["rex-agent hook"]
        H -->|new_session| R["Rex Lua"]
        R --> W["rex-agent worktrees"]
        W --> C
        H --> Q["codex queue"]
        W --> I["rex-agent inbox"]
        I --> Q
    end
    subgraph Go["コンテナ内の Go サーバー"]
        A["net/http で認証"]
        A -->|/mcp| M["MCP Go SDK"]
        A -->|/v1| V["HTTP ハンドラー"]
        M --> S["タスクの状態と権限を検証"]
        V --> S
        S --> D[("SQLite")]
    end
    C -->|Streamable HTTP| A
    H -->|HTTP| A
    I -->|HTTP| A
```

[Mac 側のコマンド](../../agents/mcp/cmd/rex-agent/)は Inbox の描画と入力に `tview` と `tcell` を使う。
[go.mod](../../agents/mcp/go.mod) でバージョンを指定し、[Home Manager の設定](../../nix/home-manager/rex.nix)で依存パッケージのハッシュを固定する。
フックは必要なときだけコマンドを呼び出し、Inbox は専用のペインで動く。
Mac 側に連携用の常駐サービスは置かない。

| 呼び出し元 | `rex-agent` の引数 | 処理 |
| - | - | - |
| Taskfile | `up`、`down` | 認証情報を準備して Docker Compose で起動する。停止時はデータを残す |
| Taskfile | `home [CLI]` | `rex do new_session` に管理用のパスと CLI の種類を渡す |
| ターミナル | `check` | オーケストレーターと Inbox の認証を確認する |
| Rex の Lua | `worktrees <保存先> find-home`、`worktrees <保存先> create` | 管理セッションを検索し、必要に応じてセッションやタブを作成する |
| Rex のペイン | `codex <実行 ID>`、`claude <実行 ID>` | 実行 ID に対応するトークンを読み、MCP とフックの設定を付けて標準 CLI を起動する |
| 標準 CLI | `hook`、`hook wait` | イベントを報告し、通知を届ける。`wait` は Claude Code で使う |
| `home` の右ペイン | `inbox` | 依頼を表示し、回答を送信する |
| launchd | `worktrees <保存先> cleanup` | セッションの有無と worktree の状態を確認する |

[agents/mcp](../../agents/mcp/) の `cmd/server` で HTTP サーバーと DB を初期化する。
`internal/api` で MCP と HTTP API の入力を共通の Go の型に変換し、`internal/tasks` に状態の判定と SQL をまとめる。
SDK の `NewStreamableHTTPHandler` に `Stateless: true` を指定する。
作業の識別には再接続しても変わらない実行 ID を使う。[^sdk]

## セッションと worktree の管理

[Rex の Lua](../../rex/sessions.lua) は [Home Manager](../../nix/home-manager/rex.nix) が生成したラッパーを呼ぶ。
ラッパーは Rex の実行ファイルと Git、`git-wt` の検索パスを設定し、`rex-agent worktrees` に記録の保存先と操作名を順に渡す。
[worktree の管理処理](../../agents/mcp/cmd/rex-agent/worktrees.go)は従来の JSON 形式を読み取れる。

| 保存先 | 内容 |
| - | - |
| `~/.local/share/rex/agent-home` | オーケストレーターの作業ディレクトリ |
| `$XDG_STATE_HOME/rex/worktrees/home.json` | 表示名が変わっても `home` を再利用するためのセッション ID |
| `$XDG_STATE_HOME/rex/worktrees/rex-*.json` | リポジトリのルート、セッション ID、管理対象かどうか、セッションの消失を検知した時刻 |

担当エージェントの起動時に `origin` が公開する `HEAD` を毎回取得する。
この時点のデフォルトブランチの先端から `git-wt` でブランチと worktree を作る。
ローカルの `origin/HEAD` が古くても、リモート側のブランチ変更に追従できる。
`origin` が未設定の場合や取得に失敗した場合は起動を中止する。[^fetch]

手動で開く場合は選択した作業ツリーのローカルの `HEAD` を起点にする。
いずれも作成先はメインの作業ツリーの `.worktrees/` である。
メインの作業ツリーが同じで、管理対象のセッションが開いていれば、そこにタブを追加する。
手動で開いたセッションは担当エージェント用に再利用しない。

タスクの完了やタブの終了だけでは worktree を削除しない。
同じセッションで別のタスクが続いていれば、完了したタスクの worktree も残る。

launchd は60秒ごとに `cleanup` を呼び出す。
セッションが一覧から消えたことを検知すると、`closed_at` に時刻を記録する。
次の確認で同じセッションが復活していれば、この時刻を消す。
消失を検知してから10分以上たつと、管理対象のパス、Git リポジトリ、ブランチが記録と一致するか確認する。
変更や未追跡ファイル、Git の無視対象が残っていれば削除を見送る。

## コンテナの起動と永続化

Go のビルド用ステージで `CGO_ENABLED=0` を指定し、Linux 向けにビルドする。
実行用イメージにはバイナリとデータ用ディレクトリをコピーし、`ENTRYPOINT` に実行ファイルを配列で指定する。
依存モジュールは `go.mod` と `go.sum` で管理し、ベースイメージはダイジェストで固定する。[^image]

Compose で名前付きボリュームを `/data` にマウントする。
空のボリュームには Docker がイメージから実行ユーザー所有の `db` ディレクトリをコピーする。
サーバーは `/data/db/tasks.sqlite` を開き、`PRAGMA user_version` に応じて[移行用の SQL](../../agents/mcp/internal/tasks/migrations/)を順に実行する。
新規作成時はバージョン1から順に適用し、既存のバージョン1にはバージョン2への移行だけを適用する。[^storage]

[バージョン2への移行](../../agents/mcp/internal/tasks/migrations/002_task_status.sql)では `tasks.status` を次のように変換する。
質問やレビューの下書き、回答待ちの依頼、提出済みの差分、通知は引き継ぐ。

| バージョン1 | バージョン2 |
| - | - |
| `assigned` | `assigned` |
| `working`、`draft` | `started` |
| `waiting` | `blocked` |
| `attention` | `interrupted` |
| `done` | `completed` |

移行は1つのトランザクションで実行する。
未知の状態があれば変更をロールバックし、起動を中止する。
未対応のスキーマバージョンも起動時に拒否する。

コンテナ内では `:8080` で待ち受け、Compose で `127.0.0.1:8787:8080` に限定して公開する。
OrbStack の LAN 公開を無効にする。
`Host` は公開先に限定し、`Origin` があれば許可したローカルのオリジンと照合する。[^port][^orb][^transport]

[サーバー](../../agents/mcp/cmd/server/main.go)は `log/slog` の JSON ハンドラーで標準エラーにログを出力する。
[MCP ツールの呼び出し](../../agents/mcp/internal/api/api.go)ごとに、ツール名、呼び出し元、ステータス、所要時間を記録する。

## 実行の識別と認証

標準 CLI とフックが同じ実行の権限で接続できるように、両者で Bearer トークンを共有する。
サーバーはトークンから呼び出し元を特定し、操作ごとに権限を検査する。
オーケストレーターは作業を割り当てられるが、成果物を承認できない。
担当エージェントは自分宛てのイベントだけを取得できる。
Inbox 用のトークンで呼び出せるのは、一覧の取得と回答の登録だけである。

1人で使う Mac を前提に、認可サーバーの運用を省ける独自の認証方式を採用した。
この方式ではトークンに有効期限がなく、ローカルの HTTP 通信に TLS も使っていない。
トークンを入手したプロセスはそのトークンの権限で操作できる。
別のマシンや複数の利用者に公開する場合は、MCP の認可仕様に沿った OAuth と TLS を導入し、人間の承認操作をエージェントから分離する必要がある。[^auth][^bearer]

### トークンの受け渡し

サーバーの起動処理は `~/.local/state/rex-agents/` に `home` と `inbox` のトークンを作成し、次回から同じファイルを使う。
コンテナにはそれぞれの SHA-256 ハッシュを `HOME_HASH` と `INBOX_HASH` で渡す。
コンテナの設定にトークン本体を残さずに、受信したトークンのハッシュと照合できる。
Mac 側で `home` を新たに開くときは両方の接続を確認し、オーケストレーターと Inbox はそれぞれのトークンを読み込む。

オーケストレーターは `ghq list --vcs git` の出力にある相対パス全体をリポジトリ ID に使う。
`PreToolUse` は Mac 上で `ghq root --all` と `ghq list --vcs git --full-path` を照合する。
該当する Git リポジトリが1つに決まらない場合や、シンボリックリンクを経由する場合は依頼を拒否する。
`PostToolUse` は操作 ID で `assign` の確定結果を照会する。
結果に含まれる相対パスを `ghq` で再確認し、実行 ID を使って起動権を取得する。
サーバーは初回だけ担当エージェント用のトークンを発行し、ハッシュを実行 ID にひも付ける。
フックは `~/.local/state/rex-agents/<run_id>` に権限 `0600` でトークンを一時保存する。
`rex do new_session` に照合した絶対パス、CLI の種類、実行 ID を渡す。
担当エージェントの起動処理は一時ファイルを読み、ペインの仮登録が成功したらファイルを削除する。
環境変数 `REX_MCP_TOKEN` で標準 CLI の MCP 接続とフックにトークンを渡す。
Rex の起動コマンドが失敗したら一時ファイルを削除する。
同じ実行 ID で起動権を再取得できない。
タブの有無を確認し、必要なら新しい操作 ID で依頼し直す。[^codex-mcp][^claude-mcp][^ghq]

同じ OS ユーザーで動く CLI から Inbox の認証情報や操作画面にアクセスできると、役割ごとにトークンを分けても人間の判断を保証できない。
この試作は信頼できるローカル環境で使う。
成果物の承認からマージやリリースを自動実行しない。

## MCP ツールと HTTP API

`/mcp` は MCP の通信先で、`assign` や `resolve` はツール名である。
`/v1` は Mac 側の連携コマンドが呼ぶ HTTP API である。
リソースを作成または取得する操作には名詞を使い、標準の操作で表しにくい処理に限って個別の操作名を使う。[^api][^method]

現行の `/v1/launch` は起動権の取得、`/v1/stop` は応答終了の報告を表す。
どちらも操作名を使っており、後者はサーバーの停止と紛らわしい。
リソース名にそろえる場合は `POST /v1/launch-claims` と `POST /v1/turn-completions` が候補になる。
操作結果の照会も操作 ID をパスで指定する `GET /v1/operations/{operation_id}` にまとめられる。
以下の表には[実装済みのパス](../../agents/mcp/internal/api/api.go)を示す。

| MCP ツール | 呼び出せる役割 | 入力と結果 |
| - | - | - |
| `assign` | オーケストレーター | ghq の相対パス、CLI、指示、受け入れ条件を登録し、タスク ID、実行 ID、相対パス、CLI を返す |
| `ask` | 担当エージェント | 質問を保存し、依頼 ID を返す |
| `submit` | 担当エージェント | 差分と検証結果を保存し、提出 ID とレビューの依頼 ID を返す |
| `receive` | 両者 | 自分宛ての未処理イベントを取得する。イベント ID で絞り込める |
| `resolve` | 両者 | イベント ID と処理結果を受け取る。オーケストレーターは回答、差し戻し、人間への依頼を選べる。担当エージェントは受領だけを記録できる |

| HTTP API | 呼び出し元 | 処理 |
| - | - | - |
| `GET /v1/result` | `PostToolUse` | ツール名と操作 ID で自分の `assign` または `resolve` の確定結果を照会する |
| `POST /v1/launch` | `PostToolUse` | オーケストレーターに実行 ID ごとに一度だけ起動権を渡す |
| `POST /v1/sessions` | 起動処理と `SessionStart` | 担当エージェントのペインを仮登録する。会話 ID の登録時には未処理のイベント ID を返す |
| `POST /v1/stop` | `Stop` | トークンに対応する会話 ID を照合する。保留中の依頼があれば確定し、通知先とイベント ID を返す |
| `GET /v1/events` | 入力時のフック、Claude Code の待機処理 | 自分宛ての未処理 ID を返す。待ち時間に上限を設ける |
| `POST /v1/permissions` | 検証用（CLI からの呼び出しなし） | 拒否または期限切れを待つ。許可は返さない |
| `GET /v1/inbox` | Inbox | 未回答の依頼と要確認のタスクを取得する |
| `POST /v1/decisions` | Inbox | 依頼 ID と回答を受け取り、通知が必要なら宛先とイベント ID を返す |

変更を伴う MCP 呼び出しには再送時も同じ操作 ID を指定する。
サーバーは呼び出し元と操作 ID の組で重複を判定し、同じ内容には保存済みの結果を返す。
別の内容での再利用や失効した依頼への回答は競合として扱う。
HTTP では認証失敗に `401`、権限不足に `403`、競合に `409` を返す。

## SQLite のデータと更新条件

SQLite はテーブル名の単数形と複数形を規定していない。
このスキーマでは各テーブルを同じ種類のレコードの集合として扱い、複数形に統一する。[^table]

| テーブル | 保存する内容 | 更新条件 |
| - | - | - |
| `tasks` | リポジトリ、指示、受け入れ条件、現在の実行 ID | 最新の提出に対する人間の承認で完了する |
| `runs` | CLI、会話 ID、ペイン ID、起動権の取得時刻、担当エージェント用トークンのハッシュ | 担当エージェントの起動権は実行 ID ごとに1回だけ取得できる |
| `requests` | 質問、レビュー、実行許可の内容と状態、回答者、回答、期限 | 未回答の有効な依頼に一度だけ回答できる |
| `submissions` | 実行 ID、差分、検証結果 | 差し戻し後の再提出には新しい提出 ID と依頼 ID を割り当てる |
| `events` | 宛先の実行 ID、種別、対象 ID、処理日時 | 宛先と種別と対象 ID の組を一意にする |
| `operations` | 呼び出し元、操作 ID、入力のハッシュ、結果 | 同じ操作を再度実行しない |

単一コンテナで動かし、`SetMaxOpenConns(1)` で DB 接続を一本に絞る。
接続ごとに外部キー制約を有効にする。
状態の更新、操作結果の保存、イベントの追加は同じトランザクションで確定する。
人間の回答や HTTP 通信を待つ前に必ず接続を返す。

## タスクの状態遷移

[`tasks.status`](../../agents/mcp/internal/tasks/tools.go) はタスクの状態を表す。
`blocked` では回答や判断を待つ相手が決まっている。
`interrupted` では回答待ちの依頼がないため、担当エージェントの状況を確認する。

| `tasks.status` | 意味 | この状態になる条件 |
| - | - | - |
| `assigned` | 割り当て済み | `assign` でタスクを登録した。ペインの仮登録だけではこの状態が続く |
| `started` | 開始済み | 担当エージェントの会話を登録した。質問への回答後や差し戻し後もこの状態に戻る |
| `blocked` | 回答待ち | 質問またはレビュー依頼が確定し、オーケストレーターか人間の判断を待っている |
| `interrupted` | 中断 | 担当エージェントが質問も提出もないまま応答を終えた |
| `completed` | 完了 | 人間が Inbox で成果物を承認した |

```mermaid
stateDiagram-v2
    [*] --> assigned : assign
    assigned --> started : SessionStart
    started --> blocked : 下書きありで Stop
    started --> interrupted : 下書きなしで Stop
    interrupted --> started : ask または submit
    blocked --> started : answer または revise
    blocked --> completed : Inbox で approve
    completed --> [*]
```

### 質問とレビューの進み方

`ask` または `submit` を受け付けると、サーバーは質問や提出を下書きとして保存する。
`draft` は `requests.state` だけに記録する。
タスクが `interrupted` なら `started` に戻す。
1回の実行で同時に扱える質問またはレビューは合わせて1件である。

| 操作 | `tasks.status` | `requests.state` |
| - | - | - |
| 担当エージェントが `ask` または `submit` を呼ぶ | `started` | `draft` |
| 下書きがある状態で `Stop` が届く | `blocked` | `review` |
| オーケストレーターが `escalate` を選ぶ | `blocked` | `human` |
| 質問に答えるか成果物を差し戻す | `started` | `answer` または `revise` |
| 人間が成果物を承認する | `completed` | `approve` |

`requests.state` が `review` ならオーケストレーター、`human` なら人間が判断する。
`blocked` または `completed` のタスクに再び `Stop` が届いても、状態は変わらない。

## 待機中の会話への通知

Rex 1.0.1 の別々のセッションで Codex CLI 0.179.0 を動かした。
送信側の `Stop` から `codex queue` を呼ぶと、待機中の受信側が2回とも約8秒後に新しいターンを開始した。
非同期フックの `additionalContext` は単独ではターンを開始せず、最初のキュー通知と一緒に届いた。
2回目は通知で指定した識別子と応答が一致した。[^probe][^codex-hooks][^queue]

```mermaid
sequenceDiagram
    participant W as 送信元のフック
    participant S as Go サーバー
    participant D as SQLite
    participant C as 受信側の Codex
    W->>S: Stop で操作 ID と会話 ID を送信
    S->>D: 依頼を確定しイベントを保存
    D-->>S: コミット完了
    S-->>W: 会話 UUID とイベント ID
    W->>C: codex queue で取得手順を通知
    C->>S: receive で内容を取得
    S-->>C: 未処理の依頼
    C->>S: resolve で処理結果を登録
    S->>D: 処理日時と次の通知先を保存
```

`codex queue` の成功が示すのはキューへの登録までである。
`receive` で内容を読み出しても、`resolve` が成功するまでイベントは未処理のまま残す。
受信側は `SessionStart` と `UserPromptSubmit` で未処理 ID を照会し、通知の失敗に備える。
`resolve` 後の `PostToolUse` と Inbox も同じ送信処理を使い、質問や差分の本文はコマンド引数に含めない。

Claude Code では受信側の `Stop` に `asyncRewake` を設定する。
`rex-agent hook wait` が `GET /v1/events?wait=40` で最長40秒間待ち、通知があれば取得手順を標準エラーに書いて終了コード 2 を返す。
待ち時間が過ぎたら終了コード 0 で終える。
この経路は実機での確認が残っている。[^claude-hooks]

## Inbox の操作と実行許可の制約

[Inbox](../../agents/mcp/cmd/rex-agent/inbox_ui.go) は折りたたんでいる間も2秒ごとに一覧を取得する。
回答先を依頼 ID で識別するため、一覧の順序が変わっても入力中の回答は元の依頼に届く。
その依頼が一覧から消えた場合は、送信せずに入力欄を閉じる。

| 操作 | キーボード | マウス |
| - | - | - |
| 一覧を折りたたむ、または展開する | `i` | Inbox の見出しをクリック |
| 依頼の詳細を開閉する | `↑` `↓` または `j` `k` で選んで Enter | 依頼の行をクリック |
| 詳細をスクロールする | Page Up / Page Down | 詳細の上でホイールを回す |
| ボタンを押す | Tab または `←` `→` で選んで Enter | ボタンをクリック |
| 入力や確認を取り消す | Esc | 「キャンセル」をクリック |

質問には「回答」、レビューの修正依頼には「差し戻し」を選ぶ。
本文を入力して Enter を押すか、「送信」をクリックする。
成果物の「承認」と実行許可の「拒否」には確認画面があり、最初は「キャンセル」を選択している。
確定するには「承認を確定」または「拒否を確定」を選ぶ。

`attention` は Inbox で状況の確認を促す項目の種類である。
起動権が未取得の間と、取得から10秒を過ぎても会話が未登録の場合は、タスクを `assigned` のまま表示する。
作業中の応答が下書きのない状態で終了すると、タスクは `interrupted` になる。
どちらの場合も一覧には `attention` と表示し、詳細の `body` でタスクの状態を区別する。

担当エージェントの起動処理は CLI の起動前にペイン ID を仮登録する。
登録済みの依頼では「ペインを開く」で担当エージェントのタブに移動できる。
画面の切り替えには `home` を表示する Rex クライアントが1つだけ接続し、Remote Control が有効になっている必要がある。

試作では `PermissionRequest` フックを登録せず、実行許可は元の CLI で判断する。
`/v1/permissions` は拒否と失効の検証用で、許可を返さない。
サーバーは依頼を保存し、回答か45秒の期限まで待つ。
待機用チャネルの登録前に届いた回答を取りこぼさないよう、登録直後に DB の状態を読み直す。

サーバーは未回答かつ期限内の依頼だけを SQL で更新し、確定後に待機中のハンドラーに知らせる。
切断時とサーバーの再起動時には未回答の実行許可を失効させる。[^codex-hooks][^claude-hooks]

## 検証範囲

| 確認方法 | 確認できた範囲 |
| - | - |
| [Mac 側のテスト](../../agents/mcp/cmd/rex-agent/) | Rex の呼び出しを代替し、セッション再利用とフックを検証する。Git と `git-wt` は一時リポジトリで動かす |
| [Inbox のテスト](../../agents/mcp/cmd/rex-agent/inbox_ui_test.go) | 仮想端末でキー入力とクリックによる開閉、回答、承認、拒否を確認する。一覧の更新や再接続で回答先が変わらないことも検証する |
| [API のテスト](../../agents/mcp/internal/api/api_test.go)と[保存処理のテスト](../../agents/mcp/internal/tasks/store_test.go) | 依頼、質問、再提出、承認の流れと、起動権の重複取得や権限外の操作の拒否を確認する |
| [タスクの状態と移行のテスト](../../agents/mcp/internal/tasks/status_test.go) | 5状態の遷移、下書きの引き継ぎ、回答の再開、未知の状態に対するロールバックを確認する |
| Home Manager と Docker Compose | Nix でビルドした `rex-agent` のフックと Inbox API の認証をコンテナの再起動前後に確認した |

実際の Codex と Claude Code を組み合わせた依頼から承認までの通し検証は残っている。
特に Claude Code の待機中に通知が届く場合と、40秒を過ぎてから届く場合を分けて確認する。

[^fetch]: [Git の fetch と参照の更新](<https://git-scm.com/docs/git-fetch>)
[^auth]: [MCP の認可仕様](<https://modelcontextprotocol.io/specification/2025-11-25/basic/authorization>)
[^bearer]: [RFC 6750 の Bearer トークン保護要件](<https://www.rfc-editor.org/rfc/rfc6750#section-5>)
[^api]: [Google AIP-121 のリソース指向設計](<https://google.aip.dev/121>)
[^method]: [Google AIP-136 のカスタムメソッド](<https://google.aip.dev/136>)
[^table]: [SQLite のテーブル名の規則](<https://www.sqlite.org/lang_createtable.html>)
[^sdk]: [MCP Go SDK の StreamableHTTPHandler](<https://pkg.go.dev/github.com/modelcontextprotocol/go-sdk/mcp#NewStreamableHTTPHandler>)
[^sqlite]: [modernc\.org\/sqlite のドライバー](<https://pkg.go.dev/modernc.org/sqlite>)
[^image]: [Distroless のイメージと起動方法](<https://github.com/GoogleContainerTools/distroless>)
[^port]: [Docker のポート公開](<https://docs.docker.com/engine/network/port-publishing/>)
[^probe]: Rex 1\.0\.1 と Codex CLI 0\.179\.0 での実測。送信側の Stop と受信側の task\_started を2回照合した
[^codex-hooks]: [Codex Hooks](<https://developers.openai.com/codex/hooks>)
[^queue]: [Codex CLI の codex queue](<https://developers.openai.com/codex/cli/reference#codex-queue>)
[^claude-hooks]: [Claude Code Hooks reference](<https://code.claude.com/docs/en/hooks>)
[^codex-mcp]: [Codex の MCP 接続設定](<https://developers.openai.com/codex/mcp>)
[^claude-mcp]: [Claude Code の MCP 接続設定](<https://code.claude.com/docs/en/mcp>)
[^orb]: [OrbStack のポート公開設定](<https://docs.orbstack.dev/docker/network>)
[^transport]: [MCP の Streamable HTTP と接続時の検証](<https://modelcontextprotocol.io/specification/2025-06-18/basic/transports>)
[^storage]: [Docker のボリュームとデータの保持](<https://docs.docker.com/engine/storage/volumes/>)
[^ghq]: Mac 上の ghq 1\.7\.1 の ghq list \-\-help と ghq root \-\-all の実行結果

## 参考情報

- [Codex Hooks](<https://developers.openai.com/codex/hooks>)
- [Claude Code Hooks reference](<https://code.claude.com/docs/en/hooks>)
