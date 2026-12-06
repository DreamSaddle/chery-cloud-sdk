package cherysdk

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
)

//go:embed control_catalog.json
var controlCatalogJSON []byte

type ControlField struct {
	Type     string                  `json:"type"`
	Required bool                    `json:"required"`
	Items    *ControlField           `json:"items"`
	Fields   map[string]ControlField `json:"fields"`
	Default  any                     `json:"default"`
	Enum     []string                `json:"enum"`
}
type ControlDefinition struct {
	Branches  map[string][]string     `json:"branches"`
	Name      string                  `json:"name"`
	Label     string                  `json:"label"`
	Path      string                  `json:"path"`
	Fields    map[string]ControlField `json:"fields"`
	Constants map[string]any          `json:"constants"`
	Enums     map[string][]string     `json:"enums"`
	Notes     string                  `json:"notes"`
}

// ControlCatalog returns a fresh schema copy, not a statement about hardware support.
func ControlCatalog() map[string]ControlDefinition {
	var d struct {
		Controls map[string]ControlDefinition `json:"controls"`
	}
	if e := json.Unmarshal(controlCatalogJSON, &d); e != nil {
		panic("invalid control catalog")
	}
	return d.Controls
}
func prepareControl(action string, params map[string]any) (map[string]any, error) {
	spec, ok := ControlCatalog()[action]
	if !ok {
		return nil, fmt.Errorf("unknown control")
	}
	out := map[string]any{}
	for k, v := range params {
		if _, ok := spec.Fields[k]; !ok {
			return nil, fmt.Errorf("unknown or reserved control field")
		}
		out[k] = v
	}
	for k, v := range spec.Constants {
		if existing, ok := out[k]; ok && !reflect.DeepEqual(existing, v) {
			return nil, fmt.Errorf("fixed protocol field cannot be overridden")
		}
		out[k] = v
	}
	for trigger, allowed := range spec.Branches {
		if out[trigger] != nil {
			for k, v := range out {
				if v == nil {
					continue
				}
				found := false
				for _, name := range allowed {
					found = found || name == k
				}
				if !found {
					return nil, fmt.Errorf("incompatible control parameter branches")
				}
			}
		}
	}
	return normalizeControlObject(out, spec.Fields)
}
func normalizeControlObject(input map[string]any, fields map[string]ControlField) (map[string]any, error) {
	out := map[string]any{}
	for k := range input {
		if _, ok := fields[k]; !ok {
			return nil, fmt.Errorf("unknown or reserved control field")
		}
	}
	for k, f := range fields {
		v := input[k]
		if v == nil {
			v = f.Default
		}
		if v == nil {
			if f.Required {
				return nil, fmt.Errorf("missing control field: %s", k)
			}
			continue
		}
		normalized, e := normalizeControlValue(v, f)
		if e != nil {
			return nil, e
		}
		out[k] = normalized
	}
	return out, nil
}
func normalizeControlValue(v any, f ControlField) (any, error) {
	if len(f.Enum) > 0 {
		found := false
		for _, s := range f.Enum {
			found = found || text(v) == s
		}
		if !found {
			return nil, fmt.Errorf("invalid control enum")
		}
	}
	switch f.Type {
	case "string":
		if _, ok := v.(string); ok {
			return v, nil
		}
	case "integer":
		switch n := v.(type) {
		case int:
			return n, nil
		case int32:
			return int(n), nil
		case int64:
			if strconv.IntSize == 64 || (n >= -2147483648 && n <= 2147483647) {
				return int(n), nil
			}
			return n, nil
		case json.Number:
			if parsed, e := strconv.ParseInt(string(n), 10, 64); e == nil {
				if strconv.IntSize == 64 || (parsed >= -2147483648 && parsed <= 2147483647) {
					return int(parsed), nil
				}
				return parsed, nil
			}
		}
	case "object":
		if m, ok := v.(map[string]any); ok {
			return normalizeControlObject(m, f.Fields)
		}
	case "array":
		a := reflect.ValueOf(v)
		if a.Kind() == reflect.Slice {
			out := []any{}
			for i := 0; i < a.Len(); i++ {
				item := a.Index(i).Interface()
				if f.Items != nil {
					var e error
					item, e = normalizeControlValue(item, *f.Items)
					if e != nil {
						return nil, e
					}
				}
				out = append(out, item)
			}
			return out, nil
		}
	}
	return nil, fmt.Errorf("invalid control field type")
}
