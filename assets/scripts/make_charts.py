import json
import math
import platform
import subprocess
import sys
from pathlib import Path
from xml.sax.saxutils import escape


def detect_go_version():
    try:
        out = subprocess.check_output(["go", "version"], text=True, stderr=subprocess.DEVNULL)
        for token in out.split():
            if token.startswith("go") and len(token) > 2 and token[2].isdigit():
                return f"Go {token[2:]}"
    except Exception:
        pass
    return "Go 1.26"


def detect_cpu_name():
    cpuinfo = Path("/proc/cpuinfo")
    if cpuinfo.exists():
        for line in cpuinfo.read_text(errors="ignore").splitlines():
            if line.lower().startswith("model name"):
                _, _, val = line.partition(":")
                name = val.strip()
                if name:
                    return name
    return platform.processor() or "CPU"


def fmt_ms(v):
    if v < 1.0:
        return f"{v:.2f} ms"
    if v < 100.0:
        return f"{v:.1f} ms"
    if v < 1000.0:
        return f"{v:.0f} ms"
    return f"{v / 1000.0:.2f} s"


def fmt_ms_ru(v):
    if v < 1.0:
        return f"{v:.2f} мс"
    if v < 100.0:
        return f"{v:.1f} мс"
    if v < 1000.0:
        return f"{v:.0f} мс"
    return f"{v / 1000.0:.2f} с"


def build_svg(data, lang):
    is_ru = lang == "ru"
    W, H = 760, 380
    nw = data["num_workers"]
    go_ver = data["go_version"]
    cpu_name = data["cpu_name"]

    # log scale axis from 1 ms to 30,000 ms
    min_log = math.log10(1.0)
    max_log = math.log10(30000.0)
    bar_x0 = 96
    bar_w_max = 560

    def x_for_ms(ms):
        lv = max(min_log, min(max_log, math.log10(ms)))
        return bar_x0 + (lv - min_log) / (max_log - min_log) * bar_w_max

    ticks = [
        (1.0, "1 ms" if not is_ru else "1 мс"),
        (10.0, "10 ms" if not is_ru else "10 мс"),
        (100.0, "100 ms" if not is_ru else "100 мс"),
        (1000.0, "1 s" if not is_ru else "1 с"),
        (15000.0, "15 s" if not is_ru else "15 с"),
    ]

    title = (
        "Time to reach equal layout quality (L1)"
        if not is_ru
        else "Время до достижения того же качества (L1)"
    )
    subtitle = (
        "2D non-overlapping rectangles + pairwise L1 links (log scale, lower is faster)"
        if not is_ru
        else "2D-прямоугольники без пересечений + попарные L1-связи (лог. шкала, меньше = быстрее)"
    )
    legend_core = "arrangio/core (1 thread)" if not is_ru else "arrangio/core (1 поток)"
    legend_ort = (
        f"OR-Tools CP-SAT {data['ortools_version']} (default, {nw} threads)"
        if not is_ru
        else f"OR-Tools CP-SAT {data['ortools_version']} (штатный, {nw} потоков)"
    )
    speedup_hdr = "Speedup" if not is_ru else "Ускорение"
    timeout_lbl = ">15 s (not matched)" if not is_ru else ">15 с (не догнал)"
    footer = (
        f"{cpu_name} · {go_ver} (1 thread) vs OR-Tools {data['ortools_version']} (default, {nw} threads) · 15 s limit"
        if not is_ru
        else f"{cpu_name} · {go_ver} (1 поток) vs OR-Tools {data['ortools_version']} (штатный, {nw} потоков) · лимит 15 с"
    )

    sans = "-apple-system, BlinkMacSystemFont, 'Segoe UI', 'IBM Plex Sans', sans-serif"
    mono = "'IBM Plex Mono', 'JetBrains Mono', ui-monospace, monospace"

    parts = [
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}" role="img" aria-label="{escape(title)}">',
        f'<rect x="0.5" y="0.5" width="{W - 1}" height="{H - 1}" rx="4" fill="#ffffff" stroke="#dce2ec" stroke-width="1"/>',
        f'<text x="28" y="34" font-family="{sans}" font-size="15.5" font-weight="600" fill="#1b2028">{escape(title)}</text>',
        f'<text x="28" y="53" font-family="{sans}" font-size="11.5" fill="#57606a">{escape(subtitle)}</text>',
        '<rect x="28" y="68" width="10" height="10" rx="1.5" fill="#ff8018"/>',
        f'<text x="44" y="77" font-family="{mono}" font-size="11" fill="#1b2028">{escape(legend_core)}</text>',
        f'<rect x="{234 if not is_ru else 224}" y="68" width="10" height="10" rx="1.5" fill="#b8c2cf"/>',
        f'<text x="{250 if not is_ru else 240}" y="77" font-family="{mono}" font-size="11" fill="#57606a">{escape(legend_ort)}</text>',
        f'<text x="732" y="102" text-anchor="end" font-family="{sans}" font-size="10.5" fill="#6e7781">{escape(speedup_hdr)}</text>',
    ]

    top_y = 110
    bot_y = 320

    for val, lbl in ticks:
        tx = x_for_ms(val)
        is_cap = val == 15000.0
        stroke = "#cbd4df" if is_cap else "#eaedf2"
        dash = ' stroke-dasharray="3 3"' if is_cap else ""
        parts.append(f'<line x1="{tx:.1f}" y1="{top_y}" x2="{tx:.1f}" y2="{bot_y}" stroke="{stroke}" stroke-width="1"{dash}/>')
        lbl_col = "#57606a" if is_cap else "#6e7781"
        parts.append(f'<text x="{tx:.1f}" y="{bot_y + 16}" text-anchor="middle" font-family="{mono}" font-size="10" fill="{lbl_col}">{escape(lbl)}</text>')

    parts.append(f'<line x1="{bar_x0}" y1="{bot_y}" x2="{bar_x0 + bar_w_max:.1f}" y2="{bot_y}" stroke="#dce2ec" stroke-width="1"/>')

    row_h = 52
    start_y = 118
    for i, r in enumerate(data["rows"]):
        ry = start_y + i * row_h
        n = r["n"]
        go_ms = r["go_total_ms"]
        ort_ms = r["ort_match_ms"]
        timed_out = ort_ms is None

        parts.append(f'<text x="84" y="{ry + 22}" text-anchor="end" font-family="{mono}" font-size="12.5" font-weight="600" fill="#1b2028">N = {n}</text>')

        gx1 = x_for_ms(go_ms)
        gw = max(5.0, gx1 - bar_x0)
        parts.append(f'<rect x="{bar_x0}" y="{ry + 4}" width="{gw:.1f}" height="14" rx="2" fill="#ff8018"/>')
        go_lbl = fmt_ms_ru(go_ms) if is_ru else fmt_ms(go_ms)
        parts.append(f'<text x="{bar_x0 + gw + 7:.1f}" y="{ry + 15}" font-family="{mono}" font-size="10.5" font-weight="600" fill="#1b2028">{escape(go_lbl)}</text>')

        if timed_out:
            ox1 = x_for_ms(15000.0)
            ow = ox1 - bar_x0
            parts.append(f'<rect x="{bar_x0}" y="{ry + 21}" width="{ow:.1f}" height="14" rx="2" fill="#eef1f6" stroke="#b8c2cf" stroke-width="1" stroke-dasharray="3 2"/>')
            parts.append(f'<text x="{bar_x0 + 8}" y="{ry + 31.5}" font-family="{mono}" font-size="10" fill="#57606a">{escape(timeout_lbl)}</text>')
        else:
            ox1 = x_for_ms(ort_ms)
            ow = max(5.0, ox1 - bar_x0)
            parts.append(f'<rect x="{bar_x0}" y="{ry + 21}" width="{ow:.1f}" height="14" rx="2" fill="#b8c2cf"/>')
            ort_lbl = fmt_ms_ru(ort_ms) if is_ru else fmt_ms(ort_ms)
            parts.append(f'<text x="{bar_x0 + ow + 7:.1f}" y="{ry + 31.5}" font-family="{mono}" font-size="10.5" fill="#57606a">{escape(ort_lbl)}</text>')

        ratio = (15000.0 / go_ms) if timed_out else (ort_ms / go_ms)
        ratio_txt = f">{int(ratio)}×" if timed_out else f"{int(round(ratio))}×"
        parts.append(f'<text x="732" y="{ry + 22}" text-anchor="end" font-family="{mono}" font-size="12.5" font-weight="600" fill="#c95800">{escape(ratio_txt)}</text>')

    parts.append(f'<line x1="28" y1="{H - 32}" x2="{W - 28}" y2="{H - 32}" stroke="#eaedf2" stroke-width="1"/>')
    parts.append(f'<text x="28" y="{H - 13}" font-family="{sans}" font-size="10.5" fill="#6e7781">{escape(footer)}</text>')
    parts.append('</svg>')
    return "\n".join(parts) + "\n"


def main():
    if len(sys.argv) < 4:
        sys.exit(f"usage: {sys.argv[0]} <go_results.json> <ortools_results.json> <assets_dir> [summary.json]")

    go_res = json.loads(Path(sys.argv[1]).read_text())
    ort_res = json.loads(Path(sys.argv[2]).read_text())
    out_dir = Path(sys.argv[3])
    out_dir.mkdir(parents=True, exist_ok=True)

    ort_by_n = {r["n"]: r for r in ort_res["instances"]}
    rows = []
    for g in go_res:
        o = ort_by_n[g["n"]]
        rows.append({
            "n": g["n"],
            "go_ttff_ms": g["ttff_ms"],
            "go_total_ms": g["total_ms"],
            "go_obj": g["obj"],
            "ort_ttff_ms": o["ttff_ms"],
            "ort_match_ms": o["match_ms"],
            "ort_best_obj": o["best_obj"],
            "ort_status": o["status"],
        })

    data = {
        "ortools_version": ort_res["ortools_version"],
        "num_workers": ort_res.get("num_workers") or 1,
        "go_version": detect_go_version(),
        "cpu_name": detect_cpu_name(),
        "rows": rows,
    }
    if len(sys.argv) >= 5:
        summary_path = Path(sys.argv[4])
        summary_path.parent.mkdir(parents=True, exist_ok=True)
        summary_path.write_text(json.dumps(data, indent=2))

    (out_dir / "benchmark-ortools.svg").write_text(build_svg(data, "en"))
    (out_dir / "benchmark-ortools.ru.svg").write_text(build_svg(data, "ru"))
    print(f"wrote {out_dir / 'benchmark-ortools.svg'} and {out_dir / 'benchmark-ortools.ru.svg'}")


if __name__ == "__main__":
    main()
