package sdi

import (
	"errors"
	"strings"
	"testing"

	"github.com/omcrgnt/res/restest"
)

// --- Mocks (конвенция deps + embed) ---

type mockRepo interface {
	Do()
}

type repoImpl struct{}

func (r *repoImpl) Do() {}

type deps struct {
	repo mockRepo
}

type mockService struct {
	deps
}

func (s *mockService) Deps() []any {
	return []any{(*mockRepo)(nil)}
}

func (s *mockService) Inject(args []any) {
	for _, arg := range args {
		if v, ok := arg.(mockRepo); ok {
			s.repo = v
		}
	}
}

type circularA interface{ A() }
type circularB interface{ B() }

type structA struct{}

func (s *structA) A()           {}
func (s *structA) Deps() []any  { return []any{(*circularB)(nil)} }
func (s *structA) Inject([]any) {}

type structB struct{}

func (s *structB) B()           {}
func (s *structB) Deps() []any  { return []any{(*circularA)(nil)} }
func (s *structB) Inject([]any) {}

func TestResolve(t *testing.T) {
	t.Run("success resolve and inject order", func(t *testing.T) {
		svc := &mockService{}
		repo := &repoImpl{}

		err := Resolve(restest.With(svc, repo))
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if svc.repo == nil {
			t.Fatal("dependency was not injected")
		}
	})

	t.Run("Resolve wires mutual deps", func(t *testing.T) {
		if err := Resolve(restest.With(&structA{}, &structB{})); err != nil {
			t.Errorf("expected no error, got %v", err)
		}
	})

	t.Run("unresolved dependency error", func(t *testing.T) {
		err := Resolve(restest.With(&mockService{}))
		if err == nil || !errors.Is(err, ErrUnresolvedDependency) || !strings.Contains(err.Error(), "unresolved dependency") {
			t.Errorf("expected unresolved error, got %v", err)
		}
	})

	t.Run("ambiguous interface dependency error", func(t *testing.T) {
		err := Resolve(restest.With(
			&mockService{},
			&repoImpl{},
			&repoImpl{},
		))
		if err == nil || !isAmbiguousErr(err) {
			t.Errorf("expected ambiguous error, got %v", err)
		}
	})

	t.Run("interface matching unchanged", func(t *testing.T) {
		svc := &mockService{}
		repo := &repoImpl{}

		if err := Resolve(restest.With(svc, repo)); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if svc.repo == nil {
			t.Fatal("interface dependency was not injected")
		}
	})
}

type reader interface{ Read() }
type writer interface{ Write() }

type rwImpl struct{}

func (*rwImpl) Read()  {}
func (*rwImpl) Write() {}

type rwConsumer struct {
	reader reader
	writer writer
	args   []any
}

func (c *rwConsumer) Deps() []any {
	return []any{(*reader)(nil), (*writer)(nil)}
}

func (c *rwConsumer) Inject(args []any) {
	c.args = append([]any(nil), args...)
	for _, arg := range args {
		if v, ok := arg.(reader); ok {
			c.reader = v
		}
		if v, ok := arg.(writer); ok {
			c.writer = v
		}
	}
}

func TestResolve_oneResourceMatchesSeveralInterfaceDeps(t *testing.T) {
	impl := &rwImpl{}
	consumer := &rwConsumer{}

	if err := Resolve(restest.With(consumer, impl)); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(consumer.args) != 2 {
		t.Fatalf("args=%d, want 2 (one entry per Deps stub)", len(consumer.args))
	}
	if consumer.args[0] != impl || consumer.args[1] != impl {
		t.Fatalf("both args must be the same resource, got %#v", consumer.args)
	}
	if consumer.reader == nil {
		t.Fatal("reader was not assigned")
	}
	if consumer.writer == nil {
		t.Fatal("writer was not assigned")
	}
}

type concreteConsumer struct {
	repo *repoImpl
}

func (c *concreteConsumer) Deps() []any {
	return []any{(*repoImpl)(nil)}
}

func (c *concreteConsumer) Inject(args []any) {
	for _, arg := range args {
		if v, ok := arg.(*repoImpl); ok {
			c.repo = v
		}
	}
}

type apiHandler struct{}
type otherHandler struct{}
type techHandler struct{}

type needsAPI struct {
	handler *apiHandler
}

func (n *needsAPI) Deps() []any {
	return []any{(*apiHandler)(nil)}
}

func (n *needsAPI) Inject(args []any) {
	for _, arg := range args {
		if h, ok := arg.(*apiHandler); ok {
			n.handler = h
		}
	}
}

type mainSrv struct {
	handler *apiHandler
}

func (s *mainSrv) Deps() []any {
	return []any{(*apiHandler)(nil)}
}

func (s *mainSrv) Inject(args []any) {
	for _, arg := range args {
		if h, ok := arg.(*apiHandler); ok {
			s.handler = h
		}
	}
}

type techSrv struct {
	handler *techHandler
}

func (s *techSrv) Deps() []any {
	return []any{(*techHandler)(nil)}
}

func (s *techSrv) Inject(args []any) {
	for _, arg := range args {
		if h, ok := arg.(*techHandler); ok {
			s.handler = h
		}
	}
}

func TestResolveConcreteMatching(t *testing.T) {
	t.Run("concrete type resolve", func(t *testing.T) {
		consumer := &concreteConsumer{}
		repo := &repoImpl{}

		if err := Resolve(restest.With(consumer, repo)); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if consumer.repo != repo {
			t.Fatal("concrete dependency was not injected")
		}
	})

	t.Run("concrete type unresolved", func(t *testing.T) {
		consumer := &needsAPI{}
		other := &otherHandler{}

		err := Resolve(restest.With(consumer, other))
		if err == nil || !errors.Is(err, ErrUnresolvedDependency) || !strings.Contains(err.Error(), "unresolved dependency") {
			t.Errorf("expected unresolved error, got %v", err)
		}
	})

	t.Run("concrete type ambiguous", func(t *testing.T) {
		consumer := &concreteConsumer{}

		err := Resolve(restest.With(
			consumer,
			&repoImpl{},
			&repoImpl{},
		))
		if err == nil || !isAmbiguousErr(err) {
			t.Errorf("expected ambiguous error, got %v", err)
		}
	})

	t.Run("two handlers via concrete type", func(t *testing.T) {
		api := &apiHandler{}
		tech := &techHandler{}
		main := &mainSrv{}
		technical := &techSrv{}

		if err := Resolve(restest.With(api, tech, main, technical)); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if main.handler != api {
			t.Fatal("main server did not receive api handler")
		}
		if technical.handler != tech {
			t.Fatal("technical server did not receive tech handler")
		}
	})
}

type readiness interface {
	Ready() bool
}

type readyA struct{}

func (readyA) Ready() bool { return true }

type readyB struct{}

func (readyB) Ready() bool { return true }

type manyReadinessConsumer struct {
	items []readiness
}

func (m *manyReadinessConsumer) Deps() []any {
	return []any{([]readiness)(nil)}
}

func (m *manyReadinessConsumer) Inject(args []any) {
	for _, arg := range args {
		if v, ok := arg.([]readiness); ok {
			m.items = v
		}
	}
}

type manyRepoConsumer struct {
	repos []*repoImpl
}

func (c *manyRepoConsumer) Deps() []any {
	return []any{([]*repoImpl)(nil)}
}

func (c *manyRepoConsumer) Inject(args []any) {
	for _, arg := range args {
		if v, ok := arg.([]*repoImpl); ok {
			c.repos = v
		}
	}
}

func isAmbiguousErr(err error) bool {
	return err != nil && (errors.Is(err, ErrAmbiguousDependency) ||
		strings.Contains(err.Error(), "ambiguous dependency"))
}

func TestResolve_manyDependencies(t *testing.T) {
	t.Run("many injects all implementations", func(t *testing.T) {
		consumer := &manyReadinessConsumer{}
		a := readyA{}
		b := readyB{}

		if err := Resolve(restest.With(consumer, a, b)); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(consumer.items) != 2 {
			t.Fatalf("expected 2 readiness items, got %d", len(consumer.items))
		}
	})

	t.Run("many empty slice when no implementors", func(t *testing.T) {
		consumer := &manyReadinessConsumer{}
		if err := Resolve(restest.With(consumer)); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(consumer.items) != 0 {
			t.Fatalf("expected 0 readiness items, got %d", len(consumer.items))
		}
	})

	t.Run("many skips dedup for duplicate interfaces", func(t *testing.T) {
		consumer := &manyReadinessConsumer{}
		if err := Resolve(restest.With(consumer, readyA{}, readyB{})); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("one still ambiguous with duplicates", func(t *testing.T) {
		err := Resolve(restest.With(
			&mockService{},
			&repoImpl{},
			&repoImpl{},
		))
		if err == nil || !isAmbiguousErr(err) {
			t.Errorf("expected ambiguous error, got %v", err)
		}
	})

	t.Run("many concrete slice", func(t *testing.T) {
		consumer := &manyRepoConsumer{}
		r1 := &repoImpl{}
		r2 := &repoImpl{}

		if err := Resolve(restest.With(consumer, r1, r2)); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(consumer.repos) != 2 {
			t.Fatalf("expected 2 repos, got %d", len(consumer.repos))
		}
	})
}

func TestCheckCycles(t *testing.T) {
	reg := restest.With(&structA{}, &structB{})

	if err := CheckCycles(reg); err == nil || !strings.Contains(err.Error(), "circular dependency") {
		t.Errorf("expected circular dependency error, got %v", err)
	}

	if err := Resolve(reg); err != nil {
		t.Errorf("Resolve with mutual deps: expected no error, got %v", err)
	}
}

// spyConsumer records Inject calls; Deps is intentionally empty.
type spyConsumer struct {
	injected bool
}

func (s *spyConsumer) Deps() []any { return nil }

func (s *spyConsumer) Inject([]any) { s.injected = true }

func assertNilResourceErr(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ErrNilResource) {
		t.Fatalf("expected ErrNilResource, got %v", err)
	}
}

func TestResolve_rejectsNilResources(t *testing.T) {
	var nilPtr *repoImpl
	var typedNilIface mockRepo = (*repoImpl)(nil)
	var nilMap map[string]int
	var nilSlice []int
	var nilChan chan int
	var nilFunc func()

	cases := []struct {
		name string
		val  any
	}{
		{"typed nil pointer", nilPtr},
		{"typed nil interface", typedNilIface},
		{"typed nil map", nilMap},
		{"typed nil slice", nilSlice},
		{"typed nil chan", nilChan},
		{"typed nil func", nilFunc},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			consumer := &spyConsumer{}

			err := Resolve(restest.With(consumer, tc.val))
			assertNilResourceErr(t, err)
			if consumer.injected {
				t.Fatal("Inject must not be called for a nil resource")
			}
		})
	}
}

func TestResolve_nilResourceDoesNotPartiallyInject(t *testing.T) {
	first := &spyConsumer{}
	second := &spyConsumer{}
	var repo *repoImpl

	err := Resolve(restest.With(first, second, repo))
	assertNilResourceErr(t, err)
	if first.injected || second.injected {
		t.Fatalf("Inject must not be called before validation: first=%v second=%v",
			first.injected, second.injected)
	}
}

func TestResolve_depsStubsAreNotNilResources(t *testing.T) {
	t.Run("pointer stub without implementors", func(t *testing.T) {
		err := Resolve(restest.With(&mockService{}))
		if errors.Is(err, ErrNilResource) {
			t.Fatalf("Deps pointer stub must not be treated as a nil resource: %v", err)
		}
		if err == nil || !errors.Is(err, ErrUnresolvedDependency) || !strings.Contains(err.Error(), "unresolved dependency") {
			t.Fatalf("expected unresolved dependency error, got %v", err)
		}
	})

	t.Run("slice stub without implementors", func(t *testing.T) {
		if err := Resolve(restest.With(&manyReadinessConsumer{})); err != nil {
			t.Fatalf("Deps slice stub must not be treated as a nil resource: %v", err)
		}
	})
}

func TestCheckCycles_rejectsNilResources(t *testing.T) {
	var repo *repoImpl

	err := CheckCycles(restest.With(repo))
	assertNilResourceErr(t, err)
}

func TestIsNilResource(t *testing.T) {
	var nilPtr *repoImpl
	var nilIface mockRepo
	var typedNilIface mockRepo = (*repoImpl)(nil)
	var nilMap map[string]int
	var nilSlice []int
	var nilChan chan int
	var nilFunc func()

	cases := []struct {
		name string
		val  any
		want bool
	}{
		{"nil", nil, true},
		{"nil pointer", nilPtr, true},
		{"nil interface", nilIface, true},
		{"interface holding typed nil pointer", typedNilIface, true},
		{"nil map", nilMap, true},
		{"nil slice", nilSlice, true},
		{"nil chan", nilChan, true},
		{"nil func", nilFunc, true},
		{"non-nil pointer", &repoImpl{}, false},
		{"non-nil empty slice", []int{}, false},
		{"non-nil empty map", map[string]int{}, false},
		{"non-nil func", func() {}, false},
		{"non-nil value", 42, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isNilResource(tc.val); got != tc.want {
				t.Fatalf("isNilResource(%#v) = %v, want %v", tc.val, got, tc.want)
			}
		})
	}
}
