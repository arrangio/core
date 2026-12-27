import json
import os
import sys
import time
from pathlib import Path

import ortools
from ortools.sat.python import cp_model

TIME_LIMIT = 15.0


class Tracker(cp_model.CpSolverSolutionCallback):
    def __init__(self, target_obj, start_time):
        super().__init__()
        self.target_obj = target_obj
        self.start_time = start_time
        self.ttff_ms = None
        self.match_ms = None
        self.best_obj = None
        self.best_ms = None
        self.solutions = 0

    def on_solution_callback(self):
        elapsed_ms = (time.perf_counter() - self.start_time) * 1000.0
        obj = int(round(self.objective_value))
        self.solutions += 1
        if self.ttff_ms is None:
            self.ttff_ms = elapsed_ms
        self.best_obj = obj
        self.best_ms = elapsed_ms
        if self.match_ms is None and obj <= self.target_obj:
            self.match_ms = elapsed_ms


def solve_instance(inst, target_obj):
    model = cp_model.CpModel()
    w_world = inst["world_w"]
    h_world = inst["world_h"]
    items = inst["items"]
    edges = inst["edges"]

    cxs, cys = [], []
    x_ivs, y_ivs = [], []
    for i, it in enumerate(items):
        w, h = it["w"], it["h"]
        x = model.new_int_var(0, w_world - w, f"x_{i}")
        y = model.new_int_var(0, h_world - h, f"y_{i}")
        x_ivs.append(model.new_fixed_size_interval_var(x, w, f"xi_{i}"))
        y_ivs.append(model.new_fixed_size_interval_var(y, h, f"yi_{i}"))
        cxs.append(x + (w // 2))
        cys.append(y + (h // 2))

    model.add_no_overlap_2d(x_ivs, y_ivs)

    terms = []
    for k, (u, v) in enumerate(edges):
        diff_x = model.new_int_var(-w_world, w_world, f"diffx_{k}")
        diff_y = model.new_int_var(-h_world, h_world, f"diffy_{k}")
        model.add(diff_x == cxs[u] - cxs[v])
        model.add(diff_y == cys[u] - cys[v])
        ax = model.new_int_var(0, w_world, f"ax_{k}")
        ay = model.new_int_var(0, h_world, f"ay_{k}")
        model.add_abs_equality(ax, diff_x)
        model.add_abs_equality(ay, diff_y)
        terms.append(ax)
        terms.append(ay)

    model.minimize(sum(terms))

    solver = cp_model.CpSolver()
    # leave num_search_workers unset to run CP-SAT's default multi-threaded portfolio
    solver.parameters.max_time_in_seconds = TIME_LIMIT
    solver.parameters.random_seed = 42

    t0 = time.perf_counter()
    cb = Tracker(target_obj, t0)
    status = solver.solve(model, cb)
    total_ms = (time.perf_counter() - t0) * 1000.0

    return {
        "n": inst["n"],
        "status": solver.status_name(status),
        "ttff_ms": cb.ttff_ms,
        "match_ms": cb.match_ms,
        "best_obj": cb.best_obj,
        "best_ms": cb.best_ms,
        "total_ms": total_ms,
        "target_obj": target_obj,
        "solutions": cb.solutions,
        "time_limit_ms": TIME_LIMIT * 1000.0,
    }


def main():
    if len(sys.argv) < 4:
        sys.exit(f"usage: {sys.argv[0]} <instances.json> <go_results.json> <out_results.json>")

    instances = json.loads(Path(sys.argv[1]).read_text())
    go_res = json.loads(Path(sys.argv[2]).read_text())
    go_by_n = {r["n"]: r for r in go_res}

    out = {
        "ortools_version": ortools.__version__,
        "num_workers": os.cpu_count(),
        "time_limit_s": TIME_LIMIT,
        "instances": [],
    }
    for inst in instances:
        n = inst["n"]
        target = go_by_n[n]["obj"]
        r = solve_instance(inst, target)
        out["instances"].append(r)
        ttff = f"{r['ttff_ms']:.1f}ms" if r["ttff_ms"] is not None else "None"
        match = f"{r['match_ms']:.1f}ms" if r["match_ms"] is not None else "TIMEOUT"
        print(
            f"N={n:3d}  status={r['status']:8s}  ttff={ttff:>9s}  "
            f"match={match:>9s}  best_obj={r['best_obj']} (go={target})  sols={r['solutions']}"
        )

    out_path = Path(sys.argv[3])
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(json.dumps(out, indent=2))


if __name__ == "__main__":
    main()
