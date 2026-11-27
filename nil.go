package sdi

import "reflect"

// isNilResource reports whether v is nil or an interface holding a typed-nil
// value of a nilable kind: pointer, interface, map, slice, chan, or func.
//
// It is applied only to registry entry values. Dependency stubs returned by
// Depser.Deps — (*T)(nil) and ([]T)(nil) — are type descriptors, not resources,
// and must never be rejected by this check.
func isNilResource(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}
