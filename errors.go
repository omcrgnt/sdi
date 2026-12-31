package sdi

import "errors"

var (
	ErrAmbiguousDependency  = errors.New("ambiguous dependency")
	ErrUnresolvedDependency = errors.New("unresolved dependency")

	// ErrNilResource reports a typed-nil value registered as a resource, e.g.
	// (*T)(nil) or ([]T)(nil) stored in the registry. [Resolve] rejects such
	// resources before calling any Inject, so dependency injection is never
	// partial. Dependency stubs returned by Depser.Deps are not resources and
	// are not affected by this check.
	ErrNilResource = errors.New("nil resource")
)
