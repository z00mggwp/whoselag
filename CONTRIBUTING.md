# Contributing

`go vet ./... && go test ./...` must pass and the code must be formatted with `gofmt`. There are no dependencies.

- `judge.go` decides who is to blame. It is plain arithmetic, so every rule can have a test in `judge_test.go`.
- `words.go` holds the languages.
- `ping_windows.go` and `ping_unix.go` send the pings.
- `sudo test/network.sh ./whoselag 'loss 20%'` tests everything together on Linux.
