# Getting started

This page shows how to add laravel-go-state-machine to a project and where to go from there.

Add the module:

```sh
go get github.com/bowerbird-si/laravel-go-state-machine
```

Then follow the quick start in the [README](https://github.com/bowerbird-si/laravel-go-state-machine#quick-start).

## Laravel

Define a `laravelstate.Config` in `config/workflows.go` and add it to `laravel.Options.Packages`. Resolve the request registry with `laravelstate.From(ctx)`. Map a model field with `laravelstate.Attribute` and register guards with `ListenAtDispatch` so they run before the transition. The command `workflow:dump article mermaid` prints source. Import the `guard` subpackage for expression guards.

Save the model in the same transaction as the surrounding operation. A failed listener can run after a state has been written. Give guards trusted expressions and expose only the values they need.
