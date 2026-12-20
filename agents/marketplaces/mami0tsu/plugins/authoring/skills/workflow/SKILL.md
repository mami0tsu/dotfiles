---
name: workflow
description: 技術文書、設計書、調査レポート、議事録、メモを、資料の選別と構成の設計から執筆、推敲、検証、Markdown 出力まで進める。散文、表、図、グラフ、実画面などを読者の目的に合わせて選ぶ。
---

# Authoring Workflow

読者が必要な情報を見つけ、判断や操作に移れる文書を作る。
`scripts/author` は CUE で設定とデータを検証し、Knap で Markdown に変換する。
実行方法は [使い方と設定](references/usage.md) を参照する。

日本語の文書を作成または推敲するときは、最初に `authoring:japanese-tech-writing` と `authoring:cognitive-rhythm-writing` の両方を使う。

1. **文脈を確認する。** 依頼、目的、読者の既知情報、資料、出力先、使えるツールを確認する。出力先と作業用ディレクトリは Skill の外に取る。`author config` で設定を解決し、指定された設定ファイルは引数で渡す。追加の執筆ルールがあれば読む。成果を左右する情報が足りず、仮定や明示的な保留で進められないときに限って尋ねる。
2. **情報を選ぶ。** 読者の判断や行動に必要な主張、事実、根拠、条件、不確実性を選ぶ。[情報設計と執筆](references/planning.md) を参照する。
3. **Plan を作る。** `assets/schemas/plan.cue` または指定されたスキーマに従い、本文に先立って `plan.json` を作る。セクションと Block ごとに役割を決め、[表現形式](references/representations.md) から目的と出力先に合う形式を選ぶ。
4. **Plan を検証する。** `author plan` で構造を検証し、情報の過不足、順序、Block の重複、根拠と表現形式を [品質評価](references/review.md) に沿って確認する。検証を通った Plan から本文を書く。
5. **Document を作る。** `assets/schemas/document.cue` または指定されたスキーマに従い、Plan のセクション順と Block の ID・種類を引き継いだ `document.json` を作る。Markdown では一次情報を脚注で示し、複数箇所で参照した資料は末尾の「参考情報」に箇条書きする。[出典の指定](references/usage.md#出典の指定)を参照する。図はソースを保持する。画像は出力 Markdown からの相対パスで参照し、スクリーンショットは実際に取得する。
6. **文章を推敲する。** 日本語の文章は `yomiyasu` Skill を使って推敲する。[推敲の手順](references/review.md#推敲) に従い、自然言語のフィールドだけを Document に戻す。
7. **Document を検証する。** `author document` で構造を検証し、Plan と Document の対応、意味、事実、参照元を確認する。問題が生じた工程まで戻り、そこから確認をやり直す。修正は Plan と Document を通じて設定の `maxRevisionPasses` 回までとし、上限に達したら未解決の項目を伝える。
8. **レンダリングする。** `author render` で Markdown を出力する。差し替えスキーマや追加制約があれば Document の検証時と同じ指定を渡し、設定があればテンプレートを指定する。出力先で見出し、リスト、表、コードフェンス、図、画像参照を確認する。確認できなかった項目は成果物とともに伝える。
