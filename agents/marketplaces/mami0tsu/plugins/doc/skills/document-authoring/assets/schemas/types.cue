package authoring

#Line: string & =~"[^[:space:]]" & !~"[[:cntrl:]]"
#ID:   string & =~"^[a-z][a-z0-9]*(-[a-z0-9]+)*$"

#Kind: "paragraph" | "unordered-list" | "ordered-list" | "checklist" |
	"table" | "diagram" | "chart" | "screenshot" | "image" | "code"
