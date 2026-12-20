# Pager Damper

Suppress one-off failures and announce only confirmed service state changes.

**Go 1.22+** · Standard library · Hysteresis

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a brief false recovery. To try your own data, send one JSON object to standard input.

```json
{"healthy":[false,false,true,false,true,true],"fail":2,"recover":2}
```

The result is written to standard output.

```json
[{"index":1,"healthy":false},{"index":5,"healthy":true}]
```

## How it works

Start healthy. Open an incident after consecutive failed probes and resolve it after consecutive successful probes. The two thresholds are independent. Result positions are zero-based.

Read [the implementation](transitions.go) and [the test cases](transitions_test.go) together. The tests also cover a single blip and a zero threshold. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Add a minimum quiet time between pages.
