## What changed

## How tested

- [ ] `go test ./logger/... -v` passes
- [ ] Edge cases considered: double WriteHeader, implicit 200, panic, flushing handler, query string

## Checklist

- [ ] Log field names stay stable, or the break is called out
- [ ] No bodies, auth headers, or query secrets logged
- [ ] Limitations stay honest in README
