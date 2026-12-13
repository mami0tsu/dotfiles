package authoring

import "list"

#Document: {
	title!: #Line
	sections!: [#Section, ...#Section]
	sources: *[] | [...#CitationSource]

	_ids: list.UniqueItems & [for section in sections for block in section.blocks {block.id}]

	let SourceIDs = [for source in sources {source.id}]
	let CitationIDs = [
		for section in sections for block in section.blocks for id in block.citations {id},
	]

	// 同じ資料に別の ID を振ると参照回数が分かれる。
	// URL のある資料は URL も照合する。
	_sourceIDs: list.UniqueItems & SourceIDs
	_sourceURLs: list.UniqueItems & [for source in sources if source.url != "" {source.url}]
	_unknownCitationIDs: [] & [for id in CitationIDs if !list.Contains(SourceIDs, id) {id}]

	// Block から参照回数を数え、本文の修正後も末尾の一覧を実際の参照箇所に合わせる。
	footnotes: [
		for source in sources
		let count = len([for id in CitationIDs if id == source.id {id}])
		if count > 0 {
			id:       source.id
			title:    source.title
			url:      source.url
			repeated: count > 1
		},
	]
}

#CitationSource: {
	id!:    #ID
	title!: #Line
	url:    *"" | (#Line & =~"^https?://[^[:space:]<>\\\\]+$")
}

#Section: {
	heading: *"" | #Line
	blocks!: [#Block, ...#Block]
}

#Block: {
	id!:   #ID
	kind!: #Kind
	citations: *[] | ([...#ID] & list.UniqueItems)

	if kind == "paragraph" {
		text!: #Line
	}
	if kind == "unordered-list" || kind == "ordered-list" {
		items!: [#Line, ...#Line]
	}
	if kind == "checklist" {
		items!: [#Task, ...#Task]
		#Task: {text!: #Line, checked!: bool}
	}
	if kind == "table" {
		headers!: [#Line, ...#Line]
		rows!: [#Row, ...#Row]
		// 列数がずれると、表の値がどの見出しに対応するか分かりにくい。
		#Row: list.Repeat([#Line], len(headers))
	}
	if kind == "diagram" || kind == "code" {
		source!: #Body
	}
	if kind == "code" {
		language: *"" | =~"^[a-zA-Z0-9_+.-]+$"
	}
	if kind == "chart" || kind == "screenshot" {
		// 画像を後から照合できるよう、グラフの元データやスクリーンショットの取得条件を記録する。
		source!: #Line
	}
	if kind == "image" {
		source?: #Line
	}
	if kind == "chart" || kind == "screenshot" || kind == "image" {
		path!: #AssetPath
		alt!:  #Line
	}
	if kind == "diagram" || kind == "chart" || kind == "screenshot" || kind == "image" {
		caption: *"" | #Line
	}
}

// 文書と画像を一緒に移せるよう、画像パスは出力する Markdown を基準とした相対パスに絞る。
#AssetPath: string & =~"^[a-zA-Z0-9_.-]+(/[a-zA-Z0-9_.-]+)*$" & !~"(^|/)\\.\\.?(/|$)"
#Body:      string & =~"[^[:space:]]" & !~"[\\x00\\r]"
