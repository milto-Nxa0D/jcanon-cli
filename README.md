# jcanon-cli

`jcanon-cli` is a small Go utility for producing a stable JSON representation of log-archive metadata. It is aimed at diffing records, checksums, and archive manifests where field order and harmless numeric formatting should not change the digest.

## Behaviour

- Object keys are emitted in lexicographic order by the Go JSON encoder.
- Numbers are rewritten as plain decimal literals: `1.2300e2` becomes `123`, and `-0.0` becomes `0`.
- Strings keep their decoded value; HTML characters are not escaped in the output.
- Arrays preserve input order because order is meaningful in JSON.
- Exactly one top-level JSON value is accepted; trailing values are rejected.
- Duplicate object keys follow `encoding/json` behaviour, so the last value wins.

## Usage

```sh
go run . archive.json --out archive.canon.json
```

```sh
jcanon archive.json --out archive.canon.json
```

Input:

```json
{"size":1.20e3,"name":"batch-01","tags":["logs","cold"]}
```

Output:

```json
{"name":"batch-01","size":1200,"tags":["logs","cold"]}
```

## Limits

- The tool canonicalizes representation, not JSON Schema semantics.
- Very large exponents outside +/-10000 are rejected to keep memory bounded.
- Number normalization uses decimal strings; it does not implement RFC 8785/JCS.
- Duplicate keys are not reported as errors.
- The CLI writes a trailing newline to stdout and output files.

## Tests

```sh
go test ./...
```
