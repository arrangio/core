window.BENCHMARK_DATA = {
  "lastUpdate": 1798891586685,
  "repoUrl": "https://github.com/arrangio/core",
  "entries": {
    "Benchmark": [
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "1ab8f58fee9a3d5d8c726789007aac6851568e32",
          "message": "perf(geometry): precalculate entity bounds",
          "timestamp": "2026-10-09T23:54:27+03:00",
          "tree_id": "bac99c51aa31f153a87e858c1fe49ddd2386a4e9",
          "url": "https://github.com/arrangio/core/commit/1ab8f58fee9a3d5d8c726789007aac6851568e32"
        },
        "date": 1791579470638,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 28.01,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "42825410 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 28.01,
            "unit": "ns/op",
            "extra": "42825410 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "42825410 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "42825410 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2684,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "447426 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2684,
            "unit": "ns/op",
            "extra": "447426 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "447426 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "447426 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 338.2,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3547491 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 338.2,
            "unit": "ns/op",
            "extra": "3547491 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3547491 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3547491 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 990.2,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1211584 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 990.2,
            "unit": "ns/op",
            "extra": "1211584 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1211584 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1211584 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 3510,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "340866 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 3510,
            "unit": "ns/op",
            "extra": "340866 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "340866 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "340866 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 58.95,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "20625399 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 58.95,
            "unit": "ns/op",
            "extra": "20625399 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "20625399 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "20625399 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 149840289,
            "unit": "ns/op\t        72.00 iters/op\t     31993 stress\t   56731 B/op\t     815 allocs/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 149840289,
            "unit": "ns/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 72,
            "unit": "iters/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 31993,
            "unit": "stress",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 56731,
            "unit": "B/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 815,
            "unit": "allocs/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 2104546896,
            "unit": "ns/op\t        77.00 iters/op\t    340808 stress\t  204576 B/op\t     872 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 2104546896,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 77,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 340808,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 204576,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 872,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 29787494187,
            "unit": "ns/op\t        80.00 iters/op\t   3560443 stress\t 1083072 B/op\t     907 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 29787494187,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 80,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 3560443,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 1083072,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 907,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 14026953,
            "unit": "ns/op\t    2712 B/op\t      11 allocs/op",
            "extra": "75 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 14026953,
            "unit": "ns/op",
            "extra": "75 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 2712,
            "unit": "B/op",
            "extra": "75 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "75 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 27996,
            "unit": "ns/op\t     576 B/op\t      11 allocs/op",
            "extra": "43782 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 27996,
            "unit": "ns/op",
            "extra": "43782 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 576,
            "unit": "B/op",
            "extra": "43782 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "43782 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "2edf96e74183a86217aa9473be3ade5b3cfbc299",
          "message": "grid: optimize `QueryContext` deduplication with Fibonacci (multiplicative) hashing",
          "timestamp": "2026-10-22T18:46:26+03:00",
          "tree_id": "cfedc93cde7027f76f2d0a19731e7215ab8900f8",
          "url": "https://github.com/arrangio/core/commit/2edf96e74183a86217aa9473be3ade5b3cfbc299"
        },
        "date": 1792684198025,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 27.61,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "43243808 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 27.61,
            "unit": "ns/op",
            "extra": "43243808 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "43243808 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "43243808 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2640,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "454388 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2640,
            "unit": "ns/op",
            "extra": "454388 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "454388 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "454388 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 342.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3534518 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 342.6,
            "unit": "ns/op",
            "extra": "3534518 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3534518 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3534518 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 984.4,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1223295 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 984.4,
            "unit": "ns/op",
            "extra": "1223295 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1223295 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1223295 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1026,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1026,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 59.56,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "19218273 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 59.56,
            "unit": "ns/op",
            "extra": "19218273 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "19218273 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "19218273 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 107278078,
            "unit": "ns/op\t        68.00 iters/op\t     24416 stress\t   48619 B/op\t     791 allocs/op",
            "extra": "10 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 107278078,
            "unit": "ns/op",
            "extra": "10 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 68,
            "unit": "iters/op",
            "extra": "10 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 24416,
            "unit": "stress",
            "extra": "10 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 48619,
            "unit": "B/op",
            "extra": "10 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 791,
            "unit": "allocs/op",
            "extra": "10 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1519522444,
            "unit": "ns/op\t        76.00 iters/op\t    336489 stress\t  174848 B/op\t     837 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1519522444,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 76,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 336489,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 174848,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 837,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 25171093421,
            "unit": "ns/op\t        81.00 iters/op\t   3580064 stress\t 1054384 B/op\t     893 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 25171093421,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 81,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 3580064,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 1054384,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 893,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 10661041,
            "unit": "ns/op\t    1913 B/op\t      11 allocs/op",
            "extra": "98 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 10661041,
            "unit": "ns/op",
            "extra": "98 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 1913,
            "unit": "B/op",
            "extra": "98 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "98 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 28322,
            "unit": "ns/op\t     576 B/op\t      11 allocs/op",
            "extra": "42532 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 28322,
            "unit": "ns/op",
            "extra": "42532 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 576,
            "unit": "B/op",
            "extra": "42532 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "42532 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "f829b5657c86129c45c4c3d2c3631c4974ba66c7",
          "message": "fix(grid): prevent hash table from overflowing",
          "timestamp": "2026-10-22T18:51:59+03:00",
          "tree_id": "d51e352b90abd2e59bfdf09154e5f04c41efc365",
          "url": "https://github.com/arrangio/core/commit/f829b5657c86129c45c4c3d2c3631c4974ba66c7"
        },
        "date": 1792684585483,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 35.32,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "34139965 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 35.32,
            "unit": "ns/op",
            "extra": "34139965 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "34139965 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "34139965 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 3763,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "323649 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 3763,
            "unit": "ns/op",
            "extra": "323649 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "323649 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "323649 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 427.4,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2783976 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 427.4,
            "unit": "ns/op",
            "extra": "2783976 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2783976 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2783976 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1267,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "957164 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1267,
            "unit": "ns/op",
            "extra": "957164 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "957164 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "957164 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1358,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "875816 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1358,
            "unit": "ns/op",
            "extra": "875816 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "875816 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "875816 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 72.93,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "16199497 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 72.93,
            "unit": "ns/op",
            "extra": "16199497 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "16199497 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "16199497 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 137852507,
            "unit": "ns/op\t        71.00 iters/op\t     32411 stress\t   54824 B/op\t     800 allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 137852507,
            "unit": "ns/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 71,
            "unit": "iters/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 32411,
            "unit": "stress",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 54824,
            "unit": "B/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 800,
            "unit": "allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 2206480200,
            "unit": "ns/op\t        79.00 iters/op\t    353819 stress\t  209360 B/op\t     875 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 2206480200,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 79,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 353819,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 209360,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 875,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 37201211563,
            "unit": "ns/op\t        80.00 iters/op\t   3581462 stress\t 1095680 B/op\t     889 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 37201211563,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 80,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 3581462,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 1095680,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 889,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 17586429,
            "unit": "ns/op\t    3220 B/op\t      11 allocs/op",
            "extra": "62 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 17586429,
            "unit": "ns/op",
            "extra": "62 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 3220,
            "unit": "B/op",
            "extra": "62 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "62 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 32264,
            "unit": "ns/op\t     576 B/op\t      11 allocs/op",
            "extra": "36780 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 32264,
            "unit": "ns/op",
            "extra": "36780 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 576,
            "unit": "B/op",
            "extra": "36780 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "36780 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "0c5fe9359115bb522c3c78db3479c90c6a2ef9ae",
          "message": "refactor(solver): do not create worker every iteration",
          "timestamp": "2026-10-22T19:36:45+03:00",
          "tree_id": "69c17fe37f196f808e10ca172c9aa9d8c6607392",
          "url": "https://github.com/arrangio/core/commit/0c5fe9359115bb522c3c78db3479c90c6a2ef9ae"
        },
        "date": 1792687201420,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 20.97,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "56228190 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 20.97,
            "unit": "ns/op",
            "extra": "56228190 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "56228190 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "56228190 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 1814,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "665234 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 1814,
            "unit": "ns/op",
            "extra": "665234 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "665234 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "665234 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 233.2,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "5145164 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 233.2,
            "unit": "ns/op",
            "extra": "5145164 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "5145164 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "5145164 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 702,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1675604 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 702,
            "unit": "ns/op",
            "extra": "1675604 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1675604 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1675604 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 744.3,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1614249 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 744.3,
            "unit": "ns/op",
            "extra": "1614249 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1614249 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1614249 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 20.79,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "56446620 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 20.79,
            "unit": "ns/op",
            "extra": "56446620 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "56446620 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "56446620 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 89985850,
            "unit": "ns/op\t        72.00 iters/op\t     33815 stress\t    5304 B/op\t      10 allocs/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 89985850,
            "unit": "ns/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 72,
            "unit": "iters/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 33815,
            "unit": "stress",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 5304,
            "unit": "B/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 10,
            "unit": "allocs/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1407996603,
            "unit": "ns/op\t        79.00 iters/op\t    350961 stress\t  166688 B/op\t      21 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1407996603,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 79,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 350961,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 166688,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 21,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 33418753718,
            "unit": "ns/op\t        81.00 iters/op\t   3562055 stress\t 1052016 B/op\t      44 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 33418753718,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 81,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 3562055,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 1052016,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 44,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 7134532,
            "unit": "ns/op\t    2867 B/op\t       7 allocs/op",
            "extra": "148 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 7134532,
            "unit": "ns/op",
            "extra": "148 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 2867,
            "unit": "B/op",
            "extra": "148 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "148 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 20040,
            "unit": "ns/op\t     257 B/op\t       6 allocs/op",
            "extra": "59379 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 20040,
            "unit": "ns/op",
            "extra": "59379 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 257,
            "unit": "B/op",
            "extra": "59379 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "59379 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "2f3330179da26183d12f9d6a849a8c883245e917",
          "message": "grid: early exit in `QueryBuf`, `Insert` and `Remove` methods if coordinates are outside of the grid",
          "timestamp": "2026-10-24T17:59:23+03:00",
          "tree_id": "4e653aaeea4ec17d9019cc044c3c83d7c244030e",
          "url": "https://github.com/arrangio/core/commit/2f3330179da26183d12f9d6a849a8c883245e917"
        },
        "date": 1792854157330,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 36.29,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "33249781 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 36.29,
            "unit": "ns/op",
            "extra": "33249781 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "33249781 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "33249781 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 3875,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "321448 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 3875,
            "unit": "ns/op",
            "extra": "321448 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "321448 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "321448 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 428.8,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2798804 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 428.8,
            "unit": "ns/op",
            "extra": "2798804 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2798804 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2798804 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1229,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1229,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1346,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "901837 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1346,
            "unit": "ns/op",
            "extra": "901837 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "901837 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "901837 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 35.34,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "33928402 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 35.34,
            "unit": "ns/op",
            "extra": "33928402 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "33928402 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "33928402 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 141199369,
            "unit": "ns/op\t        66.00 iters/op\t     23436 stress\t    7964 B/op\t      13 allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 141199369,
            "unit": "ns/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 66,
            "unit": "iters/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 23436,
            "unit": "stress",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 7964,
            "unit": "B/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 13,
            "unit": "allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 2087107962,
            "unit": "ns/op\t        74.00 iters/op\t    240960 stress\t   33920 B/op\t      18 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 2087107962,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 74,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 240960,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 33920,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 18,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 31734969343,
            "unit": "ns/op\t        80.00 iters/op\t   2356371 stress\t 1049856 B/op\t      15 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 31734969343,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 80,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2356371,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 1049856,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 15,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 24970252,
            "unit": "ns/op\t    1912 B/op\t       9 allocs/op",
            "extra": "44 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 24970252,
            "unit": "ns/op",
            "extra": "44 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 1912,
            "unit": "B/op",
            "extra": "44 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 9,
            "unit": "allocs/op",
            "extra": "44 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 28772,
            "unit": "ns/op\t     257 B/op\t       6 allocs/op",
            "extra": "41542 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 28772,
            "unit": "ns/op",
            "extra": "41542 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 257,
            "unit": "B/op",
            "extra": "41542 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "41542 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "48644486f17afaa28bebb70bac7bd90f409de7a0",
          "message": "rules(orientation): start checking rotation indexes from 0 instead of 1",
          "timestamp": "2026-10-26T21:32:17+03:00",
          "tree_id": "bcdab5389b1f1b66e190619d0f408be0afe981e4",
          "url": "https://github.com/arrangio/core/commit/48644486f17afaa28bebb70bac7bd90f409de7a0"
        },
        "date": 1793039784848,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 36.23,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "33152732 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 36.23,
            "unit": "ns/op",
            "extra": "33152732 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "33152732 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "33152732 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 3819,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "315301 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 3819,
            "unit": "ns/op",
            "extra": "315301 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "315301 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "315301 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 458,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2751207 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 458,
            "unit": "ns/op",
            "extra": "2751207 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2751207 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2751207 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1184,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1184,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1321,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "907340 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1321,
            "unit": "ns/op",
            "extra": "907340 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "907340 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "907340 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 34.94,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "33705668 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 34.94,
            "unit": "ns/op",
            "extra": "33705668 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "33705668 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "33705668 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 143103330,
            "unit": "ns/op\t        73.00 iters/op\t     24644 stress\t    7848 B/op\t      12 allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 143103330,
            "unit": "ns/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 73,
            "unit": "iters/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 24644,
            "unit": "stress",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 7848,
            "unit": "B/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 12,
            "unit": "allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 2037621140,
            "unit": "ns/op\t        71.00 iters/op\t    234267 stress\t   42800 B/op\t      19 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 2037621140,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 71,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 234267,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 42800,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 19,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 31027886420,
            "unit": "ns/op\t        79.00 iters/op\t   2347331 stress\t 1052448 B/op\t      25 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 31027886420,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 79,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2347331,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 1052448,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 25,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 24484571,
            "unit": "ns/op\t    1507 B/op\t       7 allocs/op",
            "extra": "45 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 24484571,
            "unit": "ns/op",
            "extra": "45 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 1507,
            "unit": "B/op",
            "extra": "45 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "45 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 29830,
            "unit": "ns/op\t     258 B/op\t       6 allocs/op",
            "extra": "40316 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 29830,
            "unit": "ns/op",
            "extra": "40316 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 258,
            "unit": "B/op",
            "extra": "40316 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "40316 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "66b37c8d08c46b3966520f52ec7e94e2b5afb171",
          "message": "rules: export `CalculateRepulsion` and `CalculateAxisOverlap` functions to make use of them in third-party rules",
          "timestamp": "2026-11-02T18:28:50+03:00",
          "tree_id": "203e70f550abe079a9db46b105697adc3fbdd5b0",
          "url": "https://github.com/arrangio/core/commit/66b37c8d08c46b3966520f52ec7e94e2b5afb171"
        },
        "date": 1793636332922,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 19.59,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "60810158 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 19.59,
            "unit": "ns/op",
            "extra": "60810158 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "60810158 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "60810158 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 1700,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "710227 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 1700,
            "unit": "ns/op",
            "extra": "710227 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "710227 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "710227 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 203.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "5904856 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 203.6,
            "unit": "ns/op",
            "extra": "5904856 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "5904856 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "5904856 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 657.1,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1830344 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 657.1,
            "unit": "ns/op",
            "extra": "1830344 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1830344 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1830344 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 707.7,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1692979 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 707.7,
            "unit": "ns/op",
            "extra": "1692979 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1692979 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1692979 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 19.27,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "62119893 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 19.27,
            "unit": "ns/op",
            "extra": "62119893 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "62119893 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "62119893 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 86756765,
            "unit": "ns/op\t        66.00 iters/op\t     24074 stress\t    5833 B/op\t      11 allocs/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 86756765,
            "unit": "ns/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 66,
            "unit": "iters/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 24074,
            "unit": "stress",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 5833,
            "unit": "B/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1347100242,
            "unit": "ns/op\t        73.00 iters/op\t    239652 stress\t   33920 B/op\t      18 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1347100242,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 73,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 239652,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 33920,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 18,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 21717414405,
            "unit": "ns/op\t        77.00 iters/op\t   2352909 stress\t 1052336 B/op\t      24 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 21717414405,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 77,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2352909,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 1052336,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 24,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 13691490,
            "unit": "ns/op\t    2996 B/op\t       7 allocs/op",
            "extra": "74 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 13691490,
            "unit": "ns/op",
            "extra": "74 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 2996,
            "unit": "B/op",
            "extra": "74 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "74 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 14621,
            "unit": "ns/op\t     256 B/op\t       6 allocs/op",
            "extra": "82405 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 14621,
            "unit": "ns/op",
            "extra": "82405 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 256,
            "unit": "B/op",
            "extra": "82405 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "82405 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "1ecb964fb9277f394c5657006dcacbf1261aacfe",
          "message": "nosec: mathematically safe `uint32` conversions",
          "timestamp": "2026-11-03T16:19:28+03:00",
          "tree_id": "bfe2e9b994a459d8aa775ad24571cd507dc1f0ab",
          "url": "https://github.com/arrangio/core/commit/1ecb964fb9277f394c5657006dcacbf1261aacfe"
        },
        "date": 1793712161017,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 40.58,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "29310308 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 40.58,
            "unit": "ns/op",
            "extra": "29310308 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "29310308 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "29310308 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 6770,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "177442 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 6770,
            "unit": "ns/op",
            "extra": "177442 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "177442 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "177442 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 325.1,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3695932 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 325.1,
            "unit": "ns/op",
            "extra": "3695932 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3695932 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3695932 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 797.1,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1505336 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 797.1,
            "unit": "ns/op",
            "extra": "1505336 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1505336 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1505336 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1259,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "902110 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1259,
            "unit": "ns/op",
            "extra": "902110 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "902110 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "902110 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 30.03,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "39210411 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 30.03,
            "unit": "ns/op",
            "extra": "39210411 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "39210411 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "39210411 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 169797002,
            "unit": "ns/op\t        76.00 iters/op\t     23203 stress\t    1452 B/op\t       8 allocs/op",
            "extra": "24 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 169797002,
            "unit": "ns/op",
            "extra": "24 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 76,
            "unit": "iters/op",
            "extra": "24 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 23203,
            "unit": "stress",
            "extra": "24 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 1452,
            "unit": "B/op",
            "extra": "24 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 8,
            "unit": "allocs/op",
            "extra": "24 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1371102948,
            "unit": "ns/op\t       100.0 iters/op\t    216524 stress\t   67904 B/op\t      15 allocs/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1371102948,
            "unit": "ns/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 100,
            "unit": "iters/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 216524,
            "unit": "stress",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 67904,
            "unit": "B/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 15,
            "unit": "allocs/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 3706148202,
            "unit": "ns/op\t       100.0 iters/op\t   2139311 stress\t 1008096 B/op\t       9 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 3706148202,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 100,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2139311,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 1008096,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 9,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 27542132,
            "unit": "ns/op\t     699 B/op\t       7 allocs/op",
            "extra": "42 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 27542132,
            "unit": "ns/op",
            "extra": "42 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 699,
            "unit": "B/op",
            "extra": "42 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "42 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 3965321644,
            "unit": "ns/op\t     256 B/op\t       6 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 3965321644,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 256,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 27416,
            "unit": "ns/op\t     258 B/op\t       6 allocs/op",
            "extra": "42644 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 27416,
            "unit": "ns/op",
            "extra": "42644 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 258,
            "unit": "B/op",
            "extra": "42644 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "42644 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "fb7b836d968c532b5605e4d8944752c96ebfb36d",
          "message": "perf(grid): compact `gridNode` as storing `minBounds` and `maxBounds` was x3 memory ineffecient and caused it to be out of L1/L2 CPU cache",
          "timestamp": "2026-11-04T15:04:23+03:00",
          "tree_id": "73179523a9787f4437a420789571d41a2f6ebbf5",
          "url": "https://github.com/arrangio/core/commit/fb7b836d968c532b5605e4d8944752c96ebfb36d"
        },
        "date": 1793795611880,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 38.43,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "31127859 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 38.43,
            "unit": "ns/op",
            "extra": "31127859 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "31127859 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "31127859 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 4567,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "260384 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 4567,
            "unit": "ns/op",
            "extra": "260384 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "260384 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "260384 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 382.2,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3105705 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 382.2,
            "unit": "ns/op",
            "extra": "3105705 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3105705 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3105705 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1231,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "970509 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1231,
            "unit": "ns/op",
            "extra": "970509 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "970509 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "970509 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1864,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "645043 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1864,
            "unit": "ns/op",
            "extra": "645043 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "645043 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "645043 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 35.15,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "33730569 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 35.15,
            "unit": "ns/op",
            "extra": "33730569 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "33730569 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "33730569 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 272280280,
            "unit": "ns/op\t        77.00 iters/op\t     26560 stress\t    7257 B/op\t      11 allocs/op",
            "extra": "18 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 272280280,
            "unit": "ns/op",
            "extra": "18 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 77,
            "unit": "iters/op",
            "extra": "18 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 26560,
            "unit": "stress",
            "extra": "18 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 7257,
            "unit": "B/op",
            "extra": "18 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "18 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 975454406,
            "unit": "ns/op\t        86.00 iters/op\t    181666 stress\t   45184 B/op\t      13 allocs/op",
            "extra": "3 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 975454406,
            "unit": "ns/op",
            "extra": "3 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 86,
            "unit": "iters/op",
            "extra": "3 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 181666,
            "unit": "stress",
            "extra": "3 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 45184,
            "unit": "B/op",
            "extra": "3 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 13,
            "unit": "allocs/op",
            "extra": "3 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 3488797873,
            "unit": "ns/op\t       100.0 iters/op\t   2132689 stress\t 1007872 B/op\t       7 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 3488797873,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 100,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2132689,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 1007872,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 23101877,
            "unit": "ns/op\t    3226 B/op\t       6 allocs/op",
            "extra": "48 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 23101877,
            "unit": "ns/op",
            "extra": "48 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 3226,
            "unit": "B/op",
            "extra": "48 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "48 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 3944944156,
            "unit": "ns/op\t    1216 B/op\t       8 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 3944944156,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 1216,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 8,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 27812,
            "unit": "ns/op\t     257 B/op\t       6 allocs/op",
            "extra": "42140 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 27812,
            "unit": "ns/op",
            "extra": "42140 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 257,
            "unit": "B/op",
            "extra": "42140 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "42140 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "53771a78bd2b52371967b3c6d7aebdd3b3b74e4b",
          "message": "chore: bye, Jules",
          "timestamp": "2026-11-08T10:26:58+03:00",
          "tree_id": "d450c3498e9ff8ce2ac2558ef16077164307afc5",
          "url": "https://github.com/arrangio/core/commit/53771a78bd2b52371967b3c6d7aebdd3b3b74e4b"
        },
        "date": 1794122998752,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 30.16,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "39523212 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 30.16,
            "unit": "ns/op",
            "extra": "39523212 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "39523212 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "39523212 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 3297,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "363331 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 3297,
            "unit": "ns/op",
            "extra": "363331 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "363331 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "363331 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 333.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3587856 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 333.6,
            "unit": "ns/op",
            "extra": "3587856 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3587856 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3587856 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1021,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1021,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1508,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "793638 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1508,
            "unit": "ns/op",
            "extra": "793638 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "793638 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "793638 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 27.81,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "42883675 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 27.81,
            "unit": "ns/op",
            "extra": "42883675 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "42883675 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "42883675 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 220585160,
            "unit": "ns/op\t        77.00 iters/op\t     26870 stress\t    5908 B/op\t       8 allocs/op",
            "extra": "21 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 220585160,
            "unit": "ns/op",
            "extra": "21 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 77,
            "unit": "iters/op",
            "extra": "21 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 26870,
            "unit": "stress",
            "extra": "21 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 5908,
            "unit": "B/op",
            "extra": "21 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 8,
            "unit": "allocs/op",
            "extra": "21 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 799634241,
            "unit": "ns/op\t        85.00 iters/op\t    185875 stress\t   44661 B/op\t       8 allocs/op",
            "extra": "3 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 799634241,
            "unit": "ns/op",
            "extra": "3 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 85,
            "unit": "iters/op",
            "extra": "3 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 185875,
            "unit": "stress",
            "extra": "3 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 44661,
            "unit": "B/op",
            "extra": "3 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 8,
            "unit": "allocs/op",
            "extra": "3 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 2787989480,
            "unit": "ns/op\t       100.0 iters/op\t   2133741 stress\t 1008432 B/op\t      12 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 2787989480,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 100,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2133741,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 1008432,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 12,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 20175544,
            "unit": "ns/op\t    2932 B/op\t       7 allocs/op",
            "extra": "56 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 20175544,
            "unit": "ns/op",
            "extra": "56 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 2932,
            "unit": "B/op",
            "extra": "56 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "56 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 3332661390,
            "unit": "ns/op\t     256 B/op\t       6 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 3332661390,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 256,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 22571,
            "unit": "ns/op\t     257 B/op\t       6 allocs/op",
            "extra": "52081 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 22571,
            "unit": "ns/op",
            "extra": "52081 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 257,
            "unit": "B/op",
            "extra": "52081 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "52081 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "437d08c3906e4656c797b48960262dcae6a078ed",
          "message": "fix(containment): even if object is outside of zone from the left and from the right simultaneously, calculate the displacements independently of one other",
          "timestamp": "2026-11-14T23:20:36+03:00",
          "tree_id": "95ff572aae707e5b03265aa3868a2a4b33f7fa3c",
          "url": "https://github.com/arrangio/core/commit/437d08c3906e4656c797b48960262dcae6a078ed"
        },
        "date": 1794688162535,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 22.65,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "51097560 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 22.65,
            "unit": "ns/op",
            "extra": "51097560 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "51097560 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "51097560 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2228,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "537618 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2228,
            "unit": "ns/op",
            "extra": "537618 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "537618 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "537618 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 178.2,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "6531057 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 178.2,
            "unit": "ns/op",
            "extra": "6531057 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "6531057 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "6531057 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 692.8,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1727132 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 692.8,
            "unit": "ns/op",
            "extra": "1727132 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1727132 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1727132 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1097,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1097,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 20.97,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "56444706 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 20.97,
            "unit": "ns/op",
            "extra": "56444706 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "56444706 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "56444706 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 96399880,
            "unit": "ns/op\t        69.00 iters/op\t     22871 stress\t    2061 B/op\t      10 allocs/op",
            "extra": "18 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 96399880,
            "unit": "ns/op",
            "extra": "18 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 69,
            "unit": "iters/op",
            "extra": "18 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 22871,
            "unit": "stress",
            "extra": "18 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 2061,
            "unit": "B/op",
            "extra": "18 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 10,
            "unit": "allocs/op",
            "extra": "18 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1051837345,
            "unit": "ns/op\t        77.00 iters/op\t    235600 stress\t    1320 B/op\t      11 allocs/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1051837345,
            "unit": "ns/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 77,
            "unit": "iters/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 235600,
            "unit": "stress",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 1320,
            "unit": "B/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 6226442665,
            "unit": "ns/op\t       100.0 iters/op\t   2274084 stress\t 1007984 B/op\t       8 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 6226442665,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 100,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2274084,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 1007984,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 8,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 13215646,
            "unit": "ns/op\t    2448 B/op\t       7 allocs/op",
            "extra": "80 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 13215646,
            "unit": "ns/op",
            "extra": "80 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 2448,
            "unit": "B/op",
            "extra": "80 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "80 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 2766403104,
            "unit": "ns/op\t     256 B/op\t       6 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 2766403104,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 256,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 16667,
            "unit": "ns/op\t     256 B/op\t       6 allocs/op",
            "extra": "69846 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 16667,
            "unit": "ns/op",
            "extra": "69846 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 256,
            "unit": "B/op",
            "extra": "69846 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "69846 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "9a0eeae5c9ac0fdd74054371cd2f68d84b3bcc0c",
          "message": "fix(grid): use half-open intervals",
          "timestamp": "2026-11-19T19:59:57+03:00",
          "tree_id": "d1fd50b4b6be94eb8b8ec6f151b6c4dd2ffd7c1a",
          "url": "https://github.com/arrangio/core/commit/9a0eeae5c9ac0fdd74054371cd2f68d84b3bcc0c"
        },
        "date": 1795107890751,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 25.54,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "46819207 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 25.54,
            "unit": "ns/op",
            "extra": "46819207 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "46819207 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "46819207 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2242,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "536674 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2242,
            "unit": "ns/op",
            "extra": "536674 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "536674 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "536674 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 177.1,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "6748165 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 177.1,
            "unit": "ns/op",
            "extra": "6748165 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "6748165 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "6748165 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 710.8,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1682685 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 710.8,
            "unit": "ns/op",
            "extra": "1682685 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1682685 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1682685 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1125,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1125,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 22.46,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "53364939 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 22.46,
            "unit": "ns/op",
            "extra": "53364939 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "53364939 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "53364939 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 63063691,
            "unit": "ns/op\t        70.00 iters/op\t     24141 stress\t    1359 B/op\t      10 allocs/op",
            "extra": "19 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 63063691,
            "unit": "ns/op",
            "extra": "19 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 70,
            "unit": "iters/op",
            "extra": "19 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 24141,
            "unit": "stress",
            "extra": "19 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 1359,
            "unit": "B/op",
            "extra": "19 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 10,
            "unit": "allocs/op",
            "extra": "19 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 730297858,
            "unit": "ns/op\t        78.00 iters/op\t    234938 stress\t     816 B/op\t      11 allocs/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 730297858,
            "unit": "ns/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 78,
            "unit": "iters/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 234938,
            "unit": "stress",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 816,
            "unit": "B/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 7666312957,
            "unit": "ns/op\t        87.00 iters/op\t   2386054 stress\t     592 B/op\t       9 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 7666312957,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 87,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2386054,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 592,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 9,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 11096070,
            "unit": "ns/op\t     577 B/op\t       7 allocs/op",
            "extra": "93 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 11096070,
            "unit": "ns/op",
            "extra": "93 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 577,
            "unit": "B/op",
            "extra": "93 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "93 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 2557652172,
            "unit": "ns/op\t     256 B/op\t       6 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 2557652172,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 256,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 683775,
            "unit": "ns/op\t     292 B/op\t       6 allocs/op",
            "extra": "1732 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 683775,
            "unit": "ns/op",
            "extra": "1732 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 292,
            "unit": "B/op",
            "extra": "1732 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "1732 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "0ca5ec3e7af01acdf0814fedaa5419c2b7e295d9",
          "message": "fix(collision): do not detect collisions for 0-volume boxes",
          "timestamp": "2026-11-21T22:50:04+03:00",
          "tree_id": "e7cf98a3f85db857d0171e923f49727a34b3b9cf",
          "url": "https://github.com/arrangio/core/commit/0ca5ec3e7af01acdf0814fedaa5419c2b7e295d9"
        },
        "date": 1795291159175,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 43.66,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "27439952 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 43.66,
            "unit": "ns/op",
            "extra": "27439952 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "27439952 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "27439952 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 4735,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "254096 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 4735,
            "unit": "ns/op",
            "extra": "254096 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "254096 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "254096 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 367.3,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3233778 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 367.3,
            "unit": "ns/op",
            "extra": "3233778 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3233778 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3233778 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1200,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1200,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1879,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "635882 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1879,
            "unit": "ns/op",
            "extra": "635882 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "635882 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "635882 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 38.76,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "30795658 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 38.76,
            "unit": "ns/op",
            "extra": "30795658 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "30795658 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "30795658 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 97419772,
            "unit": "ns/op\t        70.00 iters/op\t     23243 stress\t    1710 B/op\t      11 allocs/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 97419772,
            "unit": "ns/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 70,
            "unit": "iters/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 23243,
            "unit": "stress",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 1710,
            "unit": "B/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1125496152,
            "unit": "ns/op\t        75.00 iters/op\t    239538 stress\t     480 B/op\t       8 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1125496152,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 75,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 239538,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 480,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 8,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 12553998911,
            "unit": "ns/op\t       100.0 iters/op\t   2381174 stress\t     816 B/op\t      11 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 12553998911,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 100,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2381174,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 816,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 19788760,
            "unit": "ns/op\t     637 B/op\t       7 allocs/op",
            "extra": "55 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 19788760,
            "unit": "ns/op",
            "extra": "55 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 637,
            "unit": "B/op",
            "extra": "55 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "55 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 3770221317,
            "unit": "ns/op\t     256 B/op\t       6 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 3770221317,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 256,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 1346145,
            "unit": "ns/op\t     332 B/op\t       6 allocs/op",
            "extra": "882 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 1346145,
            "unit": "ns/op",
            "extra": "882 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 332,
            "unit": "B/op",
            "extra": "882 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "882 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "d743f91ad19677736c56a0cd5c0486d19c4f6c6e",
          "message": "security(rotations): clamp `int16` from up and down with `clampInt16()` method",
          "timestamp": "2026-11-22T19:36:05+03:00",
          "tree_id": "068560ab6f76731e87d546fb83bca3417fe46154",
          "url": "https://github.com/arrangio/core/commit/d743f91ad19677736c56a0cd5c0486d19c4f6c6e"
        },
        "date": 1795365534491,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 28.97,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "41666293 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 28.97,
            "unit": "ns/op",
            "extra": "41666293 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "41666293 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "41666293 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 3400,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "352723 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 3400,
            "unit": "ns/op",
            "extra": "352723 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "352723 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "352723 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 322.7,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3700844 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 322.7,
            "unit": "ns/op",
            "extra": "3700844 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3700844 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3700844 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1256,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "959162 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1256,
            "unit": "ns/op",
            "extra": "959162 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "959162 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "959162 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1287,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "941824 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1287,
            "unit": "ns/op",
            "extra": "941824 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "941824 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "941824 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 26.33,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "45798710 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 26.33,
            "unit": "ns/op",
            "extra": "45798710 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "45798710 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "45798710 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 96981242,
            "unit": "ns/op\t        68.00 iters/op\t     26579 stress\t      48 B/op\t       0 allocs/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 96981242,
            "unit": "ns/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 68,
            "unit": "iters/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 26579,
            "unit": "stress",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 48,
            "unit": "B/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "12 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 880309778,
            "unit": "ns/op\t        83.00 iters/op\t    251216 stress\t     232 B/op\t       2 allocs/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 880309778,
            "unit": "ns/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 83,
            "unit": "iters/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 251216,
            "unit": "stress",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 232,
            "unit": "B/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 2,
            "unit": "allocs/op",
            "extra": "2 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 7627422545,
            "unit": "ns/op\t       100.0 iters/op\t   2456300 stress\t     224 B/op\t       2 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 7627422545,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 100,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2456300,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 224,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 2,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 21943021,
            "unit": "ns/op\t      28 B/op\t       0 allocs/op",
            "extra": "52 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 21943021,
            "unit": "ns/op",
            "extra": "52 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 28,
            "unit": "B/op",
            "extra": "52 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "52 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 2779728096,
            "unit": "ns/op\t     784 B/op\t       7 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 2779728096,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 784,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 2768394,
            "unit": "ns/op\t      15 B/op\t       0 allocs/op",
            "extra": "429 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 2768394,
            "unit": "ns/op",
            "extra": "429 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 15,
            "unit": "B/op",
            "extra": "429 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "429 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "a8861ccf662c16a7a22698b6a49dae88bdc549df",
          "message": "fix(gosec): ignore G115 overflow conversion warnings",
          "timestamp": "2026-11-26T19:27:54+03:00",
          "tree_id": "a0fea48bd28c948c20dc99d6867598015449bb41",
          "url": "https://github.com/arrangio/core/commit/a8861ccf662c16a7a22698b6a49dae88bdc549df"
        },
        "date": 1795710674494,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 48.82,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "24928309 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 48.82,
            "unit": "ns/op",
            "extra": "24928309 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "24928309 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "24928309 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 3676,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "328070 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 3676,
            "unit": "ns/op",
            "extra": "328070 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "328070 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "328070 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 455.4,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2635088 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 455.4,
            "unit": "ns/op",
            "extra": "2635088 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2635088 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2635088 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 2071,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "589645 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 2071,
            "unit": "ns/op",
            "extra": "589645 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "589645 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "589645 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1995,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "595882 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1995,
            "unit": "ns/op",
            "extra": "595882 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "595882 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "595882 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 41.71,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "28522704 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 41.71,
            "unit": "ns/op",
            "extra": "28522704 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "28522704 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "28522704 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 201082619,
            "unit": "ns/op\t        68.00 iters/op\t     24205 stress\t   20405 B/op\t       2 allocs/op",
            "extra": "6 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 201082619,
            "unit": "ns/op",
            "extra": "6 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 68,
            "unit": "iters/op",
            "extra": "6 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 24205,
            "unit": "stress",
            "extra": "6 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 20405,
            "unit": "B/op",
            "extra": "6 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 2,
            "unit": "allocs/op",
            "extra": "6 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 2532955074,
            "unit": "ns/op\t        74.00 iters/op\t    241217 stress\t 2654096 B/op\t      23 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 2532955074,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 74,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 241217,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 2654096,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 23,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 29060143354,
            "unit": "ns/op\t        81.00 iters/op\t   2504423 stress\t32260768 B/op\t      40 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 29060143354,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 81,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2504423,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 32260768,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 40,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 46289071,
            "unit": "ns/op\t  102093 B/op\t       1 allocs/op",
            "extra": "26 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 46289071,
            "unit": "ns/op",
            "extra": "26 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 102093,
            "unit": "B/op",
            "extra": "26 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 1,
            "unit": "allocs/op",
            "extra": "26 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 5297240401,
            "unit": "ns/op\t313221456 B/op\t      47 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 5297240401,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 313221456,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 47,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 25955,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "46082 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 25955,
            "unit": "ns/op",
            "extra": "46082 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "46082 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "46082 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "4259fbdf2670bd6dcac36dce9f451b5cac3a65f2",
          "message": "perf(`force_solver`): pre-allocate `movedRecords`\n\n- wake up all entities in the scene if more than 1/4 of them are in `movedRecords`",
          "timestamp": "2026-11-26T19:43:29+03:00",
          "tree_id": "55fb43894ff105a69de4c30c8d1ab7c20cc48901",
          "url": "https://github.com/arrangio/core/commit/4259fbdf2670bd6dcac36dce9f451b5cac3a65f2"
        },
        "date": 1795711582222,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 37.19,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "32181456 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 37.19,
            "unit": "ns/op",
            "extra": "32181456 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "32181456 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "32181456 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2920,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "410814 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2920,
            "unit": "ns/op",
            "extra": "410814 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "410814 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "410814 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 353.4,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3395854 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 353.4,
            "unit": "ns/op",
            "extra": "3395854 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3395854 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3395854 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1545,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "767584 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1545,
            "unit": "ns/op",
            "extra": "767584 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "767584 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "767584 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1543,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "780732 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1543,
            "unit": "ns/op",
            "extra": "780732 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "780732 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "780732 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 32.43,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "36940071 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 32.43,
            "unit": "ns/op",
            "extra": "36940071 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "36940071 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "36940071 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 132950026,
            "unit": "ns/op\t        63.00 iters/op\t     26590 stress\t      30 B/op\t       0 allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 132950026,
            "unit": "ns/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 63,
            "unit": "iters/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 26590,
            "unit": "stress",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 30,
            "unit": "B/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1661436715,
            "unit": "ns/op\t        76.00 iters/op\t    243237 stress\t     224 B/op\t       2 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1661436715,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 76,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 243237,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 224,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 2,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 18825003748,
            "unit": "ns/op\t        82.00 iters/op\t   2522825 stress\t     560 B/op\t       5 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 18825003748,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 82,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2522825,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 560,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 5,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 22976959,
            "unit": "ns/op\t      15 B/op\t       0 allocs/op",
            "extra": "50 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 22976959,
            "unit": "ns/op",
            "extra": "50 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 15,
            "unit": "B/op",
            "extra": "50 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "50 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 2966769438,
            "unit": "ns/op\t     896 B/op\t       8 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 2966769438,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 896,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 8,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 20110,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "55425 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 20110,
            "unit": "ns/op",
            "extra": "55425 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "55425 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "55425 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "7130bda9826a555ef805693aaacd55fb8d13b66b",
          "message": "grid: add `Z` coordinate to `MortonKey`",
          "timestamp": "2026-11-28T21:45:38+03:00",
          "tree_id": "9f10e41049edd2df5a62ca658b73916158dd5162",
          "url": "https://github.com/arrangio/core/commit/7130bda9826a555ef805693aaacd55fb8d13b66b"
        },
        "date": 1795891765372,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 27.48,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "43664443 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 27.48,
            "unit": "ns/op",
            "extra": "43664443 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "43664443 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "43664443 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2596,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "466514 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2596,
            "unit": "ns/op",
            "extra": "466514 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "466514 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "466514 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 334.4,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3571716 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 334.4,
            "unit": "ns/op",
            "extra": "3571716 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3571716 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3571716 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1272,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "955821 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1272,
            "unit": "ns/op",
            "extra": "955821 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "955821 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "955821 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1250,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "955516 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1250,
            "unit": "ns/op",
            "extra": "955516 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "955516 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "955516 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 25.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "46857663 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 25.6,
            "unit": "ns/op",
            "extra": "46857663 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "46857663 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "46857663 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 125750576,
            "unit": "ns/op\t        70.00 iters/op\t     25045 stress\t     667 B/op\t       1 allocs/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 125750576,
            "unit": "ns/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 70,
            "unit": "iters/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 25045,
            "unit": "stress",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 667,
            "unit": "B/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 1,
            "unit": "allocs/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1634394072,
            "unit": "ns/op\t        76.00 iters/op\t    258669 stress\t     560 B/op\t       5 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1634394072,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 76,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 258669,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 560,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 5,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 18071419605,
            "unit": "ns/op\t        82.00 iters/op\t   2531768 stress\t     448 B/op\t       4 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 18071419605,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 82,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2531768,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 448,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 4,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 22282718,
            "unit": "ns/op\t      12 B/op\t       0 allocs/op",
            "extra": "54 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 22282718,
            "unit": "ns/op",
            "extra": "54 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 12,
            "unit": "B/op",
            "extra": "54 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "54 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 2772297303,
            "unit": "ns/op\t     784 B/op\t       7 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 2772297303,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 784,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 21801,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "55113 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 21801,
            "unit": "ns/op",
            "extra": "55113 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "55113 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "55113 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "b425e66a1d11e6bf68f147f06b8e16a265c2e367",
          "message": "perf(`collision`): pick between intersection volume or `ForEachPoint` based on smaller count\n\n- add `VoxelShape.PointCount()`",
          "timestamp": "2026-12-02T19:09:09+03:00",
          "tree_id": "8f4686186466a093d5f3d3e1011e33f378678948",
          "url": "https://github.com/arrangio/core/commit/b425e66a1d11e6bf68f147f06b8e16a265c2e367"
        },
        "date": 1796228467157,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 23.93,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "50171451 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 23.93,
            "unit": "ns/op",
            "extra": "50171451 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "50171451 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "50171451 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2528,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "471597 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2528,
            "unit": "ns/op",
            "extra": "471597 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "471597 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "471597 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 306.8,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3909020 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 306.8,
            "unit": "ns/op",
            "extra": "3909020 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3909020 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3909020 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1143,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1143,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1138,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1138,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 23.04,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "50956088 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 23.04,
            "unit": "ns/op",
            "extra": "50956088 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "50956088 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "50956088 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 115057076,
            "unit": "ns/op\t        63.00 iters/op\t     20869 stress\t      51 B/op\t       0 allocs/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 115057076,
            "unit": "ns/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 63,
            "unit": "iters/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 20869,
            "unit": "stress",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 51,
            "unit": "B/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1452345488,
            "unit": "ns/op\t        70.00 iters/op\t    225131 stress\t     448 B/op\t       4 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1452345488,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 70,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 225131,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 448,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 4,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 16860702826,
            "unit": "ns/op\t        80.00 iters/op\t   2263351 stress\t     336 B/op\t       3 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 16860702826,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 80,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2263351,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 336,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 3,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 22852720,
            "unit": "ns/op\t       8 B/op\t       0 allocs/op",
            "extra": "52 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 22852720,
            "unit": "ns/op",
            "extra": "52 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 8,
            "unit": "B/op",
            "extra": "52 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "52 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 2647923527,
            "unit": "ns/op\t     896 B/op\t       8 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 2647923527,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 896,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 8,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 21615,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "54992 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 21615,
            "unit": "ns/op",
            "extra": "54992 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "54992 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "54992 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "1546cf618de6c48eb8f5af306dbfe7819f5020f1",
          "message": "security: safe `uint8` conversion in `Nth`",
          "timestamp": "2026-12-04T15:17:44+03:00",
          "tree_id": "bd85968c4fb4a79b8d62011a4fa2a50d66dfc85f",
          "url": "https://github.com/arrangio/core/commit/1546cf618de6c48eb8f5af306dbfe7819f5020f1"
        },
        "date": 1796386884153,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 48.39,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "24866895 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 48.39,
            "unit": "ns/op",
            "extra": "24866895 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "24866895 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "24866895 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 3607,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "330084 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 3607,
            "unit": "ns/op",
            "extra": "330084 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "330084 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "330084 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 461.2,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2624641 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 461.2,
            "unit": "ns/op",
            "extra": "2624641 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2624641 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2624641 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 2245,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "526732 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 2245,
            "unit": "ns/op",
            "extra": "526732 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "526732 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "526732 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 2030,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "570632 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 2030,
            "unit": "ns/op",
            "extra": "570632 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "570632 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "570632 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 42.44,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "28825852 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 42.44,
            "unit": "ns/op",
            "extra": "28825852 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "28825852 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "28825852 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 180453141,
            "unit": "ns/op\t        65.00 iters/op\t     21139 stress\t      40 B/op\t       0 allocs/op",
            "extra": "6 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 180453141,
            "unit": "ns/op",
            "extra": "6 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 65,
            "unit": "iters/op",
            "extra": "6 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 21139,
            "unit": "stress",
            "extra": "6 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 40,
            "unit": "B/op",
            "extra": "6 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "6 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 2253588230,
            "unit": "ns/op\t        72.00 iters/op\t    220309 stress\t     352 B/op\t       4 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 2253588230,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 72,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 220309,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 352,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 4,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 25965700573,
            "unit": "ns/op\t        80.00 iters/op\t   2253751 stress\t     672 B/op\t       6 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 25965700573,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 80,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2253751,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 672,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 33907599,
            "unit": "ns/op\t      29 B/op\t       0 allocs/op",
            "extra": "34 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 33907599,
            "unit": "ns/op",
            "extra": "34 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 29,
            "unit": "B/op",
            "extra": "34 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "34 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 3907339595,
            "unit": "ns/op\t    1008 B/op\t       9 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 3907339595,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 1008,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 9,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 28747,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "41713 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 28747,
            "unit": "ns/op",
            "extra": "41713 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "41713 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "41713 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "207203c5d864aa668d99e06b5ff18c664373a8ec",
          "message": "feat(director): add transactional `MoveOp` and `Score` evaluation\n\n- introduce `Pose`, `Edit`, `MoveKind`, and `MoveOp` (single and\ntwo-entity swap) with transactional `ApplyMove`/`RevertMove` so `ScoreDirector`\nevaluates any operator without heap allocations",
          "timestamp": "2026-12-05T18:40:51+03:00",
          "tree_id": "658f6f1265c9602c37e42afeb949c65796994d56",
          "url": "https://github.com/arrangio/core/commit/207203c5d864aa668d99e06b5ff18c664373a8ec"
        },
        "date": 1796555294321,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 40.21,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "28770870 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 40.21,
            "unit": "ns/op",
            "extra": "28770870 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "28770870 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "28770870 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 3887,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "310819 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 3887,
            "unit": "ns/op",
            "extra": "310819 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "310819 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "310819 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 452,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2696271 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 452,
            "unit": "ns/op",
            "extra": "2696271 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2696271 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2696271 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1917,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "621039 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1917,
            "unit": "ns/op",
            "extra": "621039 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "621039 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "621039 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1944,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "621846 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1944,
            "unit": "ns/op",
            "extra": "621846 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "621846 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "621846 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 38.54,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "30888535 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 38.54,
            "unit": "ns/op",
            "extra": "30888535 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "30888535 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "30888535 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 165377927,
            "unit": "ns/op\t        63.00 iters/op\t     23121 stress\t       0 B/op\t       0 allocs/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 165377927,
            "unit": "ns/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 63,
            "unit": "iters/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 23121,
            "unit": "stress",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 2073679862,
            "unit": "ns/op\t        73.00 iters/op\t    220137 stress\t       0 B/op\t       0 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 2073679862,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 73,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 220137,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 24722176434,
            "unit": "ns/op\t        81.00 iters/op\t   2235082 stress\t    1232 B/op\t      11 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 24722176434,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 81,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2235082,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 1232,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 11,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 30517100,
            "unit": "ns/op\t       8 B/op\t       0 allocs/op",
            "extra": "39 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 30517100,
            "unit": "ns/op",
            "extra": "39 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 8,
            "unit": "B/op",
            "extra": "39 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "39 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 3509685651,
            "unit": "ns/op\t     448 B/op\t       4 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 3509685651,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 448,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 4,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 29071,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "41277 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 29071,
            "unit": "ns/op",
            "extra": "41277 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "41277 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "41277 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "9fc0d5a85ca5f5e82ef498f1306137d6cc6940c4",
          "message": "test(director): extract `NewTestRig` helper and add `BenchmarkApplyMove`\n\n- add BenchmarkApplyMove\nfor `SingleShift` and `SwapOp`",
          "timestamp": "2026-12-06T21:22:23+03:00",
          "tree_id": "11028aaa43ec1497ed4deec9660a5214b8a35ec3",
          "url": "https://github.com/arrangio/core/commit/9fc0d5a85ca5f5e82ef498f1306137d6cc6940c4"
        },
        "date": 1796581533102,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 1698,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "707092 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1698,
            "unit": "ns/op",
            "extra": "707092 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "707092 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "707092 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1312,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "915308 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1312,
            "unit": "ns/op",
            "extra": "915308 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "915308 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "915308 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 37.19,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "31987447 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 37.19,
            "unit": "ns/op",
            "extra": "31987447 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "31987447 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "31987447 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2754,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "435378 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2754,
            "unit": "ns/op",
            "extra": "435378 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "435378 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "435378 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 355.8,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3367999 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 355.8,
            "unit": "ns/op",
            "extra": "3367999 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3367999 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3367999 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1563,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "777860 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1563,
            "unit": "ns/op",
            "extra": "777860 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "777860 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "777860 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1546,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "773618 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1546,
            "unit": "ns/op",
            "extra": "773618 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "773618 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "773618 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 31.79,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "37473625 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 31.79,
            "unit": "ns/op",
            "extra": "37473625 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "37473625 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "37473625 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 132869966,
            "unit": "ns/op\t        60.00 iters/op\t     22063 stress\t     102 B/op\t       0 allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 132869966,
            "unit": "ns/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 60,
            "unit": "iters/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 22063,
            "unit": "stress",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 102,
            "unit": "B/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1670385392,
            "unit": "ns/op\t        74.00 iters/op\t    222026 stress\t     336 B/op\t       3 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1670385392,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 74,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 222026,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 336,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 3,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 19345805184,
            "unit": "ns/op\t        80.00 iters/op\t   2264067 stress\t     896 B/op\t       8 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 19345805184,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 80,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2264067,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 896,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 8,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 24767658,
            "unit": "ns/op\t       9 B/op\t       0 allocs/op",
            "extra": "48 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 24767658,
            "unit": "ns/op",
            "extra": "48 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 9,
            "unit": "B/op",
            "extra": "48 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "48 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 2970879145,
            "unit": "ns/op\t     896 B/op\t       8 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 2970879145,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 896,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 8,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 24100,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "49760 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 24100,
            "unit": "ns/op",
            "extra": "49760 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "49760 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "49760 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "ece7e4191acaa1f8e3bd3e6ce96a54d1b085a881",
          "message": "perf(solver): precompute ForceRule slice in NewForceSolver\n\n- fixing a benchmark regression",
          "timestamp": "2026-12-06T21:34:14+03:00",
          "tree_id": "2d762781dcd6f2c6bc3d6da6e8165e7ff176c046",
          "url": "https://github.com/arrangio/core/commit/ece7e4191acaa1f8e3bd3e6ce96a54d1b085a881"
        },
        "date": 1796582245584,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 1685,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "694974 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1685,
            "unit": "ns/op",
            "extra": "694974 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "694974 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "694974 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1322,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "918103 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1322,
            "unit": "ns/op",
            "extra": "918103 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "918103 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "918103 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 37.18,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "32399406 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 37.18,
            "unit": "ns/op",
            "extra": "32399406 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "32399406 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "32399406 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2959,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "405764 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2959,
            "unit": "ns/op",
            "extra": "405764 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "405764 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "405764 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 355.8,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3369200 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 355.8,
            "unit": "ns/op",
            "extra": "3369200 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3369200 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3369200 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1547,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "773326 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1547,
            "unit": "ns/op",
            "extra": "773326 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "773326 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "773326 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1547,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "770680 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1547,
            "unit": "ns/op",
            "extra": "770680 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "770680 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "770680 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 31.85,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "36963422 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 31.85,
            "unit": "ns/op",
            "extra": "36963422 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "36963422 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "36963422 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 143363950,
            "unit": "ns/op\t        66.00 iters/op\t     20583 stress\t      42 B/op\t       0 allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 143363950,
            "unit": "ns/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 66,
            "unit": "iters/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 20583,
            "unit": "stress",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 42,
            "unit": "B/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1650964954,
            "unit": "ns/op\t        72.00 iters/op\t    216092 stress\t       0 B/op\t       0 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1650964954,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 72,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 216092,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 19660212131,
            "unit": "ns/op\t        81.00 iters/op\t   2255671 stress\t     560 B/op\t       5 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 19660212131,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 81,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2255671,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 560,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 5,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 24967588,
            "unit": "ns/op\t      18 B/op\t       0 allocs/op",
            "extra": "48 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 24967588,
            "unit": "ns/op",
            "extra": "48 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 18,
            "unit": "B/op",
            "extra": "48 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "48 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 2990585044,
            "unit": "ns/op\t     896 B/op\t       8 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 2990585044,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 896,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 8,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 23737,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "50470 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 23737,
            "unit": "ns/op",
            "extra": "50470 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "50470 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "50470 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "abde08aa1a2ceac283d0d050b93124a45f36e7e3",
          "message": "fix(solver): wait for running `Solve` before closing `ForceSolver`\n\n- add `solveWg` so `Close` waits for an active `Solve` before stopping workers\n- skip nil entities when refreshing bounds and anchors in `Solve`",
          "timestamp": "2026-12-09T13:22:57+03:00",
          "tree_id": "1faeb6c1fc00e73704d9f9377504e42e55fe82ce",
          "url": "https://github.com/arrangio/core/commit/abde08aa1a2ceac283d0d050b93124a45f36e7e3"
        },
        "date": 1796917019847,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 1621,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "700978 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1621,
            "unit": "ns/op",
            "extra": "700978 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "700978 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "700978 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1285,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "921110 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1285,
            "unit": "ns/op",
            "extra": "921110 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "921110 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "921110 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 37,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "32328202 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 37,
            "unit": "ns/op",
            "extra": "32328202 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "32328202 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "32328202 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2766,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "435240 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2766,
            "unit": "ns/op",
            "extra": "435240 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "435240 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "435240 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 355.5,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3371378 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 355.5,
            "unit": "ns/op",
            "extra": "3371378 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3371378 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3371378 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1610,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "760498 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1610,
            "unit": "ns/op",
            "extra": "760498 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "760498 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "760498 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1615,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "744559 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1615,
            "unit": "ns/op",
            "extra": "744559 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "744559 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "744559 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 32.14,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "36907690 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 32.14,
            "unit": "ns/op",
            "extra": "36907690 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "36907690 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "36907690 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 136986854,
            "unit": "ns/op\t        66.00 iters/op\t     24611 stress\t       0 B/op\t       0 allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 136986854,
            "unit": "ns/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 66,
            "unit": "iters/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 24611,
            "unit": "stress",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1706005462,
            "unit": "ns/op\t        72.00 iters/op\t    237641 stress\t     448 B/op\t       4 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1706005462,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 72,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 237641,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 448,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 4,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 21532163282,
            "unit": "ns/op\t        87.00 iters/op\t   2337634 stress\t     560 B/op\t       5 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 21532163282,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 87,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2337634,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 560,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 5,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 26080114,
            "unit": "ns/op\t      17 B/op\t       0 allocs/op",
            "extra": "44 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 26080114,
            "unit": "ns/op",
            "extra": "44 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 17,
            "unit": "B/op",
            "extra": "44 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "44 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 3084413906,
            "unit": "ns/op\t     672 B/op\t       6 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 3084413906,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 672,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 6,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 23820,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "49476 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 23820,
            "unit": "ns/op",
            "extra": "49476 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "49476 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "49476 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "afce867ed03dcad68deba7d26adf7aabfd088a1b",
          "message": "chore: annotate safe conversions for gosec",
          "timestamp": "2026-12-12T22:11:08+03:00",
          "tree_id": "db60e5bef54f3e626d9c0c918cef14d6377461e6",
          "url": "https://github.com/arrangio/core/commit/afce867ed03dcad68deba7d26adf7aabfd088a1b"
        },
        "date": 1797102897809,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 1905,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "606493 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1905,
            "unit": "ns/op",
            "extra": "606493 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "606493 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "606493 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1582,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "759276 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1582,
            "unit": "ns/op",
            "extra": "759276 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "759276 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "759276 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director)",
            "value": 265.8,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "4505443 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 265.8,
            "unit": "ns/op",
            "extra": "4505443 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "4505443 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "4505443 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director)",
            "value": 595.9,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2006344 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 595.9,
            "unit": "ns/op",
            "extra": "2006344 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2006344 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2006344 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 2052,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "572216 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 2052,
            "unit": "ns/op",
            "extra": "572216 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "572216 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "572216 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1890,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "631600 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1890,
            "unit": "ns/op",
            "extra": "631600 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "631600 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "631600 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 40.15,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "29794668 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 40.15,
            "unit": "ns/op",
            "extra": "29794668 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "29794668 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "29794668 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 3998,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "300001 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 3998,
            "unit": "ns/op",
            "extra": "300001 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "300001 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "300001 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 444.8,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2677778 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 444.8,
            "unit": "ns/op",
            "extra": "2677778 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2677778 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2677778 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1923,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "614859 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1923,
            "unit": "ns/op",
            "extra": "614859 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "614859 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "614859 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1993,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "618097 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1993,
            "unit": "ns/op",
            "extra": "618097 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "618097 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "618097 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 39.14,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "26829940 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 39.14,
            "unit": "ns/op",
            "extra": "26829940 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "26829940 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "26829940 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 183563951,
            "unit": "ns/op\t        63.00 iters/op\t     21750 stress\t      16 B/op\t       0 allocs/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 183563951,
            "unit": "ns/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 63,
            "unit": "iters/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 21750,
            "unit": "stress",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 16,
            "unit": "B/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "7 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 2240123750,
            "unit": "ns/op\t        76.00 iters/op\t    234765 stress\t     112 B/op\t       1 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 2240123750,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 76,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 234765,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 112,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 1,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 25951623971,
            "unit": "ns/op\t        83.00 iters/op\t   2328369 stress\t     784 B/op\t       7 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 25951623971,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 83,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2328369,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 784,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 32474034,
            "unit": "ns/op\t      21 B/op\t       0 allocs/op",
            "extra": "37 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 32474034,
            "unit": "ns/op",
            "extra": "37 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 21,
            "unit": "B/op",
            "extra": "37 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "37 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 3649310654,
            "unit": "ns/op\t     224 B/op\t       2 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 3649310654,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 224,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 2,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 27450,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "43514 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 27450,
            "unit": "ns/op",
            "extra": "43514 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "43514 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "43514 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "7ed2b79794dd732464fe1f862fa6a36ccf14701b",
          "message": "test(geometry, director): add `NavGridMetric` tests, `ScoreDirector` integration and benchmarks",
          "timestamp": "2026-12-13T11:48:00+03:00",
          "tree_id": "c326b207d5e9b3f767c2bfbdce1e9d04d86cd590",
          "url": "https://github.com/arrangio/core/commit/7ed2b79794dd732464fe1f862fa6a36ccf14701b"
        },
        "date": 1797154290833,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 1302,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "908190 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1302,
            "unit": "ns/op",
            "extra": "908190 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "908190 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "908190 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1046,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1046,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director)",
            "value": 140.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "8555004 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 140.6,
            "unit": "ns/op",
            "extra": "8555004 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "8555004 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "8555004 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director)",
            "value": 348.1,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3432542 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 348.1,
            "unit": "ns/op",
            "extra": "3432542 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3432542 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3432542 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1403,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "735866 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1403,
            "unit": "ns/op",
            "extra": "735866 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "735866 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "735866 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1263,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "948234 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1263,
            "unit": "ns/op",
            "extra": "948234 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "948234 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "948234 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director)",
            "value": 179.7,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "6669802 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 179.7,
            "unit": "ns/op",
            "extra": "6669802 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "6669802 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "6669802 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director)",
            "value": 419.9,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2856297 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 419.9,
            "unit": "ns/op",
            "extra": "2856297 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2856297 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2856297 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 24.36,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "49249770 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 24.36,
            "unit": "ns/op",
            "extra": "49249770 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "49249770 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "49249770 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2471,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "478906 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2471,
            "unit": "ns/op",
            "extra": "478906 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "478906 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "478906 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 320.7,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3761071 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 320.7,
            "unit": "ns/op",
            "extra": "3761071 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3761071 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3761071 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1205,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1205,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1165,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1165,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 23.51,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "50471540 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 23.51,
            "unit": "ns/op",
            "extra": "50471540 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "50471540 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "50471540 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 119723943,
            "unit": "ns/op\t        67.00 iters/op\t     23197 stress\t     591 B/op\t       0 allocs/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 119723943,
            "unit": "ns/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 67,
            "unit": "iters/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 23197,
            "unit": "stress",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 591,
            "unit": "B/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "9 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1564347108,
            "unit": "ns/op\t        74.00 iters/op\t    228174 stress\t     448 B/op\t       4 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1564347108,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 74,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 228174,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 448,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 4,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 18385762207,
            "unit": "ns/op\t        82.00 iters/op\t   2347974 stress\t     224 B/op\t       2 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 18385762207,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 82,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2347974,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 224,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 2,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 22954998,
            "unit": "ns/op\t      10 B/op\t       0 allocs/op",
            "extra": "52 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 22954998,
            "unit": "ns/op",
            "extra": "52 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 10,
            "unit": "B/op",
            "extra": "52 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "52 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 2717872524,
            "unit": "ns/op\t     784 B/op\t       7 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 2717872524,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 784,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 20169,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "59204 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 20169,
            "unit": "ns/op",
            "extra": "59204 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "59204 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "59204 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "c643e7ad81083fb4e2e6b5ef7eff27225f9eb44b",
          "message": "test(director): add aggregate unit, zero-alloc and 100k fuzz tests",
          "timestamp": "2026-12-16T20:53:51+03:00",
          "tree_id": "ee84fd51bbcd6dd0b49f7627078669b3c74af78e",
          "url": "https://github.com/arrangio/core/commit/c643e7ad81083fb4e2e6b5ef7eff27225f9eb44b"
        },
        "date": 1797443944005,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 1646,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "726984 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1646,
            "unit": "ns/op",
            "extra": "726984 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "726984 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "726984 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1313,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "914227 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1313,
            "unit": "ns/op",
            "extra": "914227 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "914227 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "914227 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director)",
            "value": 241.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "4948341 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 241.6,
            "unit": "ns/op",
            "extra": "4948341 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "4948341 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "4948341 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director)",
            "value": 516.2,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2332606 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 516.2,
            "unit": "ns/op",
            "extra": "2332606 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2332606 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2332606 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1830,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "591937 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1830,
            "unit": "ns/op",
            "extra": "591937 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "591937 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "591937 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1590,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "753489 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1590,
            "unit": "ns/op",
            "extra": "753489 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "753489 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "753489 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director)",
            "value": 267.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "4458429 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 267.6,
            "unit": "ns/op",
            "extra": "4458429 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "4458429 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "4458429 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director)",
            "value": 591.9,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2010165 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 591.9,
            "unit": "ns/op",
            "extra": "2010165 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2010165 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2010165 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 37.24,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "32251724 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 37.24,
            "unit": "ns/op",
            "extra": "32251724 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "32251724 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "32251724 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2820,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "423974 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2820,
            "unit": "ns/op",
            "extra": "423974 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "423974 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "423974 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 364.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3296878 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 364.6,
            "unit": "ns/op",
            "extra": "3296878 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3296878 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3296878 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1590,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "751960 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1590,
            "unit": "ns/op",
            "extra": "751960 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "751960 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "751960 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1613,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "743317 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1613,
            "unit": "ns/op",
            "extra": "743317 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "743317 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "743317 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 31.8,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "37152189 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 31.8,
            "unit": "ns/op",
            "extra": "37152189 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "37152189 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "37152189 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver)",
            "value": 147438444,
            "unit": "ns/op\t        66.00 iters/op\t     24776 stress\t      28 B/op\t       0 allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - ns/op",
            "value": 147438444,
            "unit": "ns/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - iters/op",
            "value": 66,
            "unit": "iters/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - stress",
            "value": 24776,
            "unit": "stress",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - B/op",
            "value": 28,
            "unit": "B/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_1K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "8 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver)",
            "value": 1871932872,
            "unit": "ns/op\t        79.00 iters/op\t    226296 stress\t     112 B/op\t       1 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 1871932872,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - iters/op",
            "value": 79,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - stress",
            "value": 226296,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - B/op",
            "value": 112,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 1,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver)",
            "value": 20620542538,
            "unit": "ns/op\t        84.00 iters/op\t   2343277 stress\t     784 B/op\t       7 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - ns/op",
            "value": 20620542538,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - iters/op",
            "value": 84,
            "unit": "iters/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - stress",
            "value": 2343277,
            "unit": "stress",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - B/op",
            "value": 784,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_100K (github.com/arrangio/core/solver) - allocs/op",
            "value": 7,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver)",
            "value": 26091265,
            "unit": "ns/op\t      12 B/op\t       0 allocs/op",
            "extra": "46 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - ns/op",
            "value": 26091265,
            "unit": "ns/op",
            "extra": "46 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - B/op",
            "value": 12,
            "unit": "B/op",
            "extra": "46 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_10K (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "46 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver)",
            "value": 3037309379,
            "unit": "ns/op\t    1008 B/op\t       9 allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - ns/op",
            "value": 3037309379,
            "unit": "ns/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - B/op",
            "value": 1008,
            "unit": "B/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_Step_1M (github.com/arrangio/core/solver) - allocs/op",
            "value": 9,
            "unit": "allocs/op",
            "extra": "1 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver)",
            "value": 21978,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "54474 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - ns/op",
            "value": 21978,
            "unit": "ns/op",
            "extra": "54474 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "54474 times\n4 procs"
          },
          {
            "name": "BenchmarkForceSolver_ZeroAllocs (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "54474 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "e699e3eb9ee8a4a00cd32e973b3fb5a803934bd4",
          "message": "chore: annotate sage int32 conversion for gosec",
          "timestamp": "2026-12-26T19:29:28+03:00",
          "tree_id": "570e239b57584fba7138c1ff322221eeef017825",
          "url": "https://github.com/arrangio/core/commit/e699e3eb9ee8a4a00cd32e973b3fb5a803934bd4"
        },
        "date": 1798302897359,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 1307,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "908276 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1307,
            "unit": "ns/op",
            "extra": "908276 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "908276 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "908276 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1144,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1144,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director)",
            "value": 129.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "9244555 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 129.6,
            "unit": "ns/op",
            "extra": "9244555 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "9244555 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "9244555 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director)",
            "value": 319.1,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3759738 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 319.1,
            "unit": "ns/op",
            "extra": "3759738 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3759738 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3759738 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1452,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "829040 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1452,
            "unit": "ns/op",
            "extra": "829040 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "829040 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "829040 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1337,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "886927 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1337,
            "unit": "ns/op",
            "extra": "886927 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "886927 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "886927 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director)",
            "value": 166.3,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "7207587 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 166.3,
            "unit": "ns/op",
            "extra": "7207587 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "7207587 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "7207587 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director)",
            "value": 394.1,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3060390 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 394.1,
            "unit": "ns/op",
            "extra": "3060390 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3060390 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3060390 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director)",
            "value": 1665,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "693375 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1665,
            "unit": "ns/op",
            "extra": "693375 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "693375 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "693375 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director)",
            "value": 1577,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "755390 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1577,
            "unit": "ns/op",
            "extra": "755390 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "755390 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "755390 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 24.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "48909289 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 24.6,
            "unit": "ns/op",
            "extra": "48909289 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "48909289 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "48909289 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2324,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "517248 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2324,
            "unit": "ns/op",
            "extra": "517248 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "517248 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "517248 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 388.1,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3095295 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 388.1,
            "unit": "ns/op",
            "extra": "3095295 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3095295 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3095295 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1184,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1184,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1188,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1188,
            "unit": "ns/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1000000 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 33.61,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "35363427 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 33.61,
            "unit": "ns/op",
            "extra": "35363427 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "35363427 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "35363427 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver)",
            "value": 7445,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "494078 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 7445,
            "unit": "ns/op",
            "extra": "494078 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "494078 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "494078 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver)",
            "value": 366.8,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3294592 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 366.8,
            "unit": "ns/op",
            "extra": "3294592 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3294592 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3294592 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "d1dbef5561b705808028d2b5e903b911bed59c6d",
          "message": "test(rules): add tests for containment, clearance, separation, collision, zones  and aggregates",
          "timestamp": "2026-12-27T11:58:42+03:00",
          "tree_id": "23bdffc49231a5781633d46443c0cbee5ed5c69a",
          "url": "https://github.com/arrangio/core/commit/d1dbef5561b705808028d2b5e903b911bed59c6d"
        },
        "date": 1798378196785,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 1852,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "636060 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1852,
            "unit": "ns/op",
            "extra": "636060 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "636060 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "636060 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1534,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "743013 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1534,
            "unit": "ns/op",
            "extra": "743013 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "743013 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "743013 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director)",
            "value": 163,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "7409872 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 163,
            "unit": "ns/op",
            "extra": "7409872 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "7409872 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "7409872 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director)",
            "value": 401.5,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2997410 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 401.5,
            "unit": "ns/op",
            "extra": "2997410 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2997410 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2997410 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1947,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "567835 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1947,
            "unit": "ns/op",
            "extra": "567835 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "567835 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "567835 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1791,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "668918 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1791,
            "unit": "ns/op",
            "extra": "668918 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "668918 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "668918 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director)",
            "value": 217.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "5476005 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 217.6,
            "unit": "ns/op",
            "extra": "5476005 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "5476005 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "5476005 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director)",
            "value": 501.7,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2408527 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 501.7,
            "unit": "ns/op",
            "extra": "2408527 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2408527 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2408527 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director)",
            "value": 2250,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "513896 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 2250,
            "unit": "ns/op",
            "extra": "513896 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "513896 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "513896 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director)",
            "value": 2084,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "581361 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 2084,
            "unit": "ns/op",
            "extra": "581361 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "581361 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "581361 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 28.7,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "41850850 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 28.7,
            "unit": "ns/op",
            "extra": "41850850 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "41850850 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "41850850 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2791,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "394707 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2791,
            "unit": "ns/op",
            "extra": "394707 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "394707 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "394707 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 459.5,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2585307 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 459.5,
            "unit": "ns/op",
            "extra": "2585307 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2585307 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2585307 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1460,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "837952 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1460,
            "unit": "ns/op",
            "extra": "837952 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "837952 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "837952 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1464,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "794440 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1464,
            "unit": "ns/op",
            "extra": "794440 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "794440 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "794440 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 47.7,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "24980124 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 47.7,
            "unit": "ns/op",
            "extra": "24980124 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "24980124 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "24980124 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver)",
            "value": 9419,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "387694 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 9419,
            "unit": "ns/op",
            "extra": "387694 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "387694 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "387694 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver)",
            "value": 474.4,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2533423 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 474.4,
            "unit": "ns/op",
            "extra": "2533423 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2533423 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2533423 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "cfe383def627265d4b9c6b0840a9f9573b7d4668",
          "message": "add README on russian and english, scripts to reproduce benchmarks results",
          "timestamp": "2026-12-27T18:08:06+03:00",
          "tree_id": "13e998a21dbf73ff66fc3b33b5e7b639a41afdc6",
          "url": "https://github.com/arrangio/core/commit/cfe383def627265d4b9c6b0840a9f9573b7d4668"
        },
        "date": 1798384394827,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 2155,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "565162 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 2155,
            "unit": "ns/op",
            "extra": "565162 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "565162 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "565162 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1879,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "653686 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1879,
            "unit": "ns/op",
            "extra": "653686 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "653686 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "653686 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director)",
            "value": 248.9,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "4830943 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 248.9,
            "unit": "ns/op",
            "extra": "4830943 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "4830943 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "4830943 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director)",
            "value": 574.5,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2078557 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 574.5,
            "unit": "ns/op",
            "extra": "2078557 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2078557 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2078557 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 2302,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "523287 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 2302,
            "unit": "ns/op",
            "extra": "523287 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "523287 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "523287 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 2253,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "559042 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 2253,
            "unit": "ns/op",
            "extra": "559042 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "559042 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "559042 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director)",
            "value": 291.5,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "4033369 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 291.5,
            "unit": "ns/op",
            "extra": "4033369 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "4033369 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "4033369 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director)",
            "value": 679.3,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1763002 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 679.3,
            "unit": "ns/op",
            "extra": "1763002 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1763002 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1763002 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director)",
            "value": 2661,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "433497 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 2661,
            "unit": "ns/op",
            "extra": "433497 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "433497 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "433497 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director)",
            "value": 2619,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "456740 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 2619,
            "unit": "ns/op",
            "extra": "456740 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "456740 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "456740 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 40.63,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "28961101 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 40.63,
            "unit": "ns/op",
            "extra": "28961101 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "28961101 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "28961101 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 4002,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "301396 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 4002,
            "unit": "ns/op",
            "extra": "301396 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "301396 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "301396 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 568.7,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2108738 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 568.7,
            "unit": "ns/op",
            "extra": "2108738 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2108738 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2108738 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 2139,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "559720 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 2139,
            "unit": "ns/op",
            "extra": "559720 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "559720 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "559720 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 2005,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "599797 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 2005,
            "unit": "ns/op",
            "extra": "599797 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "599797 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "599797 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 54.56,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "21670860 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 54.56,
            "unit": "ns/op",
            "extra": "21670860 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "21670860 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "21670860 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver)",
            "value": 9763,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "354273 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 9763,
            "unit": "ns/op",
            "extra": "354273 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "354273 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "354273 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver)",
            "value": 639.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1871994 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 639.6,
            "unit": "ns/op",
            "extra": "1871994 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1871994 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1871994 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "e4ba4c3143d6b6f933f0e1d6eef02b83fdd1b929",
          "message": "chore: annotate safe uint64 conversion for gosec",
          "timestamp": "2026-12-28T10:46:26+03:00",
          "tree_id": "28a028a5bdbacc5a0982d5ca4c36fba719d2a223",
          "url": "https://github.com/arrangio/core/commit/e4ba4c3143d6b6f933f0e1d6eef02b83fdd1b929"
        },
        "date": 1798444208364,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 1967,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "567214 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1967,
            "unit": "ns/op",
            "extra": "567214 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "567214 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "567214 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1677,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "701511 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1677,
            "unit": "ns/op",
            "extra": "701511 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "701511 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "701511 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director)",
            "value": 187.5,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "6465961 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 187.5,
            "unit": "ns/op",
            "extra": "6465961 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "6465961 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "6465961 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director)",
            "value": 455.9,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2630508 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 455.9,
            "unit": "ns/op",
            "extra": "2630508 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2630508 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2630508 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 2104,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "493952 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 2104,
            "unit": "ns/op",
            "extra": "493952 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "493952 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "493952 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1930,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "615255 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1930,
            "unit": "ns/op",
            "extra": "615255 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "615255 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "615255 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director)",
            "value": 235,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "5103454 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 235,
            "unit": "ns/op",
            "extra": "5103454 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "5103454 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "5103454 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director)",
            "value": 554.5,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2164562 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 554.5,
            "unit": "ns/op",
            "extra": "2164562 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2164562 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2164562 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director)",
            "value": 2434,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "427114 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 2434,
            "unit": "ns/op",
            "extra": "427114 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "427114 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "427114 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director)",
            "value": 2294,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "520048 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 2294,
            "unit": "ns/op",
            "extra": "520048 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "520048 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "520048 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 31.87,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "37237828 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 31.87,
            "unit": "ns/op",
            "extra": "37237828 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "37237828 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "37237828 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 3095,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "387098 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 3095,
            "unit": "ns/op",
            "extra": "387098 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "387098 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "387098 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 515.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2329348 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 515.6,
            "unit": "ns/op",
            "extra": "2329348 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2329348 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2329348 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1625,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "728943 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1625,
            "unit": "ns/op",
            "extra": "728943 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "728943 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "728943 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1638,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "738014 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1638,
            "unit": "ns/op",
            "extra": "738014 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "738014 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "738014 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 52.57,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "22663564 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 52.57,
            "unit": "ns/op",
            "extra": "22663564 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "22663564 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "22663564 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver)",
            "value": 9229,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "342134 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 9229,
            "unit": "ns/op",
            "extra": "342134 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "342134 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "342134 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver)",
            "value": 518.1,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2213317 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 518.1,
            "unit": "ns/op",
            "extra": "2213317 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2213317 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2213317 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "fc7cb406e47f1a9ff13c637a076553584a9ccfb8",
          "message": "fix(solver): check for `cfg.TimeBudget < 0` and early exit if there are 0 entities on the scene\n\n- corresponding unit test",
          "timestamp": "2026-12-28T14:26:22+03:00",
          "tree_id": "268fa12b46df2886f20192ab9a295d3e2ebba5bf",
          "url": "https://github.com/arrangio/core/commit/fc7cb406e47f1a9ff13c637a076553584a9ccfb8"
        },
        "date": 1798458661464,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 2155,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "560818 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 2155,
            "unit": "ns/op",
            "extra": "560818 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "560818 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "560818 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1829,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "662136 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1829,
            "unit": "ns/op",
            "extra": "662136 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "662136 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "662136 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director)",
            "value": 245.9,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "4790814 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 245.9,
            "unit": "ns/op",
            "extra": "4790814 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "4790814 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "4790814 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director)",
            "value": 581.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2061832 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 581.6,
            "unit": "ns/op",
            "extra": "2061832 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2061832 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2061832 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 2318,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "476400 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 2318,
            "unit": "ns/op",
            "extra": "476400 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "476400 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "476400 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 2119,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "564427 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 2119,
            "unit": "ns/op",
            "extra": "564427 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "564427 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "564427 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director)",
            "value": 296.1,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "4068124 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 296.1,
            "unit": "ns/op",
            "extra": "4068124 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "4068124 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "4068124 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director)",
            "value": 690.9,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1723441 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 690.9,
            "unit": "ns/op",
            "extra": "1723441 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1723441 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1723441 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director)",
            "value": 2722,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "446508 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 2722,
            "unit": "ns/op",
            "extra": "446508 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "446508 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "446508 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director)",
            "value": 2547,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "395554 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 2547,
            "unit": "ns/op",
            "extra": "395554 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "395554 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "395554 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 40.39,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "29587477 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 40.39,
            "unit": "ns/op",
            "extra": "29587477 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "29587477 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "29587477 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 3867,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "315813 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 3867,
            "unit": "ns/op",
            "extra": "315813 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "315813 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "315813 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 579.5,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2033356 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 579.5,
            "unit": "ns/op",
            "extra": "2033356 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2033356 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2033356 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1977,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "609573 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1977,
            "unit": "ns/op",
            "extra": "609573 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "609573 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "609573 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 2141,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "559281 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 2141,
            "unit": "ns/op",
            "extra": "559281 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "559281 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "559281 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 55.09,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "21692550 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 55.09,
            "unit": "ns/op",
            "extra": "21692550 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "21692550 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "21692550 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver)",
            "value": 9890,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "363978 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 9890,
            "unit": "ns/op",
            "extra": "363978 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "363978 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "363978 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver)",
            "value": 629.8,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "1923601 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 629.8,
            "unit": "ns/op",
            "extra": "1923601 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "1923601 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "1923601 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "a2255091dc2cba371186472dde11103d4361c5be",
          "message": "refactor(solver): use-two-quantile Boltzmann temperature and lambda calibration\n\n- calibrate `tStart` and `tEnd` from median and 10-th percentile trial deltas\n- add hard-only fallbacks when soft deltas are zeros\n- scale `polishLambda` and initial adaptive lambda by `medSoft`/`medHard`\n- add `TestCalibrateParams`",
          "timestamp": "2026-12-30T22:23:51+03:00",
          "tree_id": "d9549b1cbc5b9c586c915ce1e9f96fa6255c7105",
          "url": "https://github.com/arrangio/core/commit/a2255091dc2cba371186472dde11103d4361c5be"
        },
        "date": 1798674308584,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 1693,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "690411 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1693,
            "unit": "ns/op",
            "extra": "690411 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "690411 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "690411 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1398,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "860934 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1398,
            "unit": "ns/op",
            "extra": "860934 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "860934 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "860934 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director)",
            "value": 245.1,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "4746969 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 245.1,
            "unit": "ns/op",
            "extra": "4746969 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "4746969 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "4746969 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director)",
            "value": 502.3,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2390848 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 502.3,
            "unit": "ns/op",
            "extra": "2390848 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2390848 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2390848 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1880,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "639414 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1880,
            "unit": "ns/op",
            "extra": "639414 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "639414 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "639414 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1667,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "705999 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1667,
            "unit": "ns/op",
            "extra": "705999 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "705999 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "705999 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director)",
            "value": 273.7,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "4386996 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 273.7,
            "unit": "ns/op",
            "extra": "4386996 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "4386996 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "4386996 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director)",
            "value": 596.9,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2040783 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 596.9,
            "unit": "ns/op",
            "extra": "2040783 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2040783 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2040783 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director)",
            "value": 2174,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "486112 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 2174,
            "unit": "ns/op",
            "extra": "486112 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "486112 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "486112 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director)",
            "value": 2033,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "598278 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 2033,
            "unit": "ns/op",
            "extra": "598278 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "598278 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "598278 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 34.27,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "34988160 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 34.27,
            "unit": "ns/op",
            "extra": "34988160 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "34988160 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "34988160 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2812,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "423412 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2812,
            "unit": "ns/op",
            "extra": "423412 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "423412 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "423412 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 509.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2349808 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 509.6,
            "unit": "ns/op",
            "extra": "2349808 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2349808 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2349808 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1607,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "744724 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1607,
            "unit": "ns/op",
            "extra": "744724 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "744724 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "744724 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1619,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "749910 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1619,
            "unit": "ns/op",
            "extra": "749910 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "749910 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "749910 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 24.74,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "48687632 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 24.74,
            "unit": "ns/op",
            "extra": "48687632 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "48687632 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "48687632 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver)",
            "value": 4580,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "473385 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 4580,
            "unit": "ns/op",
            "extra": "473385 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "473385 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "473385 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver)",
            "value": 529.4,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2252833 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 529.4,
            "unit": "ns/op",
            "extra": "2252833 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2252833 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2252833 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "committer": {
            "email": "d@dvprokofiev.ru",
            "name": "dvprokofiev",
            "username": "dvprokofiev"
          },
          "distinct": true,
          "id": "7eeb4e200afc6a5dad600f8fbc497cad4f71d526",
          "message": "refactor(solver): replace SA with LAHC and strategic oscillation",
          "timestamp": "2027-01-02T15:02:17+03:00",
          "tree_id": "97461ce18f2fd4ddc10be2e4ef2933a25cd82193",
          "url": "https://github.com/arrangio/core/commit/7eeb4e200afc6a5dad600f8fbc497cad4f71d526"
        },
        "date": 1798891585252,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director)",
            "value": 1541,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "697872 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1541,
            "unit": "ns/op",
            "extra": "697872 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "697872 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "697872 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director)",
            "value": 1294,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "927465 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1294,
            "unit": "ns/op",
            "extra": "927465 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "927465 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "927465 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director)",
            "value": 147.2,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "8114547 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 147.2,
            "unit": "ns/op",
            "extra": "8114547 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "8114547 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "8114547 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director)",
            "value": 350.1,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3470234 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - ns/op",
            "value": 350.1,
            "unit": "ns/op",
            "extra": "3470234 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3470234 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_CSROnly (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3470234 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1691,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "677931 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1691,
            "unit": "ns/op",
            "extra": "677931 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "677931 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "677931 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director)",
            "value": 1539,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "777568 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - ns/op",
            "value": 1539,
            "unit": "ns/op",
            "extra": "777568 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "777568 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_LocalAndCSR (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "777568 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director)",
            "value": 184.6,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "6369196 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 184.6,
            "unit": "ns/op",
            "extra": "6369196 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "6369196 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/SingleShift_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "6369196 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director)",
            "value": 424.9,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2820679 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - ns/op",
            "value": 424.9,
            "unit": "ns/op",
            "extra": "2820679 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2820679 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMove/Swap_NavGrid (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2820679 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director)",
            "value": 1803,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "599782 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - ns/op",
            "value": 1803,
            "unit": "ns/op",
            "extra": "599782 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "599782 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SingleShift (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "599782 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director)",
            "value": 1766,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "683931 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - ns/op",
            "value": 1766,
            "unit": "ns/op",
            "extra": "683931 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "683931 times\n4 procs"
          },
          {
            "name": "BenchmarkApplyMoveAllPlans/SwapOp (github.com/arrangio/core/director) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "683931 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid)",
            "value": 29.2,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "40898974 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - ns/op",
            "value": 29.2,
            "unit": "ns/op",
            "extra": "40898974 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "40898974 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "40898974 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid)",
            "value": 2444,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "488710 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - ns/op",
            "value": 2444,
            "unit": "ns/op",
            "extra": "488710 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "488710 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "488710 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid)",
            "value": 421.2,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "2837667 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - ns/op",
            "value": 421.2,
            "unit": "ns/op",
            "extra": "2837667 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "2837667 times\n4 procs"
          },
          {
            "name": "BenchmarkGridInsert_Giant (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "2837667 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid)",
            "value": 1255,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "952017 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1255,
            "unit": "ns/op",
            "extra": "952017 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "952017 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQuery_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "952017 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid)",
            "value": 1260,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "958410 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - ns/op",
            "value": 1260,
            "unit": "ns/op",
            "extra": "958410 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "958410 times\n4 procs"
          },
          {
            "name": "BenchmarkGridQueryWithContext_Dense (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "958410 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid)",
            "value": 18.47,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "64653231 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - ns/op",
            "value": 18.47,
            "unit": "ns/op",
            "extra": "64653231 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "64653231 times\n4 procs"
          },
          {
            "name": "BenchmarkGridMove (github.com/arrangio/core/grid) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "64653231 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver)",
            "value": 6578,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "701516 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 6578,
            "unit": "ns/op",
            "extra": "701516 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "701516 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchBoxMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "701516 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver)",
            "value": 347.9,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "3425505 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - ns/op",
            "value": 347.9,
            "unit": "ns/op",
            "extra": "3425505 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "3425505 times\n4 procs"
          },
          {
            "name": "BenchmarkLocalSearchSlotMoves (github.com/arrangio/core/solver) - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "3425505 times\n4 procs"
          }
        ]
      }
    ]
  }
}