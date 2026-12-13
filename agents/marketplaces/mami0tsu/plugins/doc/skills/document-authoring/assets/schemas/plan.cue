package authoring

import "list"

// 本文を書く前に構成を見直せるよう、Plan には要点と根拠の所在を記録する。
#Plan: {
	purpose!:  #Line
	audience!: #Line
	message!:  #Line
	known?: [...#Line]
	excluded?: [...#Line]
	openQuestions?: [...#Line]
	sections!: [#PlanSection, ...#PlanSection]

	// セクションを移しても同じ Block を追えるよう、ID は文書全体で照合する。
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
