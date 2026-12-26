package payload

import (
	"encoding/json"
	"fmt"
)

type Operator struct {
	Label string
	Key   string
	Value any
}

func (o Operator) Object() map[string]any {
	return map[string]any{o.Key: o.Value}
}

func (o Operator) Literal() string {
	encoded, err := json.Marshal(o.Object())
	if err != nil {
		return fmt.Sprintf(`{"%s": null}`, o.Key)
	}
	return string(encoded)
}

func Operators() []Operator {
	return []Operator{
		{Label: "ne-empty", Key: "$ne", Value: ""},
		{Label: "ne-null", Key: "$ne", Value: nil},
		{Label: "gt-empty", Key: "$gt", Value: ""},
		{Label: "gte-empty", Key: "$gte", Value: ""},
		{Label: "lt-tail", Key: "$lt", Value: "zzzzzzzz"},
		{Label: "regex-all", Key: "$regex", Value: ".*"},
		{Label: "regex-anchored", Key: "$regex", Value: "^.*$"},
		{Label: "regex-plus", Key: "$regex", Value: ".+"},
		{Label: "nin-empty", Key: "$nin", Value: []any{""}},
		{Label: "where-true", Key: "$where", Value: "1==1"},
	}
}

func ByLabel(label string) (Operator, bool) {
	for _, operator := range Operators() {
		if operator.Label == label {
			return operator, true
		}
	}
	return Operator{}, false
}
