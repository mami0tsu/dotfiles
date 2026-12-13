# 表現形式

読者が行う作業に合わせて形式を選ぶ。
例えば「どれを採用するか」には比較表と判断理由が役立ち、「どの順番で作業するか」には番号付きリストが役立つ。
図表に置いた値を本文で列挙する代わりに、見落としやすい傾向や判断の根拠を補う。[^digitalgov-design]

| Block の `kind` | 読者が知りたいこと | Document のフィールド |
| --- | --- | --- |
| `paragraph` | 主張の背景、因果関係、判断理由 | `text` |
| `unordered-list` | 順不同の特徴、要件、候補 | `items` |
| `ordered-list` | 実行する順序 | `items` |
| `checklist` | 確認すべきことと現在の状態 | `items` の `text` と `checked` |
| `table` | 共通の軸で比較した値 | `headers`、`rows` |
| `diagram` | 構成、依存関係、処理の流れ | Mermaid の `source`、必要に応じて `caption` |
| `chart` | 推移、分布、相関、大小関係 | `path`、`alt`、データの出典を記す `source`、必要に応じて `caption` |
| `screenshot` | 実際の操作箇所、設定、実行結果 | `path`、`alt`、取得条件を記す `source`、必要に応じて `caption` |
| `image` | 図版や写真で分かる外観 | `path`、`alt`、必要に応じて `caption` と `source` |
| `code` | コピーして使うコマンド、コード、設定 | `source`、必要に応じて `language` |

散文とリストの項目は JSON の一行に収める。
リンク、インラインコード、強調などの Markdown は使える。
表の列が狭い環境では、比較の軸を絞るか、対象ごとに見出しを付ける。
表の数値には比較に必要な単位と測定条件を添える。

## 図と画像の取得・確認

- **図**は関係を言葉で定義してからソースにする。出力先が Mermaid を表示できるか確かめ、利用できるパーサーやプレビューで検証する。表示できない環境では、画像への書き出しか、必要な関係を伝える文章やリストを選ぶ。[^mermaid-flowchart]
- **グラフ**は元データ、単位、期間、凡例を確認してから生成する。生成手段がない場合は、元データの表と傾向の説明で目的を満たせるか判断する。
- **スクリーンショット**は、ブラウザ操作など利用できる手段で対象の画面に到達してから撮る。操作箇所、取得した画面や状態を確認し、機密情報や個人情報が写っていないか点検する。画面を取得できない場合は、確認済みの手順を示し、必要な画像が未取得であることを伝える。
- **図版と写真**は内容と由来を確かめ、本文の目的に沿った代替テキストを付ける。複雑な図表では、図が伝える結論や関係を隣接する本文でも確認できるようにする。[^w3c-complex]

[^digitalgov-design]: [Digital.gov の情報デザイン](https://digital.gov/guides/plain-language/design)
[^mermaid-flowchart]: [Mermaid のフローチャート仕様](https://mermaid.js.org/syntax/flowchart.html)
[^w3c-complex]: [W3C の複雑な画像に関する指針](https://www.w3.org/WAI/tutorials/images/complex/)
