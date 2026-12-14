package authoring

import "list"

#Plan: {
	purpose!:  #Line
	audience!: #Line
	message!:  #Line
	known?: [...#Line]
	excluded?: [...#Line]
	openQuestions?: [...#Line]
	sections!: [#PlanSection, ...#PlanSection]

	_ids: list.UniqueItems & [for section in sections for block in section.blocks {block.id}]
}

#PlanSection: {
	heading: *"" | #Line
	role!:   #Line
	blocks!: [#PlanBlock, ...#PlanBlock]
}

#PlanBlock: {
	id!:    #ID
	kind!:  #Kind
	role!:  #Line
	topic!: #Line
	points!: [#Line, ...#Line]
	evidence?: [...#Line]
}
