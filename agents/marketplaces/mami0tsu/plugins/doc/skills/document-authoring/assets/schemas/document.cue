package authoring

import "list"

#Document: {
	title!: #Line
	sections!: [#Section, ...#Section]

	_ids: list.UniqueItems & [for section in sections for block in section.blocks {block.id}]
}

#Section: {
	heading: *"" | #Line
	blocks!: [#Block, ...#Block]
}

#Block: {
	id!:   #ID
	kind!: #Kind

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
