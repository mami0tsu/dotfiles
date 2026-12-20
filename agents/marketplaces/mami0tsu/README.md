# Agent Plugin Marketplace

Codex CLI と Claude Code で共通利用する agent plugin marketplace です。

Marketplace name は `mami0tsu` です。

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
