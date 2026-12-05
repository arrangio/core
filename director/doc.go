// package `director` holds optimization state, moves, and score calculation
//
// moves use stack-allocated `MoveOp` values (`Before` and `After` `Pose` pairs)
// so `ScoreDirector` applies and reverts any operator with zero heap allocations
// without knowing operator-specific geometry
package director
