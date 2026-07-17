// Package gen renders deterministic fixture payloads from a JSON schema
// description. It depends only on the standard library and never performs
// network or filesystem access, which keeps seeded runs reproducible.
package gen

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"strings"
	"time"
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

// baseTime anchors timestamp fields so identical seeds produce identical
// payloads across machines, time zones and wall clocks.
var baseTime = time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)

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

// Generator renders records for one validated schema.
type Generator struct {
	schema *Schema
	rnd    *rand.Rand
	seq    int
}

// New returns a generator whose output depends only on the schema and seed.
func New(schema *Schema, seed int64) *Generator {
	return &Generator{schema: schema, rnd: rand.New(rand.NewSource(seed))}
}

// Next renders a single record and advances the sequence counter.
func (g *Generator) Next() map[string]any {
	g.seq++
	record := make(map[string]any, len(g.schema.Fields))
	for _, f := range g.schema.Fields {
		record[f.Name] = g.value(f)
	}
	return record
}

// Generate renders count records in schema field order.
func (g *Generator) Generate(count int) []map[string]any {
	if count < 0 {
		count = 0
	}
	out := make([]map[string]any, 0, count)
	for i := 0; i < count; i++ {
		out = append(out, g.Next())
	}
	return out
}

// value draws one field value from the seeded source.
func (g *Generator) value(f Field) any {
	switch f.Type {
	case TypeInt:
		if f.Max <= f.Min {
			return f.Min
		}
		return f.Min + g.rnd.Intn(f.Max-f.Min+1)
	case TypeEnum:
		return f.Values[g.rnd.Intn(len(f.Values))]
	case TypeTimestamp:
		offset := time.Duration(g.rnd.Intn(90*24)) * time.Hour
		return baseTime.Add(offset).Format(time.RFC3339)
	case TypeID:
		return fmt.Sprintf("%s-%06d", g.prefix(f), g.seq)
	default:
		return fmt.Sprintf("%s-%04d", g.prefix(f), g.rnd.Intn(10000))
	}
}

// prefix returns the configured field prefix, defaulting to the field name.
func (g *Generator) prefix(f Field) string {
	if f.Prefix != "" {
		return f.Prefix
	}
	return strings.ToLower(f.Name)
}

// WriteJSON encodes records as a JSON array, optionally indented.
func WriteJSON(w io.Writer, records []map[string]any, indent bool) error {
	enc := json.NewEncoder(w)
	if indent {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(records)
}
