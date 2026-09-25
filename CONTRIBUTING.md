# Contributing

Start with [getting started](docs/getting-started.md), then run `make demo` against the synthetic corpus. Keep private documents, tokens, and local databases out of commits.

## Scope a change

Explain the concrete failure or behavior you are changing. Prefer a focused patch with one clear purpose. Add a regression test for a behavior change; use existing storage, API, or React test patterns rather than introducing a separate test framework.

## Validate

```sh
make check
go test -race ./...
go vet ./...
```

For UI changes, inspect the running application at desktop and narrow widths. Exercise the control you changed against the real API, including its failure state. Screenshots should come from a running application with synthetic data. See [demo capture](docs/demo.md).

For search changes, run the benchmark harness from [the benchmark guide](docs/benchmarks.md). Keep corpus, query labels, command, platform, and limitations alongside any claimed result. Do not compare unrelated datasets or present synthetic results as production performance.

## Pull requests

Describe the problem, final behavior, and validation. Include screenshots when the visible interface changes. Call out known limitations that affect a reviewer or user. Preserve compatibility aliases unless the change explicitly documents a migration.

The historical Go module name and some local-storage keys still contain `slice`; these are compatibility identifiers. The public product name is Enterprise Knowledge Base System (EKB).
