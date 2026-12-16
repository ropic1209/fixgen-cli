package gen

import "testing"

func TestGenerateCountEdges(t *testing.T) {
	schema, err := ParseSchema([]byte(sampleSchema))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := len(New(schema, 1).Generate(0)); got != 0 {
		t.Fatalf("count 0 produced %d records", got)
	}
	if got := len(New(schema, 1).Generate(-3)); got != 0 {
		t.Fatalf("negative count produced %d records", got)
	}
}
