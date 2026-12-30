# Migrating from PHP

| Symfony | Go |
| --- | --- |
| `DefinitionBuilder` | `Builder` |
| `MethodMarkingStore` | `State / Marking` |
| `Workflow::can` | `Can` |
| `Workflow::apply` | `Apply` |
| `getEnabledTransitions` | `GetEnabledTransitions` |
| `getEnabledTransition` | `GetEnabledTransition` |
| `buildTransitionBlockerList` | `BuildTransitionBlockerList` |
| `Registry::get` | `Registry.Get` |
| `DumperInterface::dump` | `Definition.Dump` |

## Differences from PHP

- `bundle` — Symfony service discovery, bundle attributes and console registration require its container. Use the Laravel adapter and explicit stores.
- `debug` — The Symfony profiler and trace collector require its debug container. Use event listeners for tracing.
- `security` — Security token, authorization and validator functions require Symfony services. Supply application variables and guards.
- `native` — Metadata uses ordered string pairs. Stores use typed attributes instead of PHP reflection. Guard messages omit PHP caller names.
- `limits` — Definitions have finite size and arc work limits. Token counts use checked signed 64-bit arithmetic.
