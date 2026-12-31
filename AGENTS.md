# plugin-interface — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md)
> (opencharly/opencharly). It governs this repo. This file adds the rules only this repo has; read
> the org rulebook first. The D-numbers are rows of the umbrella's
> [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md), and the `interface` word's of this repository's
> [`DESIGN.md`](DESIGN.md).

## C0 for this repo

- `/charly-internals:plugin` — before any change to the verb or its manifest.
- `/charly-internals:go` — before any change to Go code or to `schema/interface.cue`.
- `/charly-check:check` — before a check is written or run.

## Present means up, and what was not read is an error

*Enforces: C3 (D-INTERFACE-1, D-INTERFACE-3).* **When:** you change how the verb looks at an interface. **Do:** take the
state from the flag `IFF_UP`, because `operstate` is `unknown` for a loopback interface that is up. Ask `ip` only
for a check that names an address, because many images lack it, and answer an error when it is missing: a `not`
would pass on an empty list. **Done when:** `TestAnInterfaceIsUpByItsFlag` and `TestOnlyAnAddressNeedsIP` pass.
*Detail:* `/charly-internals:plugin`.

## The schema is the one source of the input

*Enforces: C4 (D-INTERFACE-1, D-INTERFACE-2).* **When:** you change what a check may write under `interface`.
**Do:** edit `#InterfaceCheck` in `schema/interface.cue` and run `go test ./params -update`, which writes
`params/cue_types_gen.go`. `#InterfaceCheck` describes the value under the word, never the word as a key, and
none of the check's own fields, such as `run_as`, `timeout` and `retry`: they are `spec`'s, the same for
every verb. **Done when:** `TestTheSchemaTakesANameAndWhatTheInterfaceHas` has a case for the change, and
`go test ./...` passes without `-update`. *Detail:* `/charly-internals:go`, `/charly-check:check`.

## The gate

Before a push, run the commands of every class the change has, in this repository's root.

| Change class | Command |
|---|---|
| Go code or the schema | `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...` |
| A `charly.yml` | `charly box validate` |

## Where things are documented

- `README.md` — what the verb does and how a check uses it.
- `schema/interface.cue` — the input the verb takes.
