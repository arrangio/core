package director_test

import (
	"testing"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/zones"
)

type TestRig struct {
	State    *director.State
	Director *director.ScoreDirector
	Entities []*entity.Entity
	Zones    []*zones.Zone
}

func (r *TestRig) GetEntity(id uint64) *entity.Entity {
	for _, e := range r.Entities {
		if e.ID == id {
			return e
		}
	}
	return nil
}

type DirectorTestCase struct {
	Name     string
	Entities []entity.TestEntity
	Zones    []zones.TestZone
	Rules    []rules.Rule
	Run      func(t *testing.T, rig *TestRig)
}

func newTestDirector(
	tb testing.TB,
	entities []entity.TestEntity,
	zoneCfgs []zones.TestZone,
	rawRules []rules.Rule,
) (*director.State, *director.ScoreDirector) {
	tb.Helper()
	rig := NewTestRig(tb, DirectorTestCase{
		Entities: entities,
		Zones:    zoneCfgs,
		Rules:    rawRules,
	})
	return rig.State, rig.Director
}

func NewTestRig(tb testing.TB, tc DirectorTestCase) *TestRig {
	tb.Helper()

	eg, err := grid.NewGrid[*entity.Entity](3, -1000, -1000, -1000, 1000, 1000, 1000, 100)
	if err != nil {
		tb.Fatal(err)
	}
	zg, err := grid.NewGrid[*zones.Zone](3, -1000, -1000, -1000, 1000, 1000, 1000, 100)
	if err != nil {
		tb.Fatal(err)
	}

	entities := make([]*entity.Entity, 0, len(tc.Entities))
	for _, cfg := range tc.Entities {
		e := entity.BuildTestEntity(cfg)
		eg.Insert(e)
		entities = append(entities, e)
	}

	zList := make([]*zones.Zone, 0, len(tc.Zones))
	for _, zCfg := range tc.Zones {
		z := zones.BuildTestZone(zCfg)
		zg.Insert(z)
		zList = append(zList, z)
	}

	state := director.NewState(eg, zg, entities, director.BindHard(tc.Rules))
	return &TestRig{
		State:    state,
		Director: director.NewScoreDirector(state),
		Entities: entities,
		Zones:    zList,
	}
}

func RunDirectorTest(t *testing.T, tc DirectorTestCase) {
	t.Helper()
	t.Run(tc.Name, func(t *testing.T) {
		rig := NewTestRig(t, tc)
		if tc.Run != nil {
			tc.Run(t, rig)
		}
	})
}
