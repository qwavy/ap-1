# Assignment 1. Library loans in Go

- Name: Nursultan Ramazanov
- Group: SE-2519
- Repository: https://github.com/qwavy/ap-1

## How to run

Requires Go 1.26 or later. Run these commands from the folder that contains `go.mod`:

```sh
go run .        # demonstration; the output matches expected.txt
go test ./...   # tests
```

## Design

Package `catalog` holds the data and the loan rules. Package `main` runs the
demonstration and does all console output.

### Why both a slice and a map

The slice `[]Book` keeps books in arrival order, which a Go map does not
guarantee when iterated. The map `map[int]int` stores the position of each ID in
the slice, so a lookup does not have to scan all books. Books are never removed,
so stored positions stay valid. `Books()` returns a copy of the slice, so the
caller cannot change the catalog through it.

The zero value `var c catalog.Catalog` works: reading a nil map is safe,
appending to a nil slice is safe, and `Add` creates the map before the first write.

### How a missing ID differs from position zero

Indexing a map with a missing key returns the zero value `0`, which is also the
position of the first book. The code therefore uses the two-value form
`pos, ok := c.index[id]`: `ok` is false only when the key is absent.

### Deferred calls

`main` registers `defer fmt.Println("CLOSED")` first and
`defer printSummary(&c)` second. Deferred calls run in last-in, first-out order,
so the summary prints before `CLOSED`.

The arguments of a deferred call are evaluated when `defer` is executed, but the
function body runs when `main` returns. `&c` is the address of the catalog, taken
while it is still empty. `printSummary` reads the books through that pointer only
at the end, so it counts the final state.

## Additional checks

| # | Starting state | Request | Expected result | Actual result and state afterwards |
|---|----------------|---------|-----------------|------------------------------------|
| 1 | Book 7 "Solaris" on loan for 30 days | `Borrow(7, 31)` | `INVALID_DAYS` (the period is checked before the loan status), loan unchanged | `INVALID_DAYS`; `{7 Solaris 30}` |
| 2 | Book 42 "Dune" on loan for 14 days | `Return(42)` twice | `OK`, then `AVAILABLE`; book stays available | `OK`, `AVAILABLE`; `{42 Dune 0}` |

## Sources and AI assistance

Sources: the assignment brief and the supplied starter project.

Generative AI (Claude Code, Anthropic) wrote the implementation in
`catalog/catalog.go` and `main.go` and drafted this README. The result was
verified by the AI running `go fmt`, `go vet` and `go test ./...`, comparing the
output of `go run .` with `expected.txt`, and running the two checks above in a
temporary test.
