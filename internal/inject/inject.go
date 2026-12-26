package inject

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/fecailabs/nosqlrupt/internal/payload"
)

type Variant struct {
	Param   string
	Label   string
	Payload string
	Body    string
	Target  string
	Form    bool
}

func Leaves(raw string) ([]string, error) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, err
	}
	var names []string
	for name, value := range doc {
		switch typed := value.(type) {
		case string:
			names = append(names, name)
		case map[string]any:
			for nested, inner := range typed {
				if _, ok := inner.(string); ok {
					names = append(names, name+"."+nested)
				}
			}
		}
	}
	sort.Strings(names)
	return names, nil
}

func JSONVariants(raw string, selected []string, operators []payload.Operator) ([]Variant, error) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, err
	}
	names, err := Leaves(raw)
	if err != nil {
		return nil, err
	}
	wanted := map[string]bool{}
	for _, name := range selected {
		wanted[name] = true
	}
	var out []Variant
	for _, name := range names {
		if len(wanted) > 0 && !wanted[name] {
			continue
		}
		for _, operator := range operators {
			clone := cloneDoc(doc)
			if err := setLeaf(clone, name, operator.Object()); err != nil {
				continue
			}
			encoded, err := json.Marshal(clone)
			if err != nil {
				return nil, err
			}
			out = append(out, Variant{
				Param:   name,
				Label:   operator.Label,
				Payload: operator.Literal(),
				Body:    string(encoded),
			})
		}
	}
	return out, nil
}

func Apply(raw string, param string, value any) (string, error) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return "", err
	}
	if err := setLeaf(doc, param, value); err != nil {
		return "", err
	}
	encoded, err := json.Marshal(doc)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func FormPairs(raw string) ([][2]string, error) {
	var pairs [][2]string
	if raw == "" {
		return pairs, nil
	}
	for _, chunk := range strings.Split(raw, "&") {
		if chunk == "" {
			continue
		}
		key, value, found := strings.Cut(chunk, "=")
		if !found {
			value = ""
		}
		decodedKey, err := url.QueryUnescape(key)
		if err != nil {
			return nil, err
		}
		decodedValue, err := url.QueryUnescape(value)
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, [2]string{decodedKey, decodedValue})
	}
	return pairs, nil
}

func FormVariants(raw string, selected []string, operators []payload.Operator) ([]Variant, error) {
	pairs, err := FormPairs(raw)
	if err != nil {
		return nil, err
	}
	wanted := map[string]bool{}
	for _, name := range selected {
		wanted[name] = true
	}
	var out []Variant
	seen := map[string]bool{}
	for _, pair := range pairs {
		field := pair[0]
		if len(wanted) > 0 && !wanted[field] {
			continue
		}
		if seen[field] {
			continue
		}
		seen[field] = true
		for _, operator := range operators {
			encoded, err := FormApply(raw, field, operator.Key, "")
			if err != nil {
				return nil, err
			}
			out = append(out, Variant{
				Param:   field,
				Label:   operator.Label,
				Payload: field + "[" + operator.Key + "]=",
				Body:    encoded,
				Form:    true,
			})
		}
	}
	return out, nil
}

func FormApply(raw string, field string, key string, value string) (string, error) {
	pairs, err := FormPairs(raw)
	if err != nil {
		return "", err
	}
	var chunks []string
	replaced := false
	for _, pair := range pairs {
		if pair[0] == field {
			chunks = append(chunks, url.QueryEscape(field+"["+key+"]")+"="+url.QueryEscape(value))
			replaced = true
			continue
		}
		chunks = append(chunks, url.QueryEscape(pair[0])+"="+url.QueryEscape(pair[1]))
	}
	if !replaced {
		chunks = append(chunks, url.QueryEscape(field+"["+key+"]")+"="+url.QueryEscape(value))
	}
	return strings.Join(chunks, "&"), nil
}

func QueryVariants(target string, selected []string, operators []payload.Operator) ([]Variant, error) {
	parsed, err := url.Parse(target)
	if err != nil {
		return nil, err
	}
	query := parsed.Query()
	var names []string
	for name := range query {
		names = append(names, name)
	}
	sort.Strings(names)
	wanted := map[string]bool{}
	for _, name := range selected {
		wanted[name] = true
	}
	var out []Variant
	for _, name := range names {
		if len(wanted) > 0 && !wanted[name] {
			continue
		}
		for _, operator := range operators {
			clone := url.Values{}
			for key, values := range query {
				for _, value := range values {
					clone.Add(key, value)
				}
			}
			clone.Set(name+"["+operator.Key+"]", "")
			parsed.RawQuery = clone.Encode()
			out = append(out, Variant{
				Param:   name,
				Label:   operator.Label,
				Payload: name + "[" + operator.Key + "]=",
				Target:  parsed.String(),
			})
		}
	}
	return out, nil
}

func setLeaf(doc map[string]any, param string, value any) error {
	parts := strings.Split(param, ".")
	cursor := doc
	for index, part := range parts {
		if index == len(parts)-1 {
			if _, exists := cursor[part]; !exists {
				return fmt.Errorf("unknown param %s", param)
			}
			cursor[part] = value
			return nil
		}
		nested, ok := cursor[part].(map[string]any)
		if !ok {
			return fmt.Errorf("param %s is not an object", param)
		}
		cursor = nested
	}
	return nil
}

func cloneDoc(doc map[string]any) map[string]any {
	clone := make(map[string]any, len(doc))
	for name, value := range doc {
		if nested, ok := value.(map[string]any); ok {
			clone[name] = cloneDoc(nested)
			continue
		}
		clone[name] = value
	}
	return clone
}
