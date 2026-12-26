package finding

type Finding struct {
	Kind       string `json:"kind"`
	Param      string `json:"param"`
	Operator   string `json:"operator"`
	Payload    string `json:"payload"`
	Confidence string `json:"confidence"`
	Evidence   string `json:"evidence"`
}
