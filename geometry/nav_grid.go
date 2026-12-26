package geometry

import (
	"fmt"
	"math"
)

const (
	// `DefaultMaxNavPairCells` caps walkable cells when `NavGridConfig.MaxPairCells` is unset
	DefaultMaxNavPairCells = 4096
	// `DefaultMaxNavTotalCells` caps total grid cells before allocating buffers when `NavGridConfig.MaxTotalCells` is unset
	DefaultMaxNavTotalCells  = 1_000_000
	navUnreachable           = uint16(0xFFFF)
	maxSupportedNavPairCells = int(navUnreachable) - 1
)

// `NavGridConfig` configures grid bounds and resolution for `NavGridMetric`
type NavGridConfig struct {
	WorldMin, WorldMax Point64
	Step               int64
	Force2D            bool
	MaxPairCells       int
	MaxTotalCells      int
}

// `NavGridMetric` measures shortest-path grid distance around static obstacles
type NavGridMetric struct {
	worldMin, worldMax Point64
	step               int64
	is2D               bool
	nx, ny, nz         int
	walkableCount      int
	pairDist           []uint16
	nearestWalkable    []int32
	exitSteps          []uint32
	unreachableBase    float64
}

var _ Metric = (*NavGridMetric)(nil)

// `NewNavGridMetric` builds a precomputed shortest-path metric around `obstacles`
func NewNavGridMetric(cfg NavGridConfig, obstacles []Bounds64) (*NavGridMetric, error) {
	if cfg.Step <= 0 {
		return nil, fmt.Errorf("nav grid step must be > 0, got %d", cfg.Step)
	}
	if cfg.WorldMax.X <= cfg.WorldMin.X || cfg.WorldMax.Y <= cfg.WorldMin.Y || cfg.WorldMax.Z < cfg.WorldMin.Z {
		return nil, fmt.Errorf("invalid nav grid world bounds [%v, %v)", cfg.WorldMin, cfg.WorldMax)
	}

	maxPairCells := cfg.MaxPairCells
	if maxPairCells <= 0 {
		maxPairCells = DefaultMaxNavPairCells
	}
	if maxPairCells > maxSupportedNavPairCells {
		return nil, fmt.Errorf("nav grid MaxPairCells %d exceeds limit %d", maxPairCells, maxSupportedNavPairCells)
	}

	is2D := cfg.Force2D || cfg.WorldMin.Z == cfg.WorldMax.Z
	nx, err := ceilDivAxis(cfg.WorldMin.X, cfg.WorldMax.X, cfg.Step)
	if err != nil {
		return nil, err
	}
	ny, err := ceilDivAxis(cfg.WorldMin.Y, cfg.WorldMax.Y, cfg.Step)
	if err != nil {
		return nil, err
	}
	nz := 1
	if !is2D {
		nz, err = ceilDivAxis(cfg.WorldMin.Z, cfg.WorldMax.Z, cfg.Step)
		if err != nil {
			return nil, err
		}
	}

	maxTotalCells := cfg.MaxTotalCells
	if maxTotalCells <= 0 {
		maxTotalCells = DefaultMaxNavTotalCells
	}
	if nx > math.MaxInt/ny {
		return nil, fmt.Errorf("nav grid dimensions %dx%dx%d overflow int", nx, ny, nz)
	}
	nxy := nx * ny
	if nxy > math.MaxInt/nz {
		return nil, fmt.Errorf("nav grid dimensions %dx%dx%d overflow int", nx, ny, nz)
	}
	totalCells := nxy * nz
	if totalCells > maxTotalCells {
		return nil, fmt.Errorf("nav grid total cells %d exceed MaxTotalCells (%d); increase Step or MaxTotalCells", totalCells, maxTotalCells)
	}

	blocked := rasterizeObstacles(cfg, obstacles, nx, ny, nz, totalCells, is2D)

	walkableID := make([]int32, totalCells)
	capHint := totalCells
	if maxPairCells < capHint {
		capHint = maxPairCells
	}
	walkableCell := make([]int, 0, capHint)
	for c := 0; c < totalCells; c++ {
		if blocked[c] {
			walkableID[c] = -1
			continue
		}
		if len(walkableCell) >= maxPairCells {
			return nil, fmt.Errorf("walkable cell count exceeds MaxPairCells (%d); increase Step or MaxPairCells", maxPairCells)
		}
		walkableID[c] = int32(len(walkableCell)) // #nosec G115 -- bounded by maxPairCells <= 65534
		walkableCell = append(walkableCell, c)
	}

	w := len(walkableCell)
	if w == 0 {
		return nil, fmt.Errorf("nav grid has no walkable cells")
	}

	nearestWalkable, exitSteps, queue := computeExitField(walkableCell, walkableID, nx, ny, nz, totalCells, is2D)
	pairDist, maxWalkableSteps, err := computeAllPairsDist(walkableCell, walkableID, queue, nx, ny, nz, totalCells, is2D)
	if err != nil {
		return nil, err
	}

	unreachableBase := float64(uint64(maxWalkableSteps)+1) * float64(cfg.Step)
	return &NavGridMetric{
		worldMin:        cfg.WorldMin,
		worldMax:        cfg.WorldMax,
		step:            cfg.Step,
		is2D:            is2D,
		nx:              nx,
		ny:              ny,
		nz:              nz,
		walkableCount:   w,
		pairDist:        pairDist,
		nearestWalkable: nearestWalkable,
		exitSteps:       exitSteps,
		unreachableBase: unreachableBase,
	}, nil
}

// `Dims` returns the grid resolution `(nx, ny, nz)`
func (m *NavGridMetric) Dims() (nx, ny, nz int) {
	if m == nil {
		return 0, 0, 0
	}
	return m.nx, m.ny, m.nz
}

// `WalkableCount` returns the number of walkable cells in the grid
func (m *NavGridMetric) WalkableCount() int {
	if m == nil {
		return 0
	}
	return m.walkableCount
}

// `Step` returns the grid cell size
func (m *NavGridMetric) Step() int64 {
	if m == nil {
		return 0
	}
	return m.step
}

// `Is2D` reports whether the grid ignores the Z axis for pathing
func (m *NavGridMetric) Is2D() bool {
	if m == nil {
		return false
	}
	return m.is2D
}

// `Distance` returns shortest walkable grid distance between `a` and `b`
func (m *NavGridMetric) Distance(a, b Point64) float64 {
	if m == nil {
		return 0
	}
	if m.is2D {
		if a.X == b.X && a.Y == b.Y {
			return 0
		}
	} else if a == b {
		return 0
	}

	cellA, outA := m.pointToCell(a)
	cellB, outB := m.pointToCell(b)
	outsideL1 := outA + outB

	u := int(m.nearestWalkable[cellA])
	v := int(m.nearestWalkable[cellB])
	if u > v {
		u, v = v, u
	}

	steps := m.pairDist[triIdx(m.walkableCount, u, v)]
	exitPenalty := float64(uint64(m.exitSteps[cellA])+uint64(m.exitSteps[cellB])) * float64(m.step) // #nosec G115 -- step > 0 validated in NewNavGridMetric
	if steps == navUnreachable {
		l1 := float64(AbsDiff(a.X, b.X)) + float64(AbsDiff(a.Y, b.Y))
		if !m.is2D {
			l1 += float64(AbsDiff(a.Z, b.Z))
		}
		return m.unreachableBase + exitPenalty + outsideL1 + l1
	}
	return exitPenalty + float64(steps)*float64(m.step) + outsideL1 // #nosec G115 -- step > 0 validated in NewNavGridMetric
}

// `pointToCell` converts world point `p` into a flat grid cell index and its out-of-bounds L1 penalty
func (m *NavGridMetric) pointToCell(p Point64) (int, float64) {
	ix, outX := axisCell(p.X, m.worldMin.X, m.worldMax.X, m.step, m.nx)
	iy, outY := axisCell(p.Y, m.worldMin.Y, m.worldMax.Y, m.step, m.ny)
	iz := 0
	outZ := 0.0
	if !m.is2D {
		iz, outZ = axisCell(p.Z, m.worldMin.Z, m.worldMax.Z, m.step, m.nz)
	}
	return (iz*m.ny+iy)*m.nx + ix, outX + outY + outZ
}

// `axisCell` maps one coordinate `v` to a cell index in `[0, n-1]` and returns how far `v` lies outside `[minV, maxV)`
func axisCell(v, minV, maxV, step int64, n int) (int, float64) {
	if v < minV {
		return 0, float64(AbsDiff(v, minV))
	}
	if v >= maxV {
		return n - 1, float64(AbsDiff(v, maxV-1))
	}
	uStep := uint64(step) // #nosec G115 -- step > 0 validated in NewNavGridMetric
	uIdx := AbsDiff(v, minV) / uStep
	if uIdx >= uint64(n) { // #nosec G115 -- n >= 1
		return n - 1, 0
	}
	return int(uIdx), 0 // #nosec G115 -- bounded by n
}

// `ceilDivAxis` computes how many cells of size `step` are needed to cover `[minV, maxV)` rounding up
func ceilDivAxis(minV, maxV, step int64) (int, error) {
	span := AbsDiff(maxV, minV)
	uStep := uint64(step) // #nosec G115 -- step > 0 validated by caller
	cells := (span-1)/uStep + 1
	if cells > uint64(math.MaxInt) {
		return 0, fmt.Errorf("nav grid axis cell count %d overflows int", cells)
	}
	return int(cells), nil // #nosec G115 -- checked <= math.MaxInt above
}

// `rasterizeObstacles` marks every grid cell overlapped by any obstacle in `obstacles` as blocked
func rasterizeObstacles(cfg NavGridConfig, obstacles []Bounds64, nx, ny, nz, totalCells int, is2D bool) []bool {
	blocked := make([]bool, totalCells)
	for _, obs := range obstacles {
		if obs.Max.X <= obs.Min.X || obs.Max.Y <= obs.Min.Y {
			continue
		}
		if !is2D && obs.Max.Z <= obs.Min.Z {
			continue
		}
		if is2D && obs.Max.Z < obs.Min.Z {
			continue
		}
		if is2D && cfg.WorldMax.Z > cfg.WorldMin.Z {
			if obs.Max.Z == obs.Min.Z {
				if obs.Min.Z < cfg.WorldMin.Z || obs.Min.Z >= cfg.WorldMax.Z {
					continue
				}
			} else if obs.Max.Z <= cfg.WorldMin.Z || obs.Min.Z >= cfg.WorldMax.Z {
				continue
			}
		}

		x0, x1, ok := clampCellRange(obs.Min.X, obs.Max.X, cfg.WorldMin.X, cfg.WorldMax.X, cfg.Step, nx)
		if !ok {
			continue
		}
		y0, y1, ok := clampCellRange(obs.Min.Y, obs.Max.Y, cfg.WorldMin.Y, cfg.WorldMax.Y, cfg.Step, ny)
		if !ok {
			continue
		}
		z0, z1 := 0, 0
		if !is2D {
			z0, z1, ok = clampCellRange(obs.Min.Z, obs.Max.Z, cfg.WorldMin.Z, cfg.WorldMax.Z, cfg.Step, nz)
			if !ok {
				continue
			}
		}

		for iz := z0; iz <= z1; iz++ {
			zOff := iz * ny
			for iy := y0; iy <= y1; iy++ {
				rowOff := (zOff + iy) * nx
				for ix := x0; ix <= x1; ix++ {
					blocked[rowOff+ix] = true
				}
			}
		}
	}
	return blocked
}

// `clampCellRange` clips an obstacle span `[obsMin, obsMax)` to world bounds and returns the touched cell range `[i0, i1]`
func clampCellRange(obsMin, obsMax, worldMin, worldMax, step int64, limit int) (int, int, bool) {
	lo := obsMin
	if worldMin > lo {
		lo = worldMin
	}
	hi := obsMax
	if worldMax < hi {
		hi = worldMax
	}
	if lo >= hi {
		return 0, 0, false
	}

	uStep := uint64(step) // #nosec G115 -- step > 0 validated in NewNavGridMetric
	u0 := AbsDiff(lo, worldMin) / uStep
	// subtract 1 from half-open `hi` so `[0, step)` blocks cell 0 only
	u1 := AbsDiff(hi-1, worldMin) / uStep
	uLimit := uint64(limit) // #nosec G115 -- limit >= 1
	if u0 >= uLimit {
		return 0, 0, false
	}
	if u1 >= uLimit {
		u1 = uLimit - 1
	}
	return int(u0), int(u1), true // #nosec G115 -- bounded by limit <= math.MaxInt
}

// `computeExitField` runs one multi-source BFS from all walkable cells to find the nearest exit and step count for every blocked cell
func computeExitField(walkableCell []int, walkableID []int32, nx, ny, nz, totalCells int, is2D bool) ([]int32, []uint32, []int) {
	nearestWalkable := make([]int32, totalCells)
	for i := range nearestWalkable {
		nearestWalkable[i] = -1
	}
	exitSteps := make([]uint32, totalCells)
	queue := make([]int, 0, totalCells)

	for _, c := range walkableCell {
		nearestWalkable[c] = walkableID[c]
		queue = append(queue, c)
	}

	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		nbs, n := cellNeighbors(cur, nx, ny, nz, is2D)
		for i := 0; i < n; i++ {
			nb := nbs[i]
			if nearestWalkable[nb] != -1 {
				continue
			}
			nearestWalkable[nb] = nearestWalkable[cur]
			exitSteps[nb] = exitSteps[cur] + 1
			queue = append(queue, nb)
		}
	}
	return nearestWalkable, exitSteps, queue
}

// `computeAllPairsDist` runs BFS from each walkable cell to fill the upper-triangle shortest-path table `pairDist`
func computeAllPairsDist(walkableCell []int, walkableID []int32, queue []int, nx, ny, nz, totalCells int, is2D bool) ([]uint16, uint16, error) {
	w := len(walkableCell)
	triSize64 := int64(w) * int64(w+1) / 2
	if triSize64 > int64(math.MaxInt) {
		return nil, 0, fmt.Errorf("nav grid pair distance table size %d overflows int", triSize64)
	}
	triSize := int(triSize64)
	pairDist := make([]uint16, triSize)
	for i := range pairDist {
		pairDist[i] = navUnreachable
	}

	visitStamp := make([]uint32, totalCells)
	dist := make([]uint16, totalCells)
	var epoch uint32
	var maxWalkableSteps uint16

	for u := 0; u < w; u++ {
		epoch++
		start := walkableCell[u]
		visitStamp[start] = epoch
		dist[start] = 0
		pairDist[triIdx(w, u, u)] = 0

		queue = queue[:0]
		queue = append(queue, start)
		for head := 0; head < len(queue); head++ {
			cur := queue[head]
			nextDist := dist[cur] + 1
			nbs, n := cellNeighbors(cur, nx, ny, nz, is2D)
			for i := 0; i < n; i++ {
				nb := nbs[i]
				if walkableID[nb] < 0 || visitStamp[nb] == epoch {
					continue
				}
				visitStamp[nb] = epoch
				dist[nb] = nextDist
				v := int(walkableID[nb])
				if v >= u {
					pairDist[triIdx(w, u, v)] = nextDist
				}
				if nextDist > maxWalkableSteps {
					maxWalkableSteps = nextDist
				}
				queue = append(queue, nb)
			}
		}
	}
	return pairDist, maxWalkableSteps, nil
}

// `cellNeighbors` returns the 4 (2D) or 6 (3D) adjacent flat cell indices of `cur` inside grid bounds
func cellNeighbors(cur, nx, ny, nz int, is2D bool) ([6]int, int) {
	var out [6]int
	n := 0
	ix := cur % nx
	rem := cur / nx
	iy := rem % ny
	iz := rem / ny

	if ix > 0 {
		out[n] = cur - 1
		n++
	}
	if ix+1 < nx {
		out[n] = cur + 1
		n++
	}
	if iy > 0 {
		out[n] = cur - nx
		n++
	}
	if iy+1 < ny {
		out[n] = cur + nx
		n++
	}
	if !is2D {
		strideZ := nx * ny
		if iz > 0 {
			out[n] = cur - strideZ
			n++
		}
		if iz+1 < nz {
			out[n] = cur + strideZ
			n++
		}
	}
	return out, n
}

// `triIdx` maps an ordered walkable pair `(u, v)` with `u <= v` into a flat index in the upper-triangle `pairDist`
func triIdx(w, u, v int) int {
	return int(int64(u)*int64(w) - (int64(u)*int64(u-1))/2 + int64(v-u))
}
