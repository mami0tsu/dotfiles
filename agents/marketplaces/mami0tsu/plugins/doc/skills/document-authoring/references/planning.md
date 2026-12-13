# 情報設計と執筆

## 読者の判断から構成を決める

文書を読んだあとに、誰が何を判断し、何をできればよいかを一文で書く。
比較なら判断基準、手順なら開始条件と完了の確かめ方、議事録なら決定事項と担当が起点になる。
読者がすでに知っている背景は省き、判断が変わる条件は残す。
資料間で重複する情報はまとめ、食い違う記録は出典とともに保留する。

見出しには、読者が探す内容を表す語を使う。[^w3c-headings]
経過を追う必要があるなら時系列にし、意思決定を支えるなら判断とその根拠を結び付ける。
未知の用語や前提は、その情報を初めて使う箇所で説明する。[^digitalgov-organize]

## Plan の項目

| 項目 | 記録する内容 |
| --- | --- |
| `purpose`、`audience`、`message` | 読後にできること、読者、中心となる判断や事実 |
| `known`、`excluded`、`openQuestions` | 読者の既知情報、目的から外れる情報、裏付けが必要な点 |
| `sections` | 順序、見出し、セクションが答える問い |
| `blocks` | ID、表現形式、役割、主題、伝える要点、根拠を確認できる資料の箇所 |

根拠が必要な要点には、URL、資料名と該当箇所、提供されたログなど、あとで照合できる手掛かりを置く。
Plan の各 Block に別々の役割を持たせ、同じ説明を担当する Block は統合する。
短いメモでは、見出しのないセクションと単独の Block で足りる。
[Plan の例](../tests/fixtures/plan.json)

## 主張と段落

主張の範囲を根拠に合わせ、観察事実、そこからの推測、採用した判断を区別する。
例えば、試験の測定値は事実として示せるが、別の条件での性能は推定として扱う。
根拠から結論までに推論がある場合は、その理由と適用条件を書く。[^purdue-argument]

散文では段落ごとに主題を絞る。
段落の主題を早めに示し、根拠や具体例がそろったところで次に進む。
前の段落で読者が得た情報を足場に、新しい情報を置く。[^purdue-paragraphs]
メモの担当や期限のように一覧で探す情報は、表や箇条書きに置ける。[^digitalgov-plain]

[^digitalgov-organize]: [Digital.gov の情報整理](https://digital.gov/guides/plain-language/principles/organize)
[^w3c-headings]: [W3C の見出し設計](https://www.w3.org/WAI/tutorials/page-structure/headings/)
[^purdue-argument]: [Purdue OWL の主張と根拠](https://owl.purdue.edu/owl/general_writing/academic_writing/historical_perspectives_on_argumentation/toulmin_argument.html)
[^purdue-paragraphs]: [Purdue OWL の段落構成](https://owl.purdue.edu/owl/general_writing/academic_writing/paragraphs_and_paragraphing/)
[^digitalgov-plain]: [Digital.gov の平易な文章](https://digital.gov/guides/plain-language/writing/clear-short)
