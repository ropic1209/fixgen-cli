# fixgen-cli

Fixture payloads for log-archive ingestion tests, generated from a small JSON
schema so that seeded runs stay reproducible across machines.

## Motivation

Archive pipelines need stable inputs before the real logs exist. Hand-written
fixtures drift and are tedious to extend; this tool derives them from a
declared schema and a single seed.

## Behaviour

- Fields render in schema order and are emitted as a JSON array.
- `id` fields use an incrementing sequence, so every record is unique.
- `int` fields respect `min`/`max`; equal bounds pin a constant value.
- `enum` fields pick from `values`; an empty list is a schema error.
- `timestamp` fields land inside a fixed 90-day window from 2024-01-01 UTC.
- The same schema and seed always produce byte-identical output.

## Usage

```json
{
  "fields": [
    {"name": "archive_id", "type": "id", "prefix": "arc"},
    {"name": "service", "type": "enum", "values": ["billing", "search"]},
    {"name": "bytes", "type": "int", "min": 512, "max": 2048},
    {"name": "recorded_at", "type": "timestamp"}
  ]
}
```

```
go run . schema.json --count 20 --seed 9
```

## Caveats

- Five field types are supported; nested objects are out of scope.
- String values are synthetic placeholders, not realistic log text.
- Timestamps are RFC 3339 and always carry the UTC zone.

## Tests

```
go test ./...
```
