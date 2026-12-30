# laravel-go-state-machine

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-state-machine/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-state-machine/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-state-machine) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-state-machine/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%208%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`symfony/workflow`](https://github.com/symfony/workflow): weighted workflows and single-state transitions for Laravel.

Use this package to check whether an article can be approved, record the change and notify listeners. Laravel’s workflow package handles durable asynchronous work separately.

**Status:** alpha, 0.1.0.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-state-machine
```

```go
package statemachine_test

import (
	"fmt"

	sm "github.com/bowerbird-si/laravel-go-state-machine"
)

func Example() {
	net := sm.Definition{Transitions: []sm.Transition{sm.Move("approve", "draft", "live")}}
	workflow, err := sm.New(net, "article", nil, nil)
	if err != nil {
		panic(err)
	}
	var article sm.State
	if _, err := workflow.Apply(&article, "approve", nil); err != nil {
		panic(err)
	}
	fmt.Println(article)
	// Output: live
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [symfony/workflow](https://github.com/symfony/workflow) 8.2.2 (commit `265efe2ee0d0`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 25 | 20 | 5 | 0 | 8 | 2026-12-30 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-state-machine/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- `bundle` — Symfony service discovery, bundle attributes and console registration require its container. Use the Laravel adapter and explicit stores.
- `debug` — The Symfony profiler and trace collector require its debug container. Use event listeners for tracing.
- `security` — Security token, authorization and validator functions require Symfony services. Supply application variables and guards.
- `native` — Metadata uses ordered string pairs. Stores use typed attributes instead of PHP reflection. Guard messages omit PHP caller names.
- `limits` — Definitions have finite size and arc work limits. Token counts use checked signed 64-bit arithmetic.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-state-machine/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-state-machine` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
10 tests · 8 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-state-machine`](https://github.com/bowerbird-si/laravel-rust-state-machine): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [symfony/workflow](https://github.com/symfony/workflow). Its MIT licence notice is in [NOTICE](NOTICE). The Laravel integration follows the usage of [zerodahero/laravel-workflow](https://github.com/zerodahero/laravel-workflow) (MIT).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
