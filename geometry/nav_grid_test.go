package geometry

import (
	"math"
	"testing"
)

func refGridBFS(nx, ny int, blocked [][]bool, sx, sy, tx, ty int) (int, bool) {
	if blocked[sy][sx] || blocked[ty][tx] {
		return 0, false
	}
	if sx == tx && sy == ty {
		return 0, true
	}
	dist := make([][]int, ny)
	for y := range dist {
		dist[y] = make([]int, nx)
		for x := range dist[y] {
			dist[y][x] = -1
		}
	}
	type cell struct{ x, y int }
	q := []cell{{sx, sy}}
	dist[sy][sx] = 0
	dirs := [4]cell{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for head := 0; head < len(q); head++ {
		cur := q[head]
		for _, d := range dirs {
			nxp, nyp := cur.x+d.x, cur.y+d.y
			if nxp < 0 || nxp >= nx || nyp < 0 || nyp >= ny {
				continue
			}
			if blocked[nyp][nxp] || dist[nyp][nxp] != -1 {
				continue
			}
			dist[nyp][nxp] = dist[cur.y][cur.x] + 1
			if nxp == tx && nyp == ty {
				return dist[nyp][nxp], true
			}
			q = append(q, cell{nxp, nyp})
		}
	}
	return 0, false
}

func TestNavGridMetricEmptyWorldEqualsGridL1(t *testing.T) {
	// 2D empty world (`WorldMin.Z == WorldMax.Z`)
	nav2D, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: -20, Y: -20, Z: 0},
		WorldMax: Point64{X: 30, Y: 30, Z: 0},
		Step:     10,
	}, nil)
	if err != nil {
		t.Fatalf("NewNavGridMetric(2D) failed: %v", err)
	}

	p1 := Point64{X: -15, Y: -15, Z: 0} // cell (0, 0)
	p2 := Point64{X: 25, Y: 15, Z: 0}   // cell (4, 3) -> 7 steps * 10 = 70
	if got := nav2D.Distance(p1, p2); got != 70 {
		t.Errorf("2D empty Distance = %v, want 70", got)
	}
	if got := nav2D.Distance(p2, p1); got != 70 {
		t.Errorf("2D empty symmetry = %v, want 70", got)
	}
	if got := nav2D.Distance(p1, p1); got != 0 {
		t.Errorf("2D empty self Distance = %v, want 0", got)
	}

	// 3D empty world (`nz > 1`)
	nav3D, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: 30, Y: 30, Z: 30},
		Step:     10,
	}, nil)
	if err != nil {
		t.Fatalf("NewNavGridMetric(3D) failed: %v", err)
	}
	q1 := Point64{X: 5, Y: 5, Z: 5}   // cell (0, 0, 0)
	q2 := Point64{X: 25, Y: 15, Z: 25} // cell (2, 1, 2) -> 5 steps * 10 = 50
	if got := nav3D.Distance(q1, q2); got != 50 {
		t.Errorf("3D empty Distance = %v, want 50", got)
	}
	if got := nav3D.Distance(q2, q1); got != 50 {
		t.Errorf("3D empty symmetry = %v, want 50", got)
	}
	if got := nav3D.Distance(q2, q2); got != 0 {
		t.Errorf("3D empty self Distance = %v, want 0", got)
	}
}

func TestNavGridMetricWallWithDoorwayMatchesReferenceBFS(t *testing.T) {
	const step = int64(10)
	const nx, ny = 6, 5
	// wall at x = 3 (`[30, 40)`), doorway open at y = 4 (`[40, 50)`)
	obstacles := []Bounds64{
		{Min: Point64{X: 30, Y: 0, Z: 0}, Max: Point64{X: 40, Y: 40, Z: 10}},
	}
	nav, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: int64(nx) * step, Y: int64(ny) * step, Z: 10},
		Step:     step,
		Force2D:  true,
	}, obstacles)
	if err != nil {
		t.Fatalf("NewNavGridMetric failed: %v", err)
	}

	blocked := make([][]bool, ny)
	for y := 0; y < ny; y++ {
		blocked[y] = make([]bool, nx)
		if y < 4 {
			blocked[y][3] = true
		}
	}

	left := Point64{X: 25, Y: 5, Z: 0}  // cell (2, 0)
	right := Point64{X: 45, Y: 5, Z: 0} // cell (4, 0)
	wantSteps, ok := refGridBFS(nx, ny, blocked, 2, 0, 4, 0)
	if !ok {
		t.Fatalf("reference BFS did not find path")
	}
	wantDist := float64(wantSteps) * float64(step) // up 4, right 2, down 4 = 10 steps = 100
	gotDist := nav.Distance(left, right)
	if gotDist != wantDist {
		t.Errorf("detour Distance = %v, want %v", gotDist, wantDist)
	}
	if gotDist <= (L1Metric{}).Distance(left, right) {
		t.Errorf("detour Distance = %v should exceed straight L1 %v", gotDist, (L1Metric{}).Distance(left, right))
	}
	if sym := nav.Distance(right, left); sym != gotDist {
		t.Errorf("detour symmetry = %v, want %v", sym, gotDist)
	}

	// check every pair of walkable cells against independent reference BFS
	for sy := 0; sy < ny; sy++ {
		for sx := 0; sx < nx; sx++ {
			if blocked[sy][sx] {
				continue
			}
			a := Point64{X: int64(sx)*step + 5, Y: int64(sy)*step + 5, Z: 0}
			for ty := 0; ty < ny; ty++ {
				for tx := 0; tx < nx; tx++ {
					if blocked[ty][tx] {
						continue
					}
					b := Point64{X: int64(tx)*step + 5, Y: int64(ty)*step + 5, Z: 0}
					steps, reachable := refGridBFS(nx, ny, blocked, sx, sy, tx, ty)
					if !reachable {
						t.Fatalf("expected (%d,%d)->(%d,%d) to be reachable", sx, sy, tx, ty)
					}
					want := float64(steps) * float64(step)
					if got := nav.Distance(a, b); got != want {
						t.Fatalf("BFS mismatch (%d,%d)->(%d,%d): got %v, want %v", sx, sy, tx, ty, got, want)
					}
				}
			}
		}
	}
}

func TestNavGridMetricDisconnectedRooms(t *testing.T) {
	// sealed vertical wall at x = 2 (`[20, 30)`) across full height `[0, 30)`
	nav, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: 50, Y: 30, Z: 0},
		Step:     10,
	}, []Bounds64{
		{Min: Point64{X: 20, Y: 0, Z: 0}, Max: Point64{X: 30, Y: 30, Z: 0}},
	})
	if err != nil {
		t.Fatalf("NewNavGridMetric failed: %v", err)
	}

	left := Point64{X: 5, Y: 5, Z: 0}
	rightFar := Point64{X: 45, Y: 25, Z: 0}
	rightNear := Point64{X: 35, Y: 5, Z: 0}

	dFar := nav.Distance(left, rightFar)
	dNear := nav.Distance(left, rightNear)
	if math.IsNaN(dFar) || math.IsInf(dFar, 0) {
		t.Fatalf("disconnected Distance must be finite, got %v", dFar)
	}
	// max reachable path in each 2x3 room is 3 steps (`30`), so disconnected must exceed `40`
	if dFar <= 40 || dNear <= 40 {
		t.Errorf("disconnected distances (%v, %v) must exceed max reachable path", dNear, dFar)
	}
	if dNear >= dFar {
		t.Errorf("disconnected distance should decrease when moving closer in L1: near=%v, far=%v", dNear, dFar)
	}
}

func TestNavGridMetricBlockedAndOutOfBounds(t *testing.T) {
	// 5x3 grid, wall covers x = 2 (`[20, 30)`), y in `[0, 20)`
	nav, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: 50, Y: 30, Z: 0},
		Step:     10,
	}, []Bounds64{
		{Min: Point64{X: 20, Y: 0, Z: 0}, Max: Point64{X: 30, Y: 20, Z: 0}},
	})
	if err != nil {
		t.Fatalf("NewNavGridMetric failed: %v", err)
	}

	inWall := Point64{X: 25, Y: 15, Z: 0} // blocked cell (2, 1); nearest walkable is (1, 1) or (3, 1) or (2, 2) at 1 step
	if got := nav.Distance(inWall, inWall); got != 0 {
		t.Errorf("self distance inside obstacle = %v, want 0", got)
	}

	target := Point64{X: 45, Y: 15, Z: 0} // walkable cell (4, 1)
	deepInWall := Point64{X: 25, Y: 5, Z: 0}
	dWallToTarget := nav.Distance(inWall, target)
	dDeepToTarget := nav.Distance(deepInWall, target)
	if dWallToTarget <= 0 || math.IsNaN(dWallToTarget) || math.IsInf(dWallToTarget, 0) {
		t.Errorf("blocked->target distance invalid: %v", dWallToTarget)
	}
	// `deepInWall` is (2, 0) -> exits to (3, 0) (1 step) + 1 step to (4, 1) = 30
	// `inWall` is (2, 1) -> exits to (1, 1) / (3, 1) / (2, 2); exitSteps=1
	if dDeepToTarget <= 0 || math.IsNaN(dDeepToTarget) || math.IsInf(dDeepToTarget, 0) {
		t.Errorf("deep blocked->target distance invalid: %v", dDeepToTarget)
	}

	// moving out of obstacle toward open space reduces distance to target right outside
	nearOpenTarget := Point64{X: 15, Y: 15, Z: 0}
	dFromWall := nav.Distance(inWall, nearOpenTarget)
	dAtOpen := nav.Distance(Point64{X: 15, Y: 15, Z: 0}, nearOpenTarget)
	if dFromWall <= dAtOpen {
		t.Errorf("blocked point should have positive exit penalty: wall=%v, open=%v", dFromWall, dAtOpen)
	}

	// out-of-bounds clamping should be smooth and overflow-safe
	outLeft := Point64{X: -10, Y: 5, Z: 0} // clamps to (0, 0) + 10 outside L1
	inCell0 := Point64{X: 5, Y: 5, Z: 0}
	if got := nav.Distance(outLeft, inCell0); got != 10 {
		t.Errorf("outLeft->inCell0 Distance = %v, want 10", got)
	}

	// extreme out-of-bounds coordinate must not overflow
	extreme := Point64{X: math.MaxInt64, Y: math.MinInt64, Z: 0}
	dExt := nav.Distance(extreme, inCell0)
	if math.IsNaN(dExt) || math.IsInf(dExt, 0) || dExt <= 0 {
		t.Errorf("extreme out-of-bounds Distance invalid: %v", dExt)
	}
}

func TestNavGridMetricForce2DIgnoresZ(t *testing.T) {
	navForce2D, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: 40, Y: 40, Z: 100},
		Step:     10,
		Force2D:  true,
	}, []Bounds64{
		{Min: Point64{X: 10, Y: 0, Z: 0}, Max: Point64{X: 20, Y: 20, Z: 100}},
	})
	if err != nil {
		t.Fatalf("NewNavGridMetric(Force2D) failed: %v", err)
	}

	navZeroZ, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: 40, Y: 40, Z: 0},
		Step:     10,
	}, []Bounds64{
		{Min: Point64{X: 10, Y: 0, Z: 0}, Max: Point64{X: 20, Y: 20, Z: 0}},
	})
	if err != nil {
		t.Fatalf("NewNavGridMetric(ZeroZ) failed: %v", err)
	}

	aLow := Point64{X: 5, Y: 5, Z: 1}
	bHigh := Point64{X: 25, Y: 5, Z: 999}
	aZero := Point64{X: 5, Y: 5, Z: 0}
	bZero := Point64{X: 25, Y: 5, Z: 0}

	d1 := navForce2D.Distance(aLow, bHigh)
	d2 := navForce2D.Distance(aZero, bZero)
	d3 := navZeroZ.Distance(aLow, bHigh)
	if d1 != d2 || d2 != d3 {
		t.Errorf("2D modes should ignore Z: force2D(diffZ)=%v, force2D(zeroZ)=%v, zeroZ=%v", d1, d2, d3)
	}
}

func TestNavGridMetricHalfOpenObstacleBounds(t *testing.T) {
	// obstacle `[0, 10)` with `Step: 10` must block cell 0 only, leaving cell 1 `[10, 20)` walkable
	nav, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: 30, Y: 10, Z: 0},
		Step:     10,
	}, []Bounds64{
		{Min: Point64{X: 0, Y: 0, Z: 0}, Max: Point64{X: 10, Y: 10, Z: 0}},
	})
	if err != nil {
		t.Fatalf("NewNavGridMetric failed: %v", err)
	}

	// cell 1 (`x=15`) to cell 2 (`x=25`) are both walkable -> exact 1 step = 10 (`exitSteps == 0` for both)
	c1 := Point64{X: 15, Y: 5, Z: 0}
	c2 := Point64{X: 25, Y: 5, Z: 0}
	if got := nav.Distance(c1, c2); got != 10 {
		t.Errorf("adjacent cell after half-open obstacle should be walkable: got %v, want 10", got)
	}
}

func TestNavGridMetricValidationErrors(t *testing.T) {
	validMin := Point64{X: 0, Y: 0, Z: 0}
	validMax := Point64{X: 20, Y: 20, Z: 0}

	cases := []struct {
		name      string
		cfg       NavGridConfig
		obstacles []Bounds64
	}{
		{
			name: "zero_step",
			cfg:  NavGridConfig{WorldMin: validMin, WorldMax: validMax, Step: 0},
		},
		{
			name: "negative_step",
			cfg:  NavGridConfig{WorldMin: validMin, WorldMax: validMax, Step: -5},
		},
		{
			name: "empty_x",
			cfg:  NavGridConfig{WorldMin: Point64{X: 10, Y: 0, Z: 0}, WorldMax: Point64{X: 10, Y: 20, Z: 0}, Step: 5},
		},
		{
			name: "inverted_y",
			cfg:  NavGridConfig{WorldMin: Point64{X: 0, Y: 20, Z: 0}, WorldMax: Point64{X: 20, Y: 10, Z: 0}, Step: 5},
		},
		{
			name: "inverted_z",
			cfg:  NavGridConfig{WorldMin: Point64{X: 0, Y: 0, Z: 10}, WorldMax: Point64{X: 20, Y: 20, Z: 5}, Step: 5},
		},
		{
			name: "max_pair_cells_too_large",
			cfg:  NavGridConfig{WorldMin: validMin, WorldMax: validMax, Step: 10, MaxPairCells: 65535},
		},
		{
			name: "walkable_exceeds_max_pair_cells",
			cfg:  NavGridConfig{WorldMin: validMin, WorldMax: validMax, Step: 5, MaxPairCells: 10}, // 4x4 = 16 > 10
		},
		{
			name: "all_cells_blocked",
			cfg:  NavGridConfig{WorldMin: validMin, WorldMax: validMax, Step: 10},
			obstacles: []Bounds64{
				{Min: validMin, Max: validMax},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewNavGridMetric(tc.cfg, tc.obstacles); err == nil {
				t.Errorf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestNavGridMetricDistanceZeroAllocs(t *testing.T) {
	nav, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: 60, Y: 50, Z: 0},
		Step:     10,
	}, []Bounds64{
		{Min: Point64{X: 30, Y: 0, Z: 0}, Max: Point64{X: 40, Y: 40, Z: 0}},
	})
	if err != nil {
		t.Fatalf("NewNavGridMetric failed: %v", err)
	}

	pairs := [][2]Point64{
		{{X: 15, Y: 5, Z: 0}, {X: 45, Y: 5, Z: 0}},   // reachable detour
		{{X: 35, Y: 15, Z: 0}, {X: 45, Y: 5, Z: 0}},  // inside obstacle
		{{X: -15, Y: 5, Z: 0}, {X: 75, Y: 55, Z: 0}}, // out of bounds
	}
	for i, pair := range pairs {
		allocs := testing.AllocsPerRun(1000, func() {
			_ = nav.Distance(pair[0], pair[1])
		})
		if allocs != 0 {
			t.Errorf("case %d: Distance allocated %.2f times/op, want 0", i, allocs)
		}
	}

	// also verify disconnected lookup allocates 0
	disc, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: 50, Y: 30, Z: 0},
		Step:     10,
	}, []Bounds64{
		{Min: Point64{X: 20, Y: 0, Z: 0}, Max: Point64{X: 30, Y: 30, Z: 0}},
	})
	if err != nil {
		t.Fatalf("NewNavGridMetric(disconnected) failed: %v", err)
	}
	if allocs := testing.AllocsPerRun(1000, func() {
		_ = disc.Distance(Point64{X: 5, Y: 5, Z: 0}, Point64{X: 45, Y: 25, Z: 0})
	}); allocs != 0 {
		t.Errorf("disconnected Distance allocated %.2f times/op, want 0", allocs)
	}
}

func TestNavGridMetricMaxTotalCellsPreventsOOM(t *testing.T) {
	_, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: 100_000, Y: 100_000, Z: 0},
		Step:     1,
	}, nil)
	if err == nil {
		t.Fatal("expected MaxTotalCells error for 100k x 100k grid with Step=1")
	}
}

func TestNavGridMetricForce2DZFilteringAndSameXY(t *testing.T) {
	// ground floor Z in [0, 10); obstacle at Z in [20, 30) must be ignored
	nav, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: 30, Y: 10, Z: 10},
		Step:     10,
		Force2D:  true,
	}, []Bounds64{
		{Min: Point64{X: 10, Y: 0, Z: 20}, Max: Point64{X: 20, Y: 10, Z: 30}},
	})
	if err != nil {
		t.Fatalf("NewNavGridMetric failed: %v", err)
	}
	if got := nav.Distance(Point64{X: 5, Y: 5, Z: 0}, Point64{X: 25, Y: 5, Z: 0}); got != 20 {
		t.Fatalf("2D Distance with overhead obstacle = %v, want 20", got)
	}
	if got := nav.Distance(Point64{X: 5, Y: 5, Z: 0}, Point64{X: 5, Y: 5, Z: 99}); got != 0 {
		t.Fatalf("2D Distance with same XY and different Z = %v, want 0", got)
	}
	// same-XY with a ground-floor blocked cell
	navBlocked, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: 30, Y: 10, Z: 10},
		Step:     10,
		Force2D:  true,
	}, []Bounds64{
		{Min: Point64{X: 10, Y: 0, Z: 0}, Max: Point64{X: 20, Y: 10, Z: 10}},
	})
	if err != nil {
		t.Fatalf("NewNavGridMetric blocked failed: %v", err)
	}
	if got := navBlocked.Distance(Point64{X: 15, Y: 5, Z: 0}, Point64{X: 15, Y: 5, Z: 5}); got != 0 {
		t.Fatalf("2D blocked same XY Distance = %v, want 0", got)
	}

	nx, ny, nz := navBlocked.Dims()
	if nx != 3 || ny != 1 || nz != 1 || navBlocked.WalkableCount() != 2 || navBlocked.Step() != 10 || !navBlocked.Is2D() {
		t.Fatalf("unexpected diagnostics: dims=(%d,%d,%d) walkable=%d step=%d is2D=%v",
			nx, ny, nz, navBlocked.WalkableCount(), navBlocked.Step(), navBlocked.Is2D())
	}

	var nilNav *NavGridMetric
	if nx, ny, nz = nilNav.Dims(); nx != 0 || ny != 0 || nz != 0 || nilNav.WalkableCount() != 0 || nilNav.Step() != 0 || nilNav.Is2D() {
		t.Fatal("nil NavGridMetric diagnostics must return zero values")
	}
}

func TestNavGridMetric3DAndObstacleClipping(t *testing.T) {
	// disconnected 3D rooms separated by a full slab at Z in [10, 20)
	nav3D, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 0},
		WorldMax: Point64{X: 20, Y: 20, Z: 30},
		Step:     10,
	}, []Bounds64{
		{Min: Point64{X: 0, Y: 0, Z: 10}, Max: Point64{X: 20, Y: 20, Z: 20}},
	})
	if err != nil {
		t.Fatalf("NewNavGridMetric 3D failed: %v", err)
	}
	dLow := nav3D.Distance(Point64{X: 5, Y: 5, Z: 5}, Point64{X: 5, Y: 5, Z: 25})
	dDiag := nav3D.Distance(Point64{X: 5, Y: 5, Z: 5}, Point64{X: 15, Y: 15, Z: 25})
	if dDiag-dLow != 20 {
		t.Fatalf("3D disconnected L1 diff = %v, want 20 (low=%v diag=%v)", dDiag-dLow, dLow, dDiag)
	}

	// Force2D flat obstacles (obs.Min.Z == obs.Max.Z) and clipping edge cases
	nav2D, err := NewNavGridMetric(NavGridConfig{
		WorldMin: Point64{X: 0, Y: 0, Z: 10},
		WorldMax: Point64{X: 40, Y: 10, Z: 20},
		Step:     10,
		Force2D:  true,
	}, []Bounds64{
		// flat obstacle inside Z=[10, 20) blocks cell 1
		{Min: Point64{X: 10, Y: 0, Z: 15}, Max: Point64{X: 20, Y: 10, Z: 15}},
		// flat obstacle below WorldMin.Z (ignored)
		{Min: Point64{X: 20, Y: 0, Z: 9}, Max: Point64{X: 30, Y: 10, Z: 9}},
		// flat obstacle at WorldMax.Z (exclusive, ignored)
		{Min: Point64{X: 20, Y: 0, Z: 20}, Max: Point64{X: 30, Y: 10, Z: 20}},
		// inverted Z obstacle (ignored)
		{Min: Point64{X: 20, Y: 0, Z: 18}, Max: Point64{X: 30, Y: 10, Z: 12}},
		// empty X / Y / completely out-of-world obstacles (ignored)
		{Min: Point64{X: 20, Y: 0, Z: 12}, Max: Point64{X: 20, Y: 10, Z: 18}},
		{Min: Point64{X: 20, Y: 5, Z: 12}, Max: Point64{X: 30, Y: 5, Z: 18}},
		{Min: Point64{X: -30, Y: 0, Z: 12}, Max: Point64{X: -10, Y: 10, Z: 18}},
		{Min: Point64{X: 50, Y: 0, Z: 12}, Max: Point64{X: 70, Y: 10, Z: 18}},
		// partially outside WorldMax blocks cell 3 only
		{Min: Point64{X: 30, Y: 0, Z: 10}, Max: Point64{X: 60, Y: 10, Z: 20}},
	})
	if err != nil {
		t.Fatalf("NewNavGridMetric flat 2D failed: %v", err)
	}
	// cells 0 and 2 are walkable; cells 1 and 3 are blocked
	if nav2D.WalkableCount() != 2 {
		t.Fatalf("WalkableCount() = %d, want 2", nav2D.WalkableCount())
	}

	// explicit MaxTotalCells boundary
	if _, err := NewNavGridMetric(NavGridConfig{
		WorldMin:      Point64{X: 0, Y: 0, Z: 0},
		WorldMax:      Point64{X: 40, Y: 10, Z: 0},
		Step:          10,
		MaxTotalCells: 4,
	}, nil); err != nil {
		t.Fatalf("expected MaxTotalCells == totalCells to succeed, got %v", err)
	}
	if _, err := NewNavGridMetric(NavGridConfig{
		WorldMin:      Point64{X: 0, Y: 0, Z: 0},
		WorldMax:      Point64{X: 40, Y: 10, Z: 0},
		Step:          10,
		MaxTotalCells: 3,
	}, nil); err == nil {
		t.Fatal("expected MaxTotalCells < totalCells to fail")
	}
}
