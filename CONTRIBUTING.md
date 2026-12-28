# Contributing to sessreel

```bash
gofmt -w .
go vet ./...
go test -count=1 -race -cover ./...
./scripts/smoke.sh
```
