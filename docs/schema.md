# Fixture schema reference

A schema file is a single JSON object with one required key, `fields`.
Each entry declares a column of the generated records.

## Field attributes

| key    | applies to   | meaning                              |
|--------|--------------|--------------------------------------|
| name   | all          | record key, unique within the schema |
| type   | all          | string, id, int, enum, timestamp     |
| min    | int          | inclusive lower bound (default 0)    |
| max    | int          | inclusive upper bound (default 0)    |
| values | enum         | non-empty list of accepted literals  |
| prefix | id, string   | literal prepended to the value       |

## Validation rules

- A schema without fields is rejected before any record is rendered.
- Duplicate field names fail fast with the offending name in the error.
- Unknown types and unknown keys both stop parsing.
- A `max` below `min` is reported together with both bounds.

## Determinism

The generator seeds `math/rand` from `--seed`; record order and every drawn
value follow from that single source. Timestamps are offset from a fixed
anchor (2024-01-01 UTC) rather than the wall clock, so runs replay exactly.
