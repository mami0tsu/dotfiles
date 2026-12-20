# 使い方と設定

## インストール

このリポジトリを使う場合は、ルートで `task agent-plugins:deploy:authoring` を実行する。
Codex CLI と Claude Code に `authoring` プラグインが登録され、`authoring:workflow` を選べるようになる。
ほかの Agent Skills 対応環境では、`workflow/`、`japanese-tech-writing/`、`cognitive-rhythm-writing/` の3つのディレクトリを、その環境が探索する Skill の場所に配置する。[^agent-skills]
プラグイン名による修飾が使えない環境では、`authoring:` を省いた Skill 名で呼び出す。

`cue` と `knap` を実行パスに置く。
この実装は POSIX シェル、CUE 0.17.1 と 0.18.0、Knap 0.6.0 で検証した。
日本語の文書を扱う場合は、公式の導入手順に従って Yomiyasu を追加する。[^yomiyasu]
このリポジトリでは `task agent-skills:deploy` で Yomiyasu を含む外部 Skill を展開できる。

## 実行例

依頼の例は「作業ディレクトリに、会議資料から決定事項と次の担当をまとめた Markdown を作って。authoring:workflow を使って」です。
Agent は読み手と目的を確かめ、Plan を検証してから Document を作り、推敲と確認を経て出力する。

構造化済みのデータがあれば、CLI を直接実行できる。
次は出力を保持する作業ディレクトリで実行する例です。

```sh
skill_dir=/absolute/path/to/workflow
author="$skill_dir/scripts/author"

"$author" config
"$author" plan "$skill_dir/tests/fixtures/plan.json"
"$author" document "$skill_dir/tests/fixtures/document.json"
"$author" render --output report.md "$skill_dir/tests/fixtures/document.json"
```

`author plan` と `author document` は、検証とデフォルト値の解決を済ませた JSON を標準出力に返す。[^cue-export]
`author render` は入力を再検証し、Knap CLI で Markdown を出力する。[^knap-cli]
`--output` を省略すると標準出力に返す。
ファイル出力には `--output` を使うと、スキーマ違反やテンプレートのレンダリングエラーで既存ファイルを上書きせずに済む。

再生成やレビューに使う中間データは、出力とは別の作業ディレクトリに保持する。
例えば `work/plan.json`、`work/document.json`、`deliverable/report.md`、`deliverable/media/preview.png` という配置なら、画像の `path` は `media/preview.png` になる。
Markdown と参照するファイルを相対配置のまま渡す。

## 出典の指定

Markdown では、仕様書、原著論文、実測記録などの一次情報を、支える主張の近くに脚注で示す。
複数箇所で参照した資料は、ファイル末尾の「参考情報」に1件ずつ箇条書きする。
手書きの Markdown では、本文の `[^source-id]` と脚注定義の `[^source-id]:` に同じ ID を使う。[^markdown-footnotes]

既定テンプレートで出力するには、Document の `sources` に資料の `id` と `title` を登録する。
公開資料に URL があれば `url` を指定し、手元の測定記録などは資料名と該当箇所が分かる題名を付ける。
出典を示す Block の `citations` に、その資料の ID を並べる。
同じ資料を再度引くときは同じ ID を指定する。
例えば同じ仕様書を本文の段落と表から参照すると、両方に脚注番号が付き、仕様書が「参考情報」に1件載る。
[入力例](../tests/fixtures/citations.json)と[出力例](../tests/fixtures/citations.md)を参照する。

`author document` は、登録済みの出典から脚注に使う `footnotes` を生成する。
カスタムテンプレートでは、各 Block の `citations`、`footnotes` の資料情報、複数箇所から参照されたことを示す `repeated` を用いて出力する。[^knap-cli]

## 設定の差し替え

`author config settings.json` で JSON の設定を検証する。
設定ファイルを省略すると、`language` は `auto`、`style` は空、`maxRevisionPasses` は `2` になる。
`auto` は依頼と資料から言語を判断する設定です。
`style` は Agent が読む文体指定です。
`maxRevisionPasses` には 0 から 5 までの整数を指定できる。

```json
{
  "language": "ja",
  "style": "常体で書く。判断と実行手順を先に置く。",
  "maxRevisionPasses": 1,
  "rules": "team-rules.md",
  "template": "meeting.md"
}
```

指定された値がデフォルト値に優先する。[^cue-defaults]
未指定の値はデフォルトのまま解決する。
依頼と文体指定が食い違う場合は依頼に従い、構造上の制約を同時に満たせない場合はその箇所を伝える。
パスは、設定を使う作業ディレクトリから解決する。
Agent は `rules` を執筆時に読み、`template` があれば `author render --template meeting.md --output report.md document.json` のように渡す。
CLI を直接使う場合も、検証済み設定から必要なフラグを渡す。

| 設定 | 動作 |
| --- | --- |
| `rules` | 指定したファイルの文体、根拠、表現形式のルールを執筆時に適用する |
| `planSchema`、`documentSchema` | 対象コマンドの `--schema FILE.cue` で既定スキーマを入れ替える |
| `planConstraints`、`documentConstraints` | 対象コマンドの `--constraints FILE.cue` で選んだスキーマに制約を加える |
| `template` | `render --template FILE.md` で出力テンプレートを入れ替える |

差し替えスキーマは `#Plan` または `#Document` を同じ名前で定義する。
組み込みの型に依存しないよう、必要な型も同じファイルに置く。
出力データの形が変わる場合は、対応するテンプレートも指定する。
カスタムテンプレートには、CUE が解決した Document の JSON が渡る。

制約ファイルは組み込みファイルに合わせて `package authoring` とし、同じ定義名を使う。
例えば `#Document: { title: =~"^議事録" }` は、既定スキーマと同時に満たす必要がある。
設定の値にも、`author config --constraints team-config.cue settings.json` で `#Config` の追加制約を適用できる。
デフォルトが追加制約の範囲から外れる場合は、許容される値を設定に明示する。[^cue-defaults][^cue-unification]

## 制約と検証

既定テンプレートは GFM の表とタスクリストを使う。[^gfm]
脚注の表示には出力先の対応が要る。[^markdown-footnotes]
Mermaid はコードブロックとして出力するため、図として表示するには出力先の対応が要る。
画像参照には相対パスを使い、ディレクトリ名とファイル名には英数字、ドット、アンダースコア、ハイフンを使用できる。
CUE はパスの形を検証し、実ファイルの存在や内容は出力の確認工程で確かめる。

同じ入力、既定テンプレート、ツールのバージョンで同じ Markdown を出力する。
カスタムテンプレートの再現性が必要なら、現在時刻など実行ごとに変わる値を使うフィルターを避ける。
設定ファイルは実行ごとに1つ指定できる。

機能テストは Skill のディレクトリから `tests/validate.sh` と `tests/render.sh` を実行する。
生成品質の確認には [評価ケース](../tests/quality-cases.md) を使う。

[^agent-skills]: [Agent Skills の仕様](https://agentskills.io/specification)と[公式リポジトリ](https://github.com/agentskills/agentskills)
[^yomiyasu]: [Yomiyasu の導入手順](https://github.com/nanaism/yomiyasu#readme)
[^cue-export]: [cue export](https://cuelang.org/docs/concept/using-the-cue-export-command/)と[CUE の公式リポジトリ](https://github.com/cue-lang/cue)
[^knap-cli]: [Knap CLI](https://knap.md/cli)、[条件分岐と反復](https://knap.md/logic)、[公式リポジトリ](https://github.com/obsidianmd/knap)
[^markdown-footnotes]: [GitHub Docs の脚注の書式](https://docs.github.com/en/get-started/writing-on-github/getting-started-with-writing-and-formatting-on-github/basic-writing-and-formatting-syntax#footnotes)
[^cue-defaults]: [CUE のデフォルト値](https://cuelang.org/docs/howto/specify-a-default-value-for-a-field/)
[^cue-unification]: [CUE の Unification](https://cuelang.org/docs/tour/basics/unification/)
[^gfm]: [GitHub Flavored Markdown の仕様](https://github.github.com/gfm/)

## 参考情報

- [Knap CLI](https://knap.md/cli)
- [GitHub Docs の脚注の書式](https://docs.github.com/en/get-started/writing-on-github/getting-started-with-writing-and-formatting-on-github/basic-writing-and-formatting-syntax#footnotes)
- [CUE のデフォルト値](https://cuelang.org/docs/howto/specify-a-default-value-for-a-field/)
