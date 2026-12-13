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
	_sourceIDs: list.UniqueItems & SourceIDs
	_sourceURLs: list.UniqueItems & [for source in sources if source.url != "" {source.url}]
	_unknownCitationIDs: [] & [for id in CitationIDs if !list.Contains(SourceIDs, id) {id}]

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
		#Row: list.Repeat([#Line], len(headers))
	}
	if kind == "diagram" || kind == "code" {
		source!: #Body
	}
	if kind == "code" {
		language: *"" | =~"^[a-zA-Z0-9_+.-]+$"
	}
	if kind == "chart" || kind == "screenshot" {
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

// Use portable, Markdown-safe paths relative to the output document.
#AssetPath: string & =~"^[a-zA-Z0-9_.-]+(/[a-zA-Z0-9_.-]+)*$" & !~"(^|/)\\.\\.?(/|$)"
#Body:      string & =~"[^[:space:]]" & !~"[\\x00\\r]"
