package authoring

// 省略した項目の既定値を選び、明示値と追加制約が両立するかを同じ評価で確かめる。
#Config: {
	language:             *"auto" | =~"^[A-Za-z]{2,8}(-[A-Za-z0-9]{1,8})*$"
	style:                *"" | string
	maxRevisionPasses:    *2 | int & >=0 & <=5
	rules?:               string & !=""
	planSchema?:          string & !=""
	documentSchema?:      string & !=""
	planConstraints?:     string & !=""
	documentConstraints?: string & !=""
	template?:            string & !=""
}
