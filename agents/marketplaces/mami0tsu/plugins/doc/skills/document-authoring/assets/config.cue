package authoring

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
