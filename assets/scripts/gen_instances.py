import json
import math
import random
import sys
from pathlib import Path

out_path = Path(sys.argv[1]) if len(sys.argv) > 1 else Path("/tmp/arrangio-assets/instances.json")
out_path.parent.mkdir(parents=True, exist_ok=True)

rng = random.Random(20261227)
instances = []
for n in [16, 32, 64, 128]:
    items = []
    total_area = 0
    for i in range(n):
        # even sizes in 10..24 so box centers are exact integers
        w = rng.randrange(10, 26, 2)
        h = rng.randrange(10, 26, 2)
        items.append({"id": i + 1, "w": w, "h": h})
        total_area += w * h

    # target ~45% packing density
    side = math.ceil(math.sqrt(total_area / 0.45))
    if side % 2 == 1:
        side += 1

    # connected graph with n unique undirected edges
    edges = []
    seen = set()
    for i in range(1, n):
        p = rng.randrange(0, i)
        e = (min(p, i), max(p, i))
        seen.add(e)
        edges.append([e[0], e[1]])
    while len(edges) < n:
        u = rng.randrange(0, n)
        v = rng.randrange(0, n)
        if u == v:
            continue
        e = (min(u, v), max(u, v))
        if e not in seen:
            seen.add(e)
            edges.append([e[0], e[1]])

    instances.append({
        "n": n,
        "world_w": side,
        "world_h": side,
        "items": items,
        "edges": edges,
    })

out_path.write_text(json.dumps(instances, indent=2))
print(f"wrote {len(instances)} instances to {out_path}")
for inst in instances:
    print(f"  N={inst['n']:3d}: world={inst['world_w']}x{inst['world_h']}, edges={len(inst['edges'])}")
