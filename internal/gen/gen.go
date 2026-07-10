// Package gen parses fixture schema descriptions.
package gen

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// FieldType enumerates the value kinds a schema field may declare.
type FieldType string

const (
	TypeString    FieldType = "string"
	TypeInt       FieldType = "int"
	TypeTimestamp FieldType = "timestamp"
	TypeEnum      FieldType = "enum"
	TypeID        FieldType = "id"
)

// Field describes one key of a generated record.
type Field struct {
	Name   string    `json:"name"`
	Type   FieldType `json:"type"`
	Min    int       `json:"min"`
	Max    int       `json:"max"`
	Values []string  `json:"values"`
	Prefix string    `json:"prefix"`
}

// Schema is the parsed form of a fixture description file.
type Schema struct {
	Fields []Field `json:"fields"`
}

// ParseSchema decodes a schema document and validates every field.
func ParseSchema(data []byte) (*Schema, error) {
	var s Schema
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("decode schema: %w", err)
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return &s, nil
}

// Validate checks field names, declared types and numeric bounds.
func (s *Schema) Validate() error {
	if len(s.Fields) == 0 {
		return errors.New("schema declares no fields")
	}
	seen := make(map[string]struct{}, len(s.Fields))
	for i, f := range s.Fields {
		if f.Name == "" {
			return fmt.Errorf("field %d has no name", i)
		}
		if _, dup := seen[f.Name]; dup {
			return fmt.Errorf("duplicate field %q", f.Name)
		}
		seen[f.Name] = struct{}{}
		switch f.Type {
		case TypeString, TypeID, TypeTimestamp:
		case TypeInt:
			if f.Max < f.Min {
				return fmt.Errorf("field %q: max %d below min %d", f.Name, f.Max, f.Min)
			}
		case TypeEnum:
			if len(f.Values) == 0 {
				return fmt.Errorf("field %q: enum needs at least one value", f.Name)
			}
		default:
			return fmt.Errorf("field %q: unknown type %q", f.Name, f.Type)
		}
	}
	return nil
}
