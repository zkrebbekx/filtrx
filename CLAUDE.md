# CLAUDE.md

Guidance for AI assistants and contributors working in this repository.

## What this is

`filtrx` turns annotated Go structs into safe, dynamic SQL `WHERE` clauses and
resolves Relay-style pagination, built to sit on top of
[jmoiron/sqlx](https://github.com/jmoiron/sqlx). One filter struct, decorated
once, can be filled straight from a REST query string or a GraphQL input object
and handed to the database with no further wiring — and because every legal
column and operator is fixed by the struct's types and tags, request data can
only supply values, never SQL.

## Architecture

A small, layered library. Each layer is usable on its own; `List` ties them
together.

```
tagged struct ──Where──▶ Cond tree ──Build(Dialect)──▶ SQL + args
PagingParams ──Paginate──▶ limit/offset + needsTotal
                                  └──────────── List[T] ───────────▶ []T + PageInfo
```

| File          | Responsibility                                                        |
| ------------- | -------------------------------------------------------------------- |
| `opt.go`      | `Opt[T]`, the no-pointer optional with exact JSON presence.          |
| `cond.go`     | The `Cond` predicate tree, `Build`, and the `And/Or/Eq/...` builders. |
| `dialect.go`  | `Dialect`: placeholders, identifier quoting, "all rows" limit.       |
| `holders.go`  | Generic filter holders `Range[T]`, `Match[T]`, `Text`; `Predicate`.  |
| `fulltext.go` | `FullText` holder → dialect-native full-text match.                  |
| `exists.go`   | `Exists[T]` holder → correlated `EXISTS` for one-to-many filtering.   |
| `mutate.go`   | `Query.Delete`/`Update`/`Unfiltered`: filter-driven writes.          |
| `plan.go`     | Reflection: compile a tagged struct to a `Cond`, cached per type.    |
| `paginate.go` | `PagingParams`, `PageInfo`, `Paginate`, `TruncateAt`.                |
| `keyset.go`   | `Seek`/`SeekParams`, opaque `Cursor`, keyset (seek) pagination.      |
| `connection.go`| `Connection[T]`/`ListConnection`: GraphQL Relay edges + page info.   |
| `query.go`    | `Query` builder + `List[T]`: filter + page + group + fast total + scan.|
| `integration/`| Separate module; the same BDD suite run against SQLite/Postgres/MySQL.|

The predicate tree is the safe core. Everything that accepts user input
(`Where`, the holders) compiles *down* to it; nothing concatenates SQL strings.
Keep that direction: new input surfaces should produce `Cond`, never raw SQL.

Heavy test-only dependencies (testcontainers, DB drivers) live in the nested
`integration` module so the published library stays lean — its only runtime
dependency is sqlx. Keep it that way.

## Commands

```bash
make test         # go test -race ./...
make lint         # golangci-lint and the ast-grep rules
make check    # every CI check: lint, test, tidy, fmt, vet, fix
make cover        # HTML coverage report
make integration  # real-database suite (needs Docker)
```

Always run `make lint test` before committing.

## Lint and checks

CI fails on any finding. Fix the code; do not add a `//nolint` or a config
exception without a written reason next to it. Run `make check` before you commit.

| Check | What it enforces |
| --- | --- |
| `golangci-lint` (`.golangci.yml`, pinned v2.16.0) | Correctness, security, style, modern Go, and complexity limits: gocognit 20, nestif 4, funlen 80 lines or 50 statements, at most 3 results and 8 parameters, no boolean control-flag parameters, no package-level variables except sentinel errors. depguard allows only the modules each package imports today. |
| `ast-grep` (`.ast-grep/rules`) | Tests use Given/When/Then `Convey` blocks, with no `t.Run` and no `time.Sleep`. Library code has no `panic` (except `New*`/`Must*`), `context.Background`, `log`, `os.Getenv`, or matching on error text. `cmd/` and `examples/` are programs and are exempt. |
| `go mod tidy -diff`, `gofmt -s -l`, `go vet`, `go fix -diff` | The module is tidy, the code is formatted, and the modernizers have nothing to change. |

Each ast-grep rule has examples in `.ast-grep/tests`. After you change a rule,
run `ast-grep test --skip-snapshot-tests`.

A configuration exception that stays has a reason, written next to it in
`.golangci.yml`:

- revive `unhandled-error` ignores writes to `strings.Builder` and
  `bytes.Buffer`, which never fail, and `fmt.Fprint*` into them.
- gocritic `hugeParam` is off: a config struct passed by pointer becomes
  mutable for no gain.
- gocritic `emptyFallthrough` is off: exhaustive needs every enum value named,
  and a value that shares the default's handling is written as
  `case X: fallthrough`.
- exhaustive skips `reflect.Kind`: a switch over its 27 values handles the
  kinds that apply and sends the rest to `default`.
- exhaustive checks `switch` statements, not map literals: a map keyed by an
  enum is often a set, not a full mapping.
- gocognit replaces cyclop and revive's complexity rules: a flat dispatch
  switch is easy to read.
- modernize `omitzero` is off: it changes JSON output.
- revive `unchecked-type-assertion` accepts `v, _ := x.(T)`, a visible choice
  where the type is already known. errcheck still rejects a bare `x.(T)`.
- gomoddirectives allows a local `replace`: an examples or tool module builds
  against the code in this repository.
- Test files may exceed the complexity limits, and may dot-import goconvey.
- `forbidigo` allows `fmt.Print*` and `os.Exit` in `cmd/` and `examples/`.
- ast-grep `test-uses-convey` ignores the three `integration` Test funcs. Each
  one starts a database and passes it to the shared suites, which open the
  `Convey` blocks.

## Coding standards

Follow the Go standard library style ([Effective Go](https://go.dev/doc/effective_go),
[Google Go Style Guide](https://google.github.io/styleguide/go/)).

### Comments

- **Document every exported identifier** with a doc comment starting with the
  identifier's name (`revive` enforces it).
- **Do not over-comment internal logic.** Add an inline comment only when the
  *why* is non-obvious: a chosen algorithm, an invariant, an edge case.
- Never narrate the obvious.

### Naming

- Short, lower-case package name. No `util`/`common` grab-bags.
- Receivers short and consistent (`b *builder`, `q *Query`).
- Exported names carry their package: `filtrx.Where`, not `filtrx.WhereStruct`.

### Errors

- Every error matches one sentinel with `errors.Is`:
  - `ErrCompile`: a filter or query that does not compile.
  - `ErrQuery`: the database rejected or failed the query.
  - `ErrBind`: a query string that does not bind.
  - `ErrCursor`: a keyset cursor that does not decode.
- Make a new error with `compileErrorf`, `queryErrorf`, `bindErrorf` or
  `cursorErrorf` (`errors.go`). Wrap a cause with `%w`.
- `Paginate` panics only on contradictory *programmer* arguments (First with
  Last, negatives) — never on runtime input. Input compilation returns an error.

### API design

- One obvious entry point per layer (`Where`, `Paginate`, `List`) plus a fluent
  `Query` builder. Keep the surface small.
- Zero values are meaningful: an empty filter compiles to no `WHERE`; zero
  `PagingParams` selects everything.

## Testing

- BDD `Convey` blocks ([goconvey](https://github.com/smartystreets/goconvey))
  with Given/When/Then nesting — this is the required style for all tests.
- Unit tests use `go-sqlmock` to assert exact generated SQL.
- The `integration` module runs one portable suite against SQLite (pure Go,
  always) and Postgres/MySQL (testcontainers, skipped without Docker).
- New behavior needs tests. Don't let coverage regress.

```go
func TestWhere(t *testing.T) {
    Convey("Given a tagged filter struct", t, func() {
        Convey("When a single holder field is set", func() {
            c, err := Where(userFilter{Status: Text{Eq: Some("active")}})
            Convey("Then one predicate is produced for its column", func() {
                So(err, ShouldBeNil)
                sql, _ := Build(c, Postgres)
                So(sql, ShouldEqual, `"status" = $1`)
            })
        })
    })
}
```

## Commits

- [Conventional Commits](https://www.conventionalcommits.org): `feat:`, `fix:`,
  `docs:`, `refactor:`, `test:`, `chore:`.
- Subject in imperative mood, ≤ ~72 chars. Body explains *why* when non-obvious.
