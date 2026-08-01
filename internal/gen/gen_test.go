package gen

import (
	"bytes"
	"strings"
	"testing"
)

const sampleSchema = `{
  "fields": [
    {"name": "archive_id", "type": "id", "prefix": "arc"},
    {"name": "service", "type": "enum", "values": ["billing", "search", "auth"]},
    {"name": "bytes", "type": "int", "min": 1024, "max": 4096},
    {"name": "recorded_at", "type": "timestamp"}
  ]
}`

func TestParseSchemaValid(t *testing.T) {
	schema, err := ParseSchema([]byte(sampleSchema))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(schema.Fields) != 4 {
		t.Fatalf("field count = %d, want 4", len(schema.Fields))
	}
}

func TestParseSchemaRejects(t *testing.T) {
	cases := map[string]string{
		"no fields":  `{"fields": []}`,
		"duplicate":  `{"fields": [{"name": "a", "type": "string"}, {"name": "a", "type": "string"}]}`,
		"unknown":    `{"fields": [{"name": "a", "type": "float"}]}`,
		"empty enum": `{"fields": [{"name": "a", "type": "enum"}]}`,
		"bad bounds": `{"fields": [{"name": "a", "type": "int", "min": 5, "max": 2}]}`,
		"extra key":  `{"fields": [{"name": "a", "type": "string", "extra": 1}]}`,
	}
	for name, doc := range cases {
		if _, err := ParseSchema([]byte(doc)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	schema, err := ParseSchema([]byte(sampleSchema))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	render := func(seed int64) string {
		var buf bytes.Buffer
		if err := WriteJSON(&buf, New(schema, seed).Generate(5), false); err != nil {
			t.Fatalf("write: %v", err)
		}
		return buf.String()
	}
	if render(9) != render(9) {
		t.Fatal("same seed produced different payloads")
	}
	if render(9) == render(10) {
		t.Fatal("different seeds produced identical payloads")
	}
}

func TestGenerateRespectsFieldRules(t *testing.T) {
	schema, err := ParseSchema([]byte(sampleSchema))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	records := New(schema, 3).Generate(20)
	if len(records) != 20 {
		t.Fatalf("record count = %d, want 20", len(records))
	}
	for i, rec := range records {
		size, ok := rec["bytes"].(int)
		if !ok {
			t.Fatalf("record %d: bytes has type %T", i, rec["bytes"])
		}
		if size < 1024 || size > 4096 {
			t.Fatalf("record %d: bytes %d outside bounds", i, size)
		}
		id, ok := rec["archive_id"].(string)
		if !ok || !strings.HasPrefix(id, "arc-") {
			t.Fatalf("record %d: archive_id = %v", i, rec["archive_id"])
		}
	}
}
