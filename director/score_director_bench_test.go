package director_test

import (
	"testing"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/zones"
)

func BenchmarkApplyMove(b *testing.B) {
	const (
		gridSide = 8
		spacing  = 10
		boxSize  = 4
	)

	entities := make([]entity.TestEntity, 0, gridSide*gridSide)
	var nextID uint64 = 1
	for row := 0; row < gridSide; row++ {
		for col := 0; col < gridSide; col++ {
			entities = append(entities, entity.TestEntity{
				ID:     nextID,
				Anchor: geometry.Point64{X: int64(col * spacing), Y: int64(row * spacing), Z: 0},
				W:      boxSize, H: boxSize, D: boxSize,
			})
			nextID++
		}
	}

	rig := NewTestRig(b, DirectorTestCase{
		Entities: entities,
		Zones: []zones.TestZone{
			{ID: 1, Name: "no-go", Anchor: geometry.Point64{X: -10, Y: -10, Z: 0}, W: 8, H: 8, D: 8},
		},
		Rules: []rules.Rule{
			&rules.ContainmentRule{Target: rules.Selector{MatchAny: true}, Min: geometry.Point64{X: -50, Y: -50, Z: -50}, Max: geometry.Point64{X: 200, Y: 200, Z: 200}},
			&rules.ZoneExclusionRule{Target: rules.Selector{MatchAny: true}, Zone: rules.Selector{MatchAny: true}},
			&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}},
			&rules.SeparationRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}, MinDistance: 5},
		},
	})

	shift := director.ShiftOp(0, rig.State.Entities[0], 1, 1, 0)
	swap := director.SwapOp(0, rig.State.Entities[0], 1, rig.State.Entities[1])

	rig.Director.ApplyMove(shift)
	rig.Director.RevertMove(shift)

	b.Run("SingleShift", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = rig.Director.ApplyMove(shift)
			rig.Director.RevertMove(shift)
		}
	})

	b.Run("SwapOp", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = rig.Director.ApplyMove(swap)
			rig.Director.RevertMove(swap)
		}
	})
}
