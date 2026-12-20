# Agent Plugin Marketplace

Codex CLI と Claude Code で共通利用する agent plugin marketplace です。

Marketplace name は `mami0tsu` です。

各プラグインのルートにある `plugin.json` は [Agent Plugins 1.1.0](https://agent-plugins.org/specification) に準拠しています。

## Plugins

| プラグイン | 用途 |
| --- | --- |
| `authoring` | 文書の情報設計、執筆、推敲、検証、出力のためのプラグイン |
| `factory` | アイデアから成果物のリリースまでを進めるプラグインの基盤（スキルは追加予定） |

## セットアップと削除

marketplace と plugin は次の task で登録します。

```sh
task agent-plugins:deploy
```

登録を削除するときは次の task を使います。

```sh
task agent-plugins:clean
```

## マニフェストの更新と検証

メタデータは各プラグインの `plugin.json` で管理します。
Claude Code が読み込む `.claude-plugin/plugin.json` は、次のタスクで生成します。

```sh
task agent-plugins:sync-manifests
```

生成したファイルは Git で管理し、Claude Code の marketplace から直接インストールできるようにします。

Codex CLI 0.179.0 は Agent Plugins 1.1.0 のマニフェストを読み込めないため、互換用の marketplace を `.generated/codex/` に生成します。
生成先のプラグインは 1.0.0 のマニフェストを持ちます。

```sh
task agent-plugins:prepare-codex-marketplace
```

`deploy` では両クライアントの互換用ファイルを生成してから登録します。

CI と同じ検証には次のタスクを使います。
1.1.0 と互換用の 1.0.0 のマニフェストを公式 JSON Schema で検証し、Claude Code 用マニフェストの一致と Agent Skills の形式も確認します。

```sh
task agent-plugins:validate
```
