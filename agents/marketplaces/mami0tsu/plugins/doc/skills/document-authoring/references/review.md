# 品質評価

## 推敲

日本語の文章では、利用できる Yomiyasu の `SKILL.md` と同梱の手順を読む。[^yomiyasu-skill]
実行環境が Skill の選択を支援する場合は、その機能を使える。
Yomiyasu を読み込める場合は、対象の文と読者、文書全体の文脈を渡し、公式手順で推敲して照合する。
例えば、Block ID とフィールドを対応付けた作業用の原稿を作り、推敲した文を対応する箇所に戻す。

対象は見出し、本文、リスト項目、表の自然言語、キャプション、代替テキストに絞る。
識別子、数値、URL、引用、出典、画像パス、コード、Mermaid ソースを保持する。
主張と条件が変わった箇所や、新たな判断が必要になった箇所は、Plan と根拠に戻って確かめる。

Yomiyasu を読み込めない場合や日本語以外の文書では、以下の基準で文章を読み直す。
Yomiyasu の利用状況を記録し、使えなかった検査は未実施として扱う。[^yomiyasu-skill]

## Plan と Document の確認

CUE は型、必須項目、Block ID の重複、表の列数、画像参照の形式を検証する。
Plan と Document の順序、対応する ID と種類、根拠の内容は読み比べて確かめる。
問題を記録するときは、対象箇所、何が不足しているか、根拠や修正方法を添える。

| 品質特性 | 確認すること |
| --- | --- |
| Relevance | その情報によって読者の判断や行動が変わるか |
| Completeness | 必要な条件、手順、根拠、不確実性がそろい、読者が先に進めるか |
| Conciseness | 省いても意味や判断が変わらない情報や語句が残っていないか |
| Unity | 各段落や Block が一つの主題と役割を持つか |
| Coherence | 前提と結論、手順の順序、指示対象を追えるか |
| Precision | 値、単位、範囲、担当、時期を一意に読めるか |
| Correctness | 事実や引用が資料と一致し、推測を事実として扱っていないか |
| Representation Fitness | 比較、手順、因果などの関係を選んだ形式で読み取れるか |
| Cross-block Redundancy | 同じ情報を再掲した箇所に、参照やアクセシビリティ上の理由があるか |
| Evidence Integrity | 一次情報の脚注から根拠を確認でき、複数箇所で使った資料を末尾で引けるか。画像や図が主張した対象と一致するか |
| Readability | 読者の語彙で書かれ、必要な箇所を探して読めるか |
| Conformance | 選択したスキーマで検証が通り、出力先で意図した構造を読めるか |

簡潔さは、必要な説明と条件が残っていることを確認してから評価する。
文量の増減だけで判定しない。
Markdown 出力後は、ファイルの存在と相対参照、見出し、コードフェンス、表、画像の表示を確認する。
各脚注から出典を特定でき、末尾の「参考情報」には複数箇所で使った資料が重複せずに並ぶことを確かめる。
取得や表示を確認できない項目は、確認できた範囲と区別して伝える。[^purdue-revision]

[^yomiyasu-skill]: [Yomiyasu の SKILL.md](https://github.com/nanaism/yomiyasu/blob/main/skills/yomiyasu/SKILL.md)
[^purdue-revision]: [Purdue OWL の推敲手順](https://owl.purdue.edu/owl/general_writing/the_writing_process/proofreading/steps_for_revising.html)

## 参考情報

- [Yomiyasu の SKILL.md](https://github.com/nanaism/yomiyasu/blob/main/skills/yomiyasu/SKILL.md)
