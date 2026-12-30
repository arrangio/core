package grid_test

import (
	"math"
	"testing"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/tags"
)

func TestGrid(t *testing.T) {
	tests := []GridTestCase{
		{
			Name: "Query an empty grid",
			Actions: []GridAction{
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 0, Y: 0, Z: 0},
					QueryMax: geometry.Point64{X: 10, Y: 10, Z: 10},
					Expected: []uint64{},
				},
			},
		},
		{
			Name: "Insert and query",
			Actions: []GridAction{
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10, Y: 10, Z: 10}, W: 5, H: 5, D: 5},
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 8, Y: 8, Z: 8},
					QueryMax: geometry.Point64{X: 16, Y: 16, Z: 16},
					Expected: []uint64{1},
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 100, Y: 100, Z: 100},
					QueryMax: geometry.Point64{X: 120, Y: 120, Z: 120},
					Expected: []uint64{},
				},
			},
		},
		{
			Name: "Object is inside 4 grid cells",
			Actions: []GridAction{
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 42, Anchor: geometry.Point64{X: 6, Y: 6, Z: 0}, W: 4, H: 4, D: 1},
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 0, Y: 0, Z: 0},
					QueryMax: geometry.Point64{X: 7, Y: 7, Z: 1},
					Expected: []uint64{42},
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 8, Y: 8, Z: 0},
					QueryMax: geometry.Point64{X: 15, Y: 15, Z: 1},
					Expected: []uint64{42},
				},
			},
		},
		{
			Name: "Objects overlap in many cells",
			Actions: []GridAction{
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 10, Anchor: geometry.Point64{X: 1, Y: 1, Z: 1}, W: 2, H: 2, D: 2},
				},
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 20, Anchor: geometry.Point64{X: 3, Y: 3, Z: 3}, W: 2, H: 2, D: 2},
				},
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 30, Anchor: geometry.Point64{X: 5, Y: 5, Z: 5}, W: 2, H: 2, D: 2},
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 0, Y: 0, Z: 0},
					QueryMax: geometry.Point64{X: 7, Y: 7, Z: 7},
					Expected: []uint64{10, 20, 30},
				},
			},
		},
		{
			Name: "Deleting object from the middle of a linked list",
			Actions: []GridAction{
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 2, Y: 2, Z: 2}, W: 1, H: 1, D: 1},
				},
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 3, Y: 3, Z: 3}, W: 1, H: 1, D: 1},
				},
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 3, Anchor: geometry.Point64{X: 4, Y: 4, Z: 4}, W: 1, H: 1, D: 1},
				},
				{
					Type:     Remove,
					EntityID: 2,
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 0, Y: 0, Z: 0},
					QueryMax: geometry.Point64{X: 7, Y: 7, Z: 7},
					Expected: []uint64{1, 3},
				},
			},
		},
		{
			Name: "Full cycle of working with grid",
			Actions: []GridAction{
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 100, Anchor: geometry.Point64{X: 10, Y: 10, Z: 10}, W: 2, H: 2, D: 2},
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 0, Y: 0, Z: 0},
					QueryMax: geometry.Point64{X: 20, Y: 20, Z: 20},
					Expected: []uint64{100},
				},
				{
					Type:     Remove,
					EntityID: 100,
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 0, Y: 0, Z: 0},
					QueryMax: geometry.Point64{X: 20, Y: 20, Z: 20},
					Expected: []uint64{},
				},
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 100, Anchor: geometry.Point64{X: 10, Y: 10, Z: 10}, W: 2, H: 2, D: 2},
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 0, Y: 0, Z: 0},
					QueryMax: geometry.Point64{X: 20, Y: 20, Z: 20},
					Expected: []uint64{100},
				},
			},
		},
		{
			Name: "Working with negative coordinates",
			GridConfig: &GridConfig{
				ShiftBits:         4,
				MinX:              -500,
				MinY:              -500,
				MinZ:              -500,
				MaxX:              500,
				MaxY:              500,
				MaxZ:              500,
				MaxObjectsPerCell: 50,
			},
			Actions: []GridAction{
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 55, Anchor: geometry.Point64{X: -100, Y: -200, Z: -50}, W: 10, H: 10, D: 10},
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: -110, Y: -210, Z: -60},
					QueryMax: geometry.Point64{X: -80, Y: -180, Z: -30},
					Expected: []uint64{55},
				},
			},
		},
		{
			Name: "Dynamic growth on insertion limits",
			GridConfig: &GridConfig{
				MaxObjectsPerCell: 0,
			},
			Actions: []GridAction{
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10, Y: 10, Z: 10}, W: 5, H: 5, D: 5},
				},
			},
		},
		{
			Name: "Move object partially out of old cells",
			Actions: []GridAction{
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 7, Anchor: geometry.Point64{X: 6, Y: 6, Z: 6}, W: 4, H: 4, D: 4},
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 0, Y: 0, Z: 0},
					QueryMax: geometry.Point64{X: 7, Y: 7, Z: 7},
					Expected: []uint64{7},
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 8, Y: 8, Z: 8},
					QueryMax: geometry.Point64{X: 15, Y: 15, Z: 15},
					Expected: []uint64{7},
				},
				{
					Type:     Move,
					EntityID: 7,
					MoveDx:   4, // Move out of cell 0, completely into cell 1
					MoveDy:   4,
					MoveDz:   4,
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 0, Y: 0, Z: 0},
					QueryMax: geometry.Point64{X: 7, Y: 7, Z: 7},
					Expected: []uint64{},
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 8, Y: 8, Z: 8},
					QueryMax: geometry.Point64{X: 15, Y: 15, Z: 15},
					Expected: []uint64{7},
				},
			},
		},
		{
			Name: "Move object completely out of old cells",
			Actions: []GridAction{
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 15, Anchor: geometry.Point64{X: 10, Y: 10, Z: 10}, W: 1, H: 1, D: 1},
				},
				{
					Type:     Move,
					EntityID: 15,
					MoveDx:   100, // Move far away to a completely different set of cells
					MoveDy:   0,
					MoveDz:   0,
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 8, Y: 8, Z: 8},
					QueryMax: geometry.Point64{X: 15, Y: 15, Z: 15},
					Expected: []uint64{},
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 104, Y: 8, Z: 8},
					QueryMax: geometry.Point64{X: 111, Y: 15, Z: 15},
					Expected: []uint64{15},
				},
			},
		},
		{
			Name: "Move object within the exact same cells",
			Actions: []GridAction{
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 99, Anchor: geometry.Point64{X: 1, Y: 1, Z: 1}, W: 2, H: 2, D: 2},
				},
				{
					Type:     Move,
					EntityID: 99,
					MoveDx:   1, // Small sub-cell movement, doesn't cross cell boundaries
					MoveDy:   1,
					MoveDz:   1,
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 0, Y: 0, Z: 0},
					QueryMax: geometry.Point64{X: 7, Y: 7, Z: 7},
					Expected: []uint64{99},
				},
			},
		},
		{
			Name: "Move object out of grid boundaries",
			GridConfig: &GridConfig{
				ShiftBits:         3,
				MinX:              0, MinY: 0, MinZ: 0,
				MaxX:              100, MaxY: 100, MaxZ: 100,
				MaxObjectsPerCell: 10,
			},
			Actions: []GridAction{
				{
					Type:   Insert,
					Entity: &entity.TestEntity{ID: 5, Anchor: geometry.Point64{X: 10, Y: 10, Z: 10}, W: 5, H: 5, D: 5},
				},
				{
					Type:     Move,
					EntityID: 5,
					MoveDx:   -50, // Move into negative coordinates (outside the configured 0..100 grid)
					MoveDy:   -50,
					MoveDz:   -50,
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 0, Y: 0, Z: 0},
					QueryMax: geometry.Point64{X: 20, Y: 20, Z: 20},
					Expected: []uint64{},
				},
				{
					Type:     Move,
					EntityID: 5,
					MoveDx:   60, // Move back into valid grid bounds
					MoveDy:   60,
					MoveDz:   60,
				},
				{
					Type:     Query,
					QueryMin: geometry.Point64{X: 20, Y: 20, Z: 20},
					QueryMax: geometry.Point64{X: 30, Y: 30, Z: 30},
					Expected: []uint64{5},
				},
			},
		},
	}

	for _, tc := range tests {
		RunGridTest(t, tc)
	}
}

func TestNewGrid_Validation(t *testing.T) {
	tests := []struct {
		name              string
		shiftBits         uint8
		minX, minY, minZ  int64
		maxX, maxY, maxZ  int64
		maxObjectsPerCell int
		wantErr           bool
	}{
		{
			name:              "valid bounds",
			shiftBits:         4,
			minX:              0, minY: 0, minZ: 0,
			maxX:              64, maxY: 64, maxZ: 64,
			maxObjectsPerCell: 16,
			wantErr:           false,
		},
		{
			name:              "inverted one axis",
			shiftBits:         4,
			minX:              100, minY: 0, minZ: 0,
			maxX:              0, maxY: 64, maxZ: 64,
			maxObjectsPerCell: 16,
			wantErr:           true,
		},
		{
			name:              "inverted two axes",
			shiftBits:         4,
			minX:              100, minY: 100, minZ: 0,
			maxX:              0, maxY: 0, maxZ: 64,
			maxObjectsPerCell: 16,
			wantErr:           true,
		},
		{
			name:              "zero width axis",
			shiftBits:         4,
			minX:              10, minY: 0, minZ: 0,
			maxX:              10, maxY: 64, maxZ: 64,
			maxObjectsPerCell: 16,
			wantErr:           false,
		},
		{
			name:              "negative maxObjectsPerCell",
			shiftBits:         4,
			minX:              0, minY: 0, minZ: 0,
			maxX:              64, maxY: 64, maxZ: 64,
			maxObjectsPerCell: -1,
			wantErr:           true,
		},
		{
			name:              "shiftBits too large",
			shiftBits:         62,
			minX:              0, minY: 0, minZ: 0,
			maxX:              64, maxY: 64, maxZ: 64,
			maxObjectsPerCell: 16,
			wantErr:           true,
		},
		{
			name:              "multiplication overflow wrap",
			shiftBits:         0,
			minX:              0, minY: 0, minZ: 0,
			maxX:              1 << 22, maxY: 1 << 22, maxZ: 1 << 22,
			maxObjectsPerCell: 16,
			wantErr:           true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, err := grid.NewGrid[*entity.Entity](tc.shiftBits, tc.minX, tc.minY, tc.minZ, tc.maxX, tc.maxY, tc.maxZ, tc.maxObjectsPerCell)
			if tc.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if g == nil {
				t.Errorf("expected non-nil grid")
			}
		})
	}
}

func TestGrid_OutOfBoundsReporting(t *testing.T) {
	g, err := grid.NewGrid[*entity.Entity](3, 0, 0, 0, 64, 64, 64, 64)
	if err != nil {
		t.Fatalf("NewGrid failed: %v", err)
	}

	makeEntity := func(id uint64, x, y, z int64, w, h, d int16) *entity.Entity {
		def := &entity.EntityDef{Shape: &geometry.Box{W: w, H: h, D: d}}
		return entity.NewEntity(def, id, tags.NewMask(), geometry.Point64{X: x, Y: y, Z: z})
	}

	if !g.InBounds(geometry.Point64{X: 0, Y: 0, Z: 0}, geometry.Point64{X: 64, Y: 64, Z: 64}) {
		t.Errorf("expected [0, 64)^3 to be in bounds")
	}
	if g.InBounds(geometry.Point64{X: -1, Y: 0, Z: 0}, geometry.Point64{X: 10, Y: 10, Z: 10}) {
		t.Errorf("expected [-1, 10) to be out of bounds")
	}
	if g.InBounds(geometry.Point64{X: 0, Y: 0, Z: 0}, geometry.Point64{X: 65, Y: 10, Z: 10}) {
		t.Errorf("expected [0, 65) to be out of bounds")
	}

	inside := makeEntity(1, 0, 0, 0, 10, 10, 10)
	if !g.Insert(inside) {
		t.Errorf("Insert(inside) = false, want true")
	}

	partial := makeEntity(2, 60, 0, 0, 10, 10, 10)
	if g.Insert(partial) {
		t.Errorf("Insert(partial out of bounds) = true, want false")
	}

	outside := makeEntity(3, 100, 100, 100, 10, 10, 10)
	if g.Insert(outside) {
		t.Errorf("Insert(outside) = true, want false")
	}

	// Move inside -> outside should return false and remove from old cells
	oldMin, oldMax := inside.WorldBounds()
	newAnchor := geometry.Point64{X: 200, Y: 200, Z: 200}
	newMin, newMax := inside.BoundsAt(newAnchor, 0)
	inside.State.Anchor = newAnchor
	if g.Move(inside, oldMin, oldMax, newMin, newMax) {
		t.Errorf("Move(to outside) = true, want false")
	}

	qc := grid.NewQueryContext[*entity.Entity](16)
	res := g.QueryBuf(geometry.Point64{X: 0, Y: 0, Z: 0}, geometry.Point64{X: 64, Y: 64, Z: 64}, qc)
	for _, item := range res {
		if item.ID == inside.ID {
			t.Errorf("entity 1 should have been removed from old cells after moving outside")
		}
	}

	// Move back inside -> returns true
	inside.State.Anchor = geometry.Point64{}
	if !g.Move(inside, newMin, newMax, oldMin, oldMax) {
		t.Errorf("Move(back inside) = false, want true")
	}
}

func TestGrid_OutOfBoundsCollisionSymmetry(t *testing.T) {
	g, err := grid.NewGrid[*entity.Entity](3, 0, 0, 0, 64, 64, 64, 64)
	if err != nil {
		t.Fatalf("NewGrid failed: %v", err)
	}

	makeEntity := func(id uint64, x, y, z int64, w, h, d int16) *entity.Entity {
		def := &entity.EntityDef{Shape: &geometry.Box{W: w, H: h, D: d}}
		return entity.NewEntity(def, id, tags.NewMask(), geometry.Point64{X: x, Y: y, Z: z})
	}

	a := makeEntity(1, -20, 0, 0, 20, 10, 10) // [-20, 0) completely outside
	b := makeEntity(2, -10, 0, 0, 20, 10, 10) // [-10, 10) straddles boundary

	if g.Insert(a) {
		t.Fatal("Insert(a) = true, want false for out-of-bounds entity")
	}
	if g.Insert(b) {
		t.Fatal("Insert(b) = true, want false for straddling entity")
	}

	qc := grid.NewQueryContext[*entity.Entity](8)
	hasID := func(items []*entity.Entity, id uint64) bool {
		for _, it := range items {
			if it.ID == id {
				return true
			}
		}
		return false
	}

	aMin, aMax := a.WorldBounds()
	bMin, bMax := b.WorldBounds()
	if !hasID(g.QueryBuf(bMin, bMax, qc), a.ID) {
		t.Fatal("expected query around straddling b to find out-of-bounds a")
	}
	if !hasID(g.QueryBuf(aMin, aMax, qc), b.ID) {
		t.Fatal("expected query around out-of-bounds a to find straddling b")
	}

	g.Remove(a)
	if hasID(g.QueryBuf(bMin, bMax, qc), a.ID) {
		t.Fatal("expected a removed from query around b")
	}
	if hasID(g.QueryBuf(aMin, aMax, qc), a.ID) {
		t.Fatal("expected a removed from query around a")
	}
}

func TestGrid_MoveLongJumpAndWorldBoundsOverflow(t *testing.T) {
	// 100x100x100 grid: union-box Move would do 1M iterations per jump
	g, err := grid.NewGrid[*entity.Entity](3, 0, 0, 0, 800, 800, 800, 64)
	if err != nil {
		t.Fatalf("NewGrid failed: %v", err)
	}
	e := entity.BuildTestEntity(entity.TestEntity{
		ID:     1,
		Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
		W:      4, H: 4, D: 4,
	})
	if !g.Insert(e) {
		t.Fatal("Insert failed")
	}

	oldMin, oldMax := e.WorldBounds()
	e.State.Anchor = geometry.Point64{X: 792, Y: 792, Z: 792}
	newMin, newMax := e.WorldBounds()
	if !g.Move(e, oldMin, oldMax, newMin, newMax) {
		t.Fatal("Move far corner returned false")
	}

	qc := grid.NewQueryContext[*entity.Entity](8)
	if got := g.QueryBuf(geometry.Point64{X: 0, Y: 0, Z: 0}, geometry.Point64{X: 16, Y: 16, Z: 16}, qc); len(got) != 0 {
		t.Fatalf("expected old corner empty, got %d items", len(got))
	}
	if got := g.QueryBuf(geometry.Point64{X: 790, Y: 790, Z: 790}, geometry.Point64{X: 800, Y: 800, Z: 800}, qc); len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("expected entity 1 at far corner, got %v", got)
	}

	// outside-to-outside jump must remain fast and return false
	if g.Move(e, geometry.Point64{X: -100, Y: -100, Z: -100}, geometry.Point64{X: -90, Y: -90, Z: -90},
		geometry.Point64{X: 900, Y: 900, Z: 900}, geometry.Point64{X: 910, Y: 910, Z: 910}) {
		t.Fatal("outside-to-outside Move must return false")
	}

	// maxBoundsToCell with MinInt64 must not underflow/panic
	extreme := entity.BuildTestEntity(entity.TestEntity{
		ID:     2,
		Anchor: geometry.Point64{X: math.MinInt64, Y: math.MinInt64, Z: math.MinInt64},
		W:      1, H: 1, D: 1,
	})
	_ = g.Move(extreme, geometry.Point64{X: math.MinInt64, Y: math.MinInt64, Z: math.MinInt64},
		geometry.Point64{X: math.MinInt64, Y: math.MinInt64, Z: math.MinInt64},
		geometry.Point64{X: math.MinInt64, Y: math.MinInt64, Z: math.MinInt64},
		geometry.Point64{X: math.MinInt64, Y: math.MinInt64, Z: math.MinInt64})

	// WorldBounds saturation on large shiftBits
	big, err := grid.NewGrid[*entity.Entity](60, 0, 0, 0, math.MaxInt64, 1, 1, 0)
	if err != nil {
		t.Fatalf("NewGrid big failed: %v", err)
	}
	wMin, wMax := big.WorldBounds()
	if wMax.X < wMin.X || wMax.X != math.MaxInt64 {
		t.Fatalf("WorldBounds overflowed: min=%v max=%v", wMin, wMax)
	}
}
