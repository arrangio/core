package tags

import (
	"testing"
)

func TestMask_FastBits(t *testing.T) {
	mask := NewMask()
	mask = mask.With(5)

	if mask.fastBits != (1 << 5) {
		t.Errorf("FastBits mismatched: expected %d, got %d", 1<<5, mask.fastBits)
	}
}

func TestMask_Has_FastBits(t *testing.T) {
	mask := NewMask().With(10)
	target := NewMask().With(10)

	if !mask.Has(target) {
		t.Error("Mask should have the bit that was set")
	}
}

func TestMask_DynamicTags_Insert(t *testing.T) {
	mask := NewMask().With(100).With(150)

	if len(mask.dynamicIDs) != 2 {
		t.Errorf("Expected 2 inserted dynamic tags, got %d", len(mask.dynamicIDs))
	}
}

func TestMask_DynamicTags_Sorting(t *testing.T) {
	mask := NewMask().With(150).With(100).With(125)
	expected := []uint16{100, 125, 150}

	for i, v := range mask.dynamicIDs {
		if v != expected[i] {
			t.Errorf("Sorting error at index %d: expected %d, got %d", i, expected[i], v)
		}
	}
}

func TestMask_Has_Negative(t *testing.T) {
	mask := NewMask().With(10)
	absent := NewMask().With(20)

	if mask.Has(absent) {
		t.Error("Mask should not have a bit that was never ever set")
	}
}

// this test ensures that branching a Mask via `With()` guarantees
// data isolation and prevents underlying array aliasing
func TestMask_Branching(t *testing.T) {
	baseMask := NewMask().With(70)

	fMask := baseMask.With(80)
	sMask := baseMask.With(90)

	if !fMask.Has(NewMask().With(80)) {
		t.Errorf("fMask has lost its tag 80, it has dynamic tags: %v", fMask.dynamicIDs)
	}

	if !sMask.Has(NewMask().With(90)) {
		t.Errorf("sMask should contain tag 90, it has dynamic tags: %v", sMask.dynamicIDs)
	}
}

func TestNewMask_VariadicAndBounds(t *testing.T) {
	empty := NewMask()
	if empty.HasTags() || empty.Count() != 0 {
		t.Fatalf("expected empty mask, got %s", empty)
	}

	m := NewMask(-1, 0, 5, 5, 63, 64, 150, MaxTagID, MaxTagID+1)
	if !m.Equal(NewMask(MaxTagID, 150, 64, 63, 5, 0)) {
		t.Fatalf("unexpected mask %s", m)
	}
	if m.Count() != 6 {
		t.Fatalf("Count() = %d, want 6", m.Count())
	}
	if got := m.String(); got != "{0, 5, 63, 64, 150, 65535}" {
		t.Fatalf("String() = %q, want %q", got, "{0, 5, 63, 64, 150, 65535}")
	}
	if empty.String() != "{}" {
		t.Fatalf("empty.String() = %q, want {}", empty.String())
	}
}

func TestMask_HasID(t *testing.T) {
	m := NewMask(0, 63, 64, MaxTagID)
	cases := []struct {
		id   int
		want bool
	}{
		{-1, false},
		{0, true},
		{1, false},
		{63, true},
		{64, true},
		{65, false},
		{MaxTagID, true},
		{MaxTagID + 1, false},
	}
	for _, tc := range cases {
		if got := m.HasID(tc.id); got != tc.want {
			t.Errorf("HasID(%d) = %v, want %v", tc.id, got, tc.want)
		}
	}
}

func TestMask_HasAndHasAny(t *testing.T) {
	m := NewMask(1, 5, 70, 90)
	if !m.Has(NewMask()) {
		t.Error("every mask should contain the empty mask")
	}
	if !m.Has(NewMask(1, 70, 90)) {
		t.Error("expected subset match")
	}
	if m.Has(NewMask(1, 80)) {
		t.Error("unexpected match for missing dynamic tag 80")
	}
	if m.Has(NewMask(70, 120)) {
		t.Error("unexpected match for missing trailing dynamic tag 120")
	}
	if !m.HasAny(NewMask(2, 5)) {
		t.Error("expected fast-bit overlap")
	}
	if !m.HasAny(NewMask(80, 90)) {
		t.Error("expected dynamic overlap")
	}
	if m.HasAny(NewMask(2, 69, 80, 100)) {
		t.Error("unexpected overlap on disjoint masks")
	}
	if m.HasAny(NewMask()) {
		t.Error("empty mask should not match HasAny")
	}
}

func TestMask_WithoutAndBranching(t *testing.T) {
	base := NewMask(3, 10, 70, 80, 90)
	// out-of-range and missing ids leave mask unchanged
	if !base.Without(-1).Equal(base) || !base.Without(MaxTagID+1).Equal(base) || !base.Without(75).Equal(base) {
		t.Fatal("Without on absent or out-of-range id mutated mask")
	}

	noFast := base.Without(10)
	if noFast.HasID(10) || !base.HasID(10) {
		t.Fatal("fast-bit Without failed")
	}

	noMid := base.Without(80)
	if noMid.HasID(80) || !noMid.HasID(70) || !noMid.HasID(90) || !base.HasID(80) {
		t.Fatal("dynamic Without failed or mutated base")
	}

	single := NewMask(70).Without(70)
	if single.HasTags() || single.dynamicIDs != nil {
		t.Fatalf("removing last dynamic tag should leave empty mask, got %+v", single)
	}
}

func TestMask_Union(t *testing.T) {
	a := NewMask(1, 3, 70, 90)
	b := NewMask(3, 4, 80, 90, 100)
	u := a.Union(b)
	want := NewMask(1, 3, 4, 70, 80, 90, 100)
	if !u.Equal(want) {
		t.Fatalf("Union = %s, want %s", u, want)
	}
	if !a.Equal(NewMask(1, 3, 70, 90)) || !b.Equal(NewMask(3, 4, 80, 90, 100)) {
		t.Fatal("Union mutated an operand")
	}

	fastOnly := NewMask(2)
	if !a.Union(fastOnly).Equal(NewMask(1, 2, 3, 70, 90)) {
		t.Fatal("Union with fast-only rhs failed")
	}
	if !fastOnly.Union(a).Equal(NewMask(1, 2, 3, 70, 90)) {
		t.Fatal("Union with fast-only lhs failed")
	}
}

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	if r.Len() != 0 {
		t.Fatalf("initial Len() = %d, want 0", r.Len())
	}
	if _, err := r.Intern(""); err == nil {
		t.Fatal("expected error for empty tag name")
	}
	if _, ok := r.ID("alpha"); ok {
		t.Fatal("unexpected id for unregistered tag")
	}
	if _, ok := r.Name(-1); ok {
		t.Fatal("unexpected name for negative id")
	}
	if _, ok := r.Name(0); ok {
		t.Fatal("unexpected name for out-of-range id")
	}

	idA := r.MustIntern("alpha")
	idB, err := r.Intern("beta")
	if err != nil {
		t.Fatalf("Intern beta: %v", err)
	}
	if idA != 0 || idB != 1 || r.Len() != 2 {
		t.Fatalf("unexpected ids/len: idA=%d idB=%d len=%d", idA, idB, r.Len())
	}
	if again, err := r.Intern("alpha"); err != nil || again != idA {
		t.Fatalf("re-intern alpha: id=%d err=%v", again, err)
	}
	if got, ok := r.ID("beta"); !ok || got != idB {
		t.Fatalf("ID(beta) = (%d, %v), want (%d, true)", got, ok, idB)
	}
	if name, ok := r.Name(idB); !ok || name != "beta" {
		t.Fatalf("Name(%d) = (%q, %v), want (beta, true)", idB, name, ok)
	}

	m := r.MustMask("alpha", "gamma")
	idG, ok := r.ID("gamma")
	if !ok || !m.Equal(NewMask(idA, idG)) {
		t.Fatalf("MustMask = %s, want {%d, %d}", m, idA, idG)
	}
	if _, err := r.Mask("alpha", ""); err == nil {
		t.Fatal("expected error from Mask with empty name")
	}

	// panic checks for MustIntern and MustMask
	assertPanics := func(fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		fn()
	}
	assertPanics(func() { r.MustIntern("") })
	assertPanics(func() { r.MustMask("") })

	// capacity overflow check without registering 65536 strings
	full := NewRegistry()
	full.names = make([]string, MaxTagID+1)
	if _, err := full.Intern("overflow"); err == nil {
		t.Fatal("expected capacity exceeded error")
	}
}
