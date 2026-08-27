package utils

import "reflect"

type FieldChange struct {
	Field string `json:"field"`
	From  any    `json:"from"`
	To    any    `json:"to"`
}

type Auditable interface {
	AuditFields() map[string]any
}

func Diff(before, after map[string]any) []FieldChange {
	var changes []FieldChange
	for field, b := range before {
		a, ok := after[field]
		if !ok {
			continue
		}
		if !reflect.DeepEqual(b, a) {
			changes = append(changes, FieldChange{Field: field, From: b, To: a})
		}
	}
	return changes
}
