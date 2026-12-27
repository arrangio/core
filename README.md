<div align="center">

<img src="assets/logo.svg" alt="arrangio" width="240">

<p><strong>Fast, dependency-free 2D/3D spatial layout and constraint optimization in pure Go</strong></p>
<p>Automatically arrange objects on a plane, in 3D or across predefined slots — with no overlaps, clear clearances, custom rules, and millisecond feedback</p>

<p>
  <strong>English</strong> · <a href="README.ru.md">Русский</a>
</p>

<p>
  <a href="https://pkg.go.dev/github.com/arrangio/core"><img src="https://pkg.go.dev/badge/github.com/arrangio/core.svg" alt="Go Reference"></a>
  <a href="https://github.com/arrangio/core/actions/workflows/ci.yml"><img src="https://github.com/arrangio/core/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white" alt="Go Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Apache_2.0-blue.svg" alt="License"></a>
</p>

<img src="assets/demo-3d.gif" alt="arrangio/core solving a 3D layout around a keepout zone" width="720">

<p><sub>Real <code>LocalSearchSolver</code> run: 10 3D blocks separate, route around a forbidden <code>keepout</code> zone, and pull 5 linked pairs within target distance — hitting <code>Hard: 0, Soft: 0</code> in 455 iterations.</sub></p>

</div>

---

> [!IMPORTANT]
> arrangio is not suitable for production environments yet - there's no stable version, even alpha for now, so except breaking changes!

## What you can build

- **Floor plans & interiors** — arrange furniture, booths, or workstations on a floor plan: nothing overlaps, walkways and doorways stay clear, items face the required direction, and related pieces are close together
- **Warehouses, datacenters & equipment rooms** — place server racks, shelves, or machines across a hall: maintain service clearances and aisles, stay within power or weight limits per zone, and group connected equipment
- **Seating & slot assignment** — assign people, goods, or modules to predefined spots: keep paired items close, separate conflicting ones, and split spots into separate slot groups or zones
- **Compact module & level layouts** — pack circuit components, canvas blocks, or game-level rooms tightly while minimizing overall footprint and link lengths
- **Interactive & browser-side editors** — recompute layouts in milliseconds on the server or directly in the browser

**How any problem is modeled:**

1. **Objects** — their box size or voxel shape, tags, and allowed rotations
2. **Space** — a free 2D/3D region, a list of predefined slots, or both in the same scene
3. **Rules** — hard constraints ("no overlaps", "stay out of walkways", "respect zone capacity") and weighted soft goals ("keep linked items close", "shrink total bounding box"), plus any custom rules in Go

## Quick Start

Install the module (requires Go `1.26.3+`):

```bash
go get github.com/arrangio/core
```

Let's place 4 rotatable boxes inside a `100 × 100 × 20` room with no overlaps while keeping boxes `#1` and `#2` close together:

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/solver"
	"github.com/arrangio/core/tags"
)

func main() {
	shape, err := geometry.NewBox(20, 20, 10)
	if err != nil {
		log.Fatal(err)
	}
	// Share one definition across all 4 boxes; allow Z-axis rotations
	def := entity.NewEntityDef(false, geometry.RotAxisZ, nil, shape, nil)

	worldMin := geometry.Point64{X: 0, Y: 0, Z: 0}
	worldMax := geometry.Point64{X: 100, Y: 100, Z: 20}
	domain := director.PlacementDomain{
		Kind: director.DomainBox,
		Min:  worldMin,
		Max:  geometry.Point64{X: 80, Y: 80, Z: 0},
		Step: geometry.Point64{X: 1, Y: 1, Z: 1},
	}

	// Start all boxes overlapping at (0, 0, 0) and let the solver separate them
	b := director.NewBuilder(worldMin, worldMax, 16)
	for i := uint64(1); i <= 4; i++ {
		e := entity.NewEntity(def, i, tags.NewMask(), geometry.Point64{X: 0, Y: 0, Z: 0})
		b.AddEntities(e).SetDomain(i, domain)
	}

	// add hard ContainmentRule (all entities must be in a box from worldMin to worldMax),
	// hard NoCollisionRule (no entities should overlap),
	// soft DistanceRule (distance from entity with ID 1 to ID 2 should be less than 30)
	anyEntity := rules.Selector{MatchAny: true}
	b.AddHardRule(&rules.ContainmentRule{Target: anyEntity, Min: worldMin, Max: worldMax}).
		AddHardRule(&rules.NoCollisionRule{Target: anyEntity, Obstacle: anyEntity}).
		AddSoftRule(rules.DistanceRule{
			From:   rules.ByID(1),
			To:     rules.ByID(2),
			Bounds: rules.MaxBounds(30),
		}, 1.0)

	state, err := b.Build()
	if err != nil {
		log.Fatal(err)
	}

	sd := director.NewScoreDirector(state)
	cfg := solver.DefaultLocalSearchConfig()
	cfg.Seed = 42
	cfg.MaxIterations = 10_000
	cfg.TimeBudget = 500 * time.Millisecond

	res := solver.NewLocalSearchSolver(sd, cfg).Solve()
	fmt.Printf("feasible=%v score=%+v iter=%d\n", res.HasFeasible, res.FinalScore, res.Iterations)
	for _, e := range state.Entities {
		fmt.Printf("entity %d -> anchor=%+v rot=%d\n", e.ID, e.State.Anchor, e.State.Rotation)
	}
}
```

<div align="center">
  <img src="assets/quickstart.gif" alt="Quick Start 4-box layout animation" width="640">
  <p><sub>What that snippet actually does: all 4 boxes start stacked at <code>(0, 0, 0)</code> and settle into a collision-free layout with <code>#1</code> and <code>#2</code> within distance <code>30</code> (<code>d = 28</code>) by iteration 80.</sub></p>
</div>

## Speed

`arrangio/core` is built for cases where you want a good, but not the best layout in milliseconds. Here is how a single thread of `arrangio/core` compares against Google **OR-Tools CP-SAT `9.15.6755`** running in its default 12-thread mode on the same 2D non-overlapping + pairwise L1 scenes (`N = 16, 32, 64, 128`, ~45% packing density, 15 s limit):

<div align="center">
  <img src="assets/benchmark-ortools.svg" alt="Benchmark: arrangio/core vs OR-Tools CP-SAT" width="760">
</div>

<details>
<summary>Exact numbers, why it's fast, and reproduction scripts</summary>

| Items (`N`) | `arrangio/core` (1 thread) | OR-Tools CP-SAT (default, 12 threads) to same L1 | Speedup | OR-Tools best L1 (15 s) |
| ----------: | -------------------------: | -----------------------------------------------: | ------: | ----------------------: |
|      **16** |     **16.0 ms** (L1 = 406) |                                           446 ms | **28×** |                     308 |
|      **32** |   **33.0 ms** (L1 = 1,064) |                                           2.33 s | **71×** |                     684 |
|      **64** |   **85.2 ms** (L1 = 2,656) |                                           5.31 s | **62×** |                   2,102 |
|     **128** |    **169 ms** (L1 = 7,240) |                                          14.77 s | **87×** |                   7,146 |

Reproducible benchmark, chart, and GIF scripts live in [`assets/scripts/`](assets/scripts/).

Why it stays fast:

- **Pure Go, zero external dependencies**
- **Zero-allocation incremental moves in hot path**
- **3D spatial grid (`Grid[T]`)** — neighbor checks only inspect cells affected by a move instead of scanning the whole scene
- **Integer arithmetic only, no floating-point drift**

</details>

## Brief description of built-in rules & solvers

There can be `Hard` rules - the ones that must be followed and the `Soft` ones - their penalties would be minimized as much as it's possible.

These types of rules exist by default:

| Category                        | Rules                                                                                        | What they handle                                                                    |
| ------------------------------- | -------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| **Space & collisions**          | `NoCollisionRule`, `ClearanceRule`, `SeparationRule`, `ContainmentRule`, `ZoneExclusionRule` | Prevent overlaps, enforce clearances, stay inside bounds, avoid keepout zones.      |
| **Orientation & alignment**     | `OrientationRule`, `AlignmentRule`, `AxisRestrictionRule`                                    | Face a target direction, align neighbors along an axis, pin coordinates.            |
| **Links between objects**       | `DistanceRule`, `PairRule`                                                                   | Attract or separate pairs and tag groups under `L1`, `L2`, `L∞`, or custom metrics. |
| **Global limits & compactness** | `ZoneLoadRule`, `BoundingBoxRule`, `UnplacedPenaltyRule`                                     | Cap counts or weights per zone, shrink total footprint, penalize unplaced items.    |

Need a rule that isn't built in? Implement a single `Evaluate` method:

```go
// Softly pull objects closer to the Y = 0 wall
type NearWallRule struct{}

func (NearWallRule) Evaluate(e *entity.Entity, _ *rules.RuleContext) float64 {
	return max(0, float64(e.State.Anchor.Y))
}
func (NearWallRule) IsUnary() bool { return true }
```

Register it just like a built-in rule with `b.AddSoftRule(NearWallRule{}, 0.5)`.

Solvers you can combine freely:

- **`ExtremePointsPlacer`** — quickly places objects into free 2D/3D space from scratch
- **`SlotGreedyPlacer`** — quickly assigns objects across predefined slots
- **`LocalSearchSolver`** — refines a layout (simulated annealing with swaps and neighborhood search) to eliminate hard violations and improve soft goals

## Packages

Most applications only import five packages:

| Package                                                            | What it does                                                                             |
| ------------------------------------------------------------------ | ---------------------------------------------------------------------------------------- |
| [`geometry`](https://pkg.go.dev/github.com/arrangio/core/geometry) | Shapes (`Box`, `VoxelShape`), points, distance metrics, and 24 orthogonal rotations      |
| [`entity`](https://pkg.go.dev/github.com/arrangio/core/entity)     | Scene objects (`Entity`), shared definitions (`EntityDef`), and world bounds             |
| [`rules`](https://pkg.go.dev/github.com/arrangio/core/rules)       | Built-in constraints, selectors, and the `Rule` interface for custom rules               |
| [`director`](https://pkg.go.dev/github.com/arrangio/core/director) | Scene `Builder`, `ScoreDirector`, domains, slots, and fixed-point `Score`                |
| [`solver`](https://pkg.go.dev/github.com/arrangio/core/solver)     | Constructive placers (`ExtremePointsPlacer`, `SlotGreedyPlacer`) and `LocalSearchSolver` |

<details>
<summary>Lower-level packages & dependency graph</summary>

These packages are also usable standalone:

| Package                                                              | What it does                                                                           |
| -------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| [`tags`](https://pkg.go.dev/github.com/arrangio/core/tags)           | Bitmask tag sets (`Mask`) and string-to-ID `Registry`                                  |
| [`collision`](https://pkg.go.dev/github.com/arrangio/core/collision) | Narrow-phase overlap checks and `CalculateOverlapDepth`                                |
| [`zones`](https://pkg.go.dev/github.com/arrangio/core/zones)         | Static spatial regions (`Zone`) indexed separately from movable objects                |
| [`grid`](https://pkg.go.dev/github.com/arrangio/core/grid)           | Generic 3D spatial hash `Grid[T Spatial]` with Morton keys and reusable `QueryContext` |

```text
tags, geometry
  -> collision, entity, zones
    -> grid
      -> rules
        -> director
          -> solver
```

</details>

Everything related to arrangio lives in [this GitHub organization](https://github.com/arrangio)

Licensed under the [Apache License 2.0](LICENSE)
