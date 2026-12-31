# sdi — developer guide

Status: draft. Generated for org-wide developer automation; review before turning this into a PR.

## Purpose

`github.com/omcrgnt/sdi` is a "wire-only" dependency-injection helper. The package never builds or mutates resources; it only connects already-materialized resources by type through the `Deps`/`Inject` pattern. Entry points: `Resolve(reg Registry) error` and the optional CI lint `CheckCycles(reg Registry) error`.

## Core types

| Entity | Role |
| --- | --- |
| `Resolve(reg Registry) error` | collect registry entries, reject typed-nil resources, then inject in registration order |
| `CheckCycles(reg Registry) error` | optional DFS over `Deps()`; reports cycles; not called by `Resolve` |
| `Depser` | `Deps() []any` — typed stubs describing required dependencies |
| `Injector` | `Inject([]any)` — receives resolved dependencies |
| `Compatible` | `Depser + Injector`; only these entities are touched by `Resolve`, the rest are skipped silently |
| `Registry` | `WalkEntries(func(res.Entry) bool)` — read-only view over the resource pool (`res.Entry`) |
| `cmd/sdigen` | code generator that emits `*_sdi_gen.go` with `Deps`/`Inject` from struct interface fields (generics supported) |

## Usage

Declare a single dependency with a one-dep stub (`T` may be an interface or a concrete type). For interfaces use only the pointer form `(*T)(nil)`; the bare form `(T)(nil)` is rejected as a nil dependency stub.

```go
func (c *Controller) Deps() []any {
    return []any{(*logger.Logger)(nil)}
}
```

Declare a many dependency with a many stub; the slice is filled in registration order (empty slice when there are no matches):

```go
func (r *MyResource) Deps() []any {
    return []any{(*io.Closer)(nil), ([]runner.StandBy)(nil)}
}
```

A resource implementing several dependency interfaces is passed once per stub; each `Inject` must type-assert its own argument.

Generate `Deps`/`Inject` boilerplate with `cmd/sdigen`, which writes `*_sdi_gen.go` from the struct's interface fields.

## Rules

1. Use `(*T)(nil)` stubs for exactly-one dependencies: 0 matches is an unresolved dependency, 1 match is injected, 2+ matches is ambiguous; the consumer never matches itself (self-skip). For interfaces only the pointer form is accepted; the bare form `(T)(nil)` is rejected as a nil dependency stub.
2. Use `([]T)(nil)` stubs for many dependencies; the slice arrives in registration order.
3. Use interface stubs for interface matching (`Implements`) and concrete-type stubs for exact type equality.
4. Prefer generating `Deps`/`Inject` with `cmd/sdigen` instead of writing them by hand.
5. Do pass only resources into the registry: typed-nil resources (nil pointer/interface/map/slice/chan/func) are rejected with `ErrNilResource` before any `Inject`, so injection is never partial; `(*T)(nil)` stubs in `Deps()` are descriptors, not resources.
6. Do read other resources' injected state in `StandBy` (and later lifecycle stages): `Inject` runs in one pass, not in `Deps` graph order.
7. Do allow cyclic `Deps`; run `CheckCycles` as an optional CI lint when a strict DAG is desired.

## Integration

- Direct dependencies: `omcrgnt/res` (registry `Entry`/`WalkEntries`) and `golang.org/x/tools` (used only by `cmd/sdigen`).
- The package has no `use` packages: only the root package and `cmd/sdigen`.
- Pipeline position: `app.Bootstrap` calls `sdi.Resolve(registry)` after `unique.Merge`/`Transform` and before assembling the `App`; afterwards `runner.Runner` receives `[]StandBy`, `[]Starter`, `[]Closer` in registration order.
- Override of same-type resources goes through `Replaceable` + explicit replacement before `Resolve`; it is not an `sdi` concern.
