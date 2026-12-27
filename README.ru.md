<div align="center">

<img src="assets/logo.svg" alt="arrangio" width="240">

<p><strong>Библиотека для автоматической компоновки объектов в 2D и 3D на Go</strong></p>
<p>Автоматически расставляйте объекты на плоскости, в 3D или по готовым местам — без пересечений, с нужными отступами, своими правилами и откликом за миллисекунды</p>

<p>
  <a href="README.md">English</a> · <strong>Русский</strong>
</p>

<p>
  <a href="https://pkg.go.dev/github.com/arrangio/core"><img src="https://pkg.go.dev/badge/github.com/arrangio/core.svg" alt="Go Reference"></a>
  <a href="https://github.com/arrangio/core/actions/workflows/ci.yml"><img src="https://github.com/arrangio/core/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white" alt="Go Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Apache_2.0-blue.svg" alt="License"></a>
</p>

<img src="assets/demo-3d.gif" alt="arrangio/core решает 3D-раскладку вокруг запретной зоны" width="720">

<p><sub>Прогон <code>LocalSearchSolver</code>: 10 3D-блоков расходятся, огибают запретную зону <code>keepout</code> и стягивают 5 связанных пар — доходя до <code>Hard: 0, Soft: 0</code> за 455 итераций</sub></p>

</div>

---

> [!IMPORTANT]
> arrangio пока не подходит для продакшена - даже альфа-версии еще нету, так что ожидайте breaking changes!

## Что можно делать?

- **Планировка помещений и интерьеров** — расставить мебель, стенды или рабочие места на плане этажа: ничего не пересекается, проходы и двери свободны, объекты повёрнуты в нужном направлении, а связанные зоны находятся рядом
- **Склады, ЦОДы и оборудование** — разместить стойки, стеллажи или станки по залу: соблюсти технологические зазоры и проходы, не превысить лимит мощности или веса в каждой зоне и сгруппировать связанные узлы
- **Рассадка и распределение по готовым местам** — разложить людей, товары или модули по заранее заданным местам (парты в классе, ячейки на полках, многоярусные 3D-слоты): посадить связанные пары ближе, развести конфликтующие, разделить места на отдельные группы слотов или зоны
- **Компактная компоновка модулей и уровней** — плотно уложить компоненты схемы, блоки интерфейса или комнаты игрового уровня, минимизируя общий размер и длину связей
- **Интерактивные редакторы** — пересчитывать раскладку за миллисекунды на сервере или прямо в браузере

**Как описывается любая задача:**

1. **Объекты** — их размеры или воксельная форма, теги и допустимые повороты
2. **Пространство** — свободная 2D/3D область, список готовых слотов или и то и другое в одной сцене
3. **Правила** — жёсткие ограничения («не пересекаться», «не заходить в проход», «не перегружать зону») и мягкие пожелания («держать связанные блоки ближе», «сжать общий габарит»), плюс любые свои правила на Go

## Быстрый старт

Установите модуль (требуется Go 1.26.3+):

```bash
go get github.com/arrangio/core
```

Расставим 4 поворотных бокса в комнате 100 × 100 × 20 без пересечений, удерживая #1 и #2 рядом друг с другом:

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
	// Общее описание для всех 4 боксов; разрешаем повороты вокруг оси Z
	def := entity.NewEntityDef(false, geometry.RotAxisZ, nil, shape, nil)

	worldMin := geometry.Point64{X: 0, Y: 0, Z: 0}
	worldMax := geometry.Point64{X: 100, Y: 100, Z: 20}
	domain := director.PlacementDomain{
		Kind: director.DomainBox,
		Min:  worldMin,
		Max:  geometry.Point64{X: 80, Y: 80, Z: 0},
		Step: geometry.Point64{X: 1, Y: 1, Z: 1},
	}

	// Ставим все боксы в (0, 0, 0) - солвер сам их растолкает
	b := director.NewBuilder(worldMin, worldMax, 16)
	for i := uint64(1); i <= 4; i++ {
		e := entity.NewEntity(def, i, tags.NewMask(), geometry.Point64{X: 0, Y: 0, Z: 0})
		b.AddEntities(e).SetDomain(i, domain)
	}

	anyEntity := rules.Selector{MatchAny: true}
	// Добавляем ContainmentRule (любая сущность в боксе от worldMin до worldMax),
	// NoCollisionRule (ни одна сущность не пересекается с любой другой сущностью),
	// DistanceRule (расстояние от объекта с ID 1 до объекта с ID 2 не больше 30)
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
  <img src="assets/quickstart.gif" alt="Пример из быстрого старта" width="640">
  <p><sub>Что происходит на самом деле: все 4 бокса стартуют стопкой в (0, 0, 0) и уже к 80-й итерации находят раскладку без пересечений с дистанцией между #1 и #2 не больше 30 (d = 28)</sub></p>
</div>

## Скорость

`arrangio/core` рассчитан на задачи, где хорошая, но не лучшая раскладка нужна за миллисекунды, а не за десятки секунд. Результаты сравнения `arrangio/core` с Google **OR-Tools CP-SAT 9.15.6755** в его штатном 12-поточном режиме на одной и той же 2D-сцене без пересечений с попарными L1-связями (`N = 16, 32, 64, 128`, плотность ~45%, лимит 15 с):

<div align="center">
  <img src="assets/benchmark-ortools.ru.svg" alt="Бенчмарк: arrangio/core против OR-Tools CP-SAT" width="760">
</div>

<details>
<summary>Точные цифры, за счёт чего такая скорость, скрипты воспроизведения</summary>

| Объектов (`N`) | `arrangio/core` (1 поток) | OR-Tools CP-SAT (штатный, 12 потоков) до того же L1 | Ускорение | OR-Tools лучший L1 (15 с) |
| -------------: | ------------------------: | --------------------------------------------------: | --------: | ------------------------: |
|         **16** |    **16.0 мс** (L1 = 406) |                                              446 мс |   **28×** |                       308 |
|         **32** |  **33.0 мс** (L1 = 1 064) |                                              2.33 с |   **71×** |                       684 |
|         **64** |  **85.2 мс** (L1 = 2 656) |                                              5.31 с |   **62×** |                     2 102 |
|        **128** |   **169 мс** (L1 = 7 240) |                                             14.77 с |   **87×** |                     7 146 |

Скрипты для воспроизведения бенчмарка, графиков и GIF лежат в [`assets/scripts/`](assets/scripts/)

За счёт чего достигается скорость:

- **Чистый Go без внешних зависимостей** — собирается и в нативный бинарник, и в WebAssembly без C++-биндингов
- **Инкрементальные ходы без аллокаций в горячем цикле**
- **3D-сетка (`Grid[T]`)** — поиск соседей проверяет только затронутые ячейки, а не всю сцену целиком
- **Исключительно целочисленные координаты и Score**

</details>

## Встроенные правила и решатели

Каждое правило можно сделать как **Hard** - его нарушение недопустимо, так и **Soft** - штраф по нему солвер будет пытаться сделать минимальным.

Встроенные в arrangio/core правила можно разделить на следующие категории:

| Категория                     | Правила                                                                                      | За что отвечают                                                                           |
| ----------------------------- | -------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| **Пространство и коллизии**   | `NoCollisionRule`, `ClearanceRule`, `SeparationRule`, `ContainmentRule`, `ZoneExclusionRule` | Запрещают пересечения, держат зазоры, удерживают внутри границ и вне запретных зон        |
| **Ориентация и выравнивание** | `OrientationRule`, `AlignmentRule`, `AxisRestrictionRule`                                    | Задают направление фасада, выравнивают соседей по оси, фиксируют координаты               |
| **Связи между объектами**     | `DistanceRule`, `PairRule`                                                                   | Притягивают или разводят пары и группы тегов по `L1`, `L2`, `L∞` или своей метрике        |
| **Лимиты и компактность**     | `ZoneLoadRule`, `BoundingBoxRule`, `UnplacedPenaltyRule`                                     | Ограничивают число или вес объектов в зоне, сжимают общий габарит, штрафуют неразмещённые |

Нужно нестандартное правило? Достаточно одного метода `Evaluate`:

```go
// Мягко притягиваем объекты к стене Y = 0
type NearWallRule struct{}

func (NearWallRule) Evaluate(e *entity.Entity, _ *rules.RuleContext) float64 {
	return max(0, float64(e.State.Anchor.Y))
}
func (NearWallRule) IsUnary() bool { return true }
```

Подключается так же, как встроенные правила: `b.AddSoftRule(NearWallRule{}, 0.5)`.

Доступные решатели, которые можно комбинировать:

- **`ExtremePointsPlacer`** — быстро расставляет объекты в свободном 2D/3D-пространстве с нуля
- **`SlotGreedyPlacer`** — быстро распределяет объекты по готовым слотам
- **`LocalSearchSolver`** — улучшает раскладку (имитация отжига с перестановками и поиском по окрестности), убирая жёсткие нарушения и подтягивая мягкие цели

## Пакеты

Большинству приложений достаточно пяти пакетов:

| Пакет                                                              | Назначение                                                                                     |
| ------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------- |
| [`geometry`](https://pkg.go.dev/github.com/arrangio/core/geometry) | Формы (`Box`, `VoxelShape`), точки, метрики расстояния и 24 ортогональных поворота             |
| [`entity`](https://pkg.go.dev/github.com/arrangio/core/entity)     | Объекты сцены (`Entity`), общие описания (`EntityDef`) и мировые границы                       |
| [`rules`](https://pkg.go.dev/github.com/arrangio/core/rules)       | Встроенные ограничения, селекторы и интерфейс `Rule` для своих правил                          |
| [`director`](https://pkg.go.dev/github.com/arrangio/core/director) | `Builder`, `ScoreDirector`, домены, слоты и фиксированный `Score`                              |
| [`solver`](https://pkg.go.dev/github.com/arrangio/core/solver)     | Конструктивные расстановщики (`ExtremePointsPlacer`, `SlotGreedyPlacer`) и `LocalSearchSolver` |

<details>
<summary>Пакеты более низкого уровня, граф зависимостей</summary>

Эти пакеты можно использовать и отдельно:

| Пакет                                                                | Назначение                                                                                                 |
| -------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| [`tags`](https://pkg.go.dev/github.com/arrangio/core/tags)           | Битовые маски тегов (`Mask`) и реестр строка–ID (`Registry`)                                               |
| [`collision`](https://pkg.go.dev/github.com/arrangio/core/collision) | Узкая фаза проверки пересечений и `CalculateOverlapDepth`                                                  |
| [`zones`](https://pkg.go.dev/github.com/arrangio/core/zones)         | Статические пространственные области (`Zone`), индексируемые отдельно от подвижных объектов                |
| [`grid`](https://pkg.go.dev/github.com/arrangio/core/grid)           | Универсальная 3D-сетка `Grid[T Spatial]` с хешированием по ключу Мортона и переиспользуемым `QueryContext` |

```text
tags, geometry
  -> collision, entity, zones
    -> grid
      -> rules
        -> director
          -> solver
```

</details>

Другие репозитории arrangio в [организации на GitHub](https://github.com/arrangio).

Проект распространяется под лицензией [Apache License 2.0](LICENSE).
