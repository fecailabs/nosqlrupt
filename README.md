# nosqlrupt

A fast, dependency-free NoSQL injection attack tool. nosqlrupt injects MongoDB
operator objects into JSON bodies, form encodings and URL query parameters, detects
authentication bypass through response differentials and success markers, and pulls
secret values out character by character through boolean-blind `$regex` probes.
Written in Go with no third-party dependencies, it ships as one static binary.

## Features

- Ten operator payloads: `$ne`, `$gt`, `$gte`, `$lt`, `$regex` variants, `$nin` and
  `$where`, each applied to every string leaf of the request body.
- JSON body injection at top-level fields and one nested object level, with dotted
  paths such as `profile.email`; non-string leaves are never mutated.
- Form encoding injection with bracket syntax `user[$ne]=`, and URL query injection
  with `--query`.
- Differential detection comparing status category changes, redirect targets and body
  length shifts against a per-run baseline; `access-improved` and `redirect-change`
  differentials are graded high confidence.
- Marker detection: any success marker that appears in an injected response but not
  the baseline is reported high confidence.
- A bypass mode that stops on the first high confidence finding to minimise request
  volume.
- Boolean-blind extraction: `$regex` prefix probes recover a secret character by
  character with true/false signals from status codes or body markers, sanity checks
  that reject indistinguishable signals, per-step evidence logging and a final
  confirmation probe.
- Charset presets `lower`, `upper`, `digits`, `lowerdigits`, `alpha`, `all` or a
  literal character set.
- Human-readable and JSON output; findings sorted by confidence, param and operator.
- A single static binary with no third-party dependencies.

## Install

```bash
go install github.com/fecailabs/nosqlrupt@latest
```

Or build from source:

```bash
git clone https://github.com/fecailabs/nosqlrupt
cd nosqlrupt
go build -o nosqlrupt .
```

## Usage

Scan a JSON login endpoint for operator injection:

```bash
nosqlrupt scan "https://target.example/api/login" -d '{"user":"admin","pass":"wrong"}'
```

Hunt authentication bypass only, stopping at the first success:

```bash
nosqlrupt bypass "https://target.example/api/login" -d '{"user":"admin","pass":"wrong"}' -marker "session-token"
```

Test form-encoded endpoints and query parameters:

```bash
nosqlrupt scan "https://target.example/login" -d "user=admin&pass=wrong"
nosqlrupt scan "https://target.example/search?user=x" --query
```

Restrict the tested params and emit JSON:

```bash
nosqlrupt scan "https://target.example/api/login" -d '{"user":"a","pass":"b"}' -p user,pass -json
```

Extract a secret character by character through a boolean-blind regex gate:

```bash
nosqlrupt extract "https://target.example/api/users" -d '{"user":"x"}' -p user \
  -true-status 200 -false-status 401 -charset lowerdigits -max-chars 32
```

List the operator corpus:

```bash
nosqlrupt operators
```

### Modes

| Mode | Description |
| --- | --- |
| `scan` | Inject every operator into every selected param and report differentials |
| `bypass` | Scan that stops at the first high confidence finding |
| `extract` | Boolean-blind character-by-character recovery with `$regex` probes |
| `operators` | Print the operator corpus |

### Options

| Flag | Description |
| --- | --- |
| `-d` | Request body, JSON object or form encoding |
| `-p` | Comma-separated params to test (default: all string leaves) |
| `-H` | Custom header, repeatable |
| `-b` | Cookie header |
| `-marker` | Body marker that counts as success |
| `-query` | Inject into URL query parameters instead of the body |
| `-true-status` / `-false-status` | Status codes for extract true/false answers |
| `-true-marker` / `-false-marker` | Body markers for extract true/false answers |
| `-charset` | Extract charset preset or literal set |
| `-max-chars` | Maximum characters to extract (default 64) |
| `-c` | Concurrent requests (default 8) |
| `-t` | Per-request timeout in seconds (default 10) |
| `-k` | Skip TLS certificate verification |
| `-proxy` | HTTP or SOCKS proxy URL |
| `-a` | User-Agent |
| `-json` | Write results as JSON |
| `-o` | Write output to a file |
| `-nc` | Disable coloured output |
| `-q` | Suppress the banner |
| `-version` | Print the version and exit |

## Output

Scan findings print confidence tag, differential kind, param, operator, payload and
evidence; JSON mode emits the same fields as an array. Extraction prints the
recovered secret, the total request count and a step-by-step evidence log. A scan
with no findings exits non-zero, so pipelines can branch on the exit status.

## Scope

nosqlrupt is for authorised security testing and research. Only test systems you own
or are explicitly permitted to assess.

## License

MIT, see [LICENSE](LICENSE).
