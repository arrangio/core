import argparse
import json
import math
import shutil
import subprocess
import tempfile
from pathlib import Path

import cairo
from PIL import Image


def hex_to_rgb(h):
    h = h.lstrip("#")
    return tuple(int(h[i:i + 2], 16) / 255.0 for i in (0, 2, 4))


def ease_in_out_cubic(t):
    if t < 0.5:
        return 4 * t * t * t
    return 1 - pow(-2 * t + 2, 3) / 2


def lerp(a, b, t):
    return a + (b - a) * t


def shade(rgb, factor):
    return tuple(max(0.0, min(1.0, c * factor)) for c in rgb)


def tint(rgb, amt):
    return tuple(max(0.0, min(1.0, c + (1.0 - c) * amt)) for c in rgb)


class IsoCamera:
    def __init__(self, width, height, world_w, world_h, world_d, pad_top=36, pad_bottom=24):
        self.w = width
        self.h = height
        self.cos_a = math.cos(math.radians(30))
        self.sin_a = math.sin(math.radians(30))
        corners = [
            (0, 0, 0), (world_w, 0, 0), (world_w, world_h, 0), (0, world_h, 0),
            (0, 0, world_d), (world_w, 0, world_d), (world_w, world_h, world_d), (0, world_h, world_d),
        ]
        xs = [(x - y) * self.cos_a for x, y, z in corners]
        ys = [(x + y) * self.sin_a - z * 1.15 for x, y, z in corners]
        min_x, max_x = min(xs), max(xs)
        min_y, max_y = min(ys), max(ys)
        avail_w = width * 0.88
        avail_h = height - pad_top - pad_bottom
        self.scale = min(avail_w / (max_x - min_x), avail_h / (max_y - min_y))
        cx = (min_x + max_x) / 2.0
        cy = (min_y + max_y) / 2.0
        self.ox = width / 2.0 - cx * self.scale
        self.oy = pad_top + avail_h / 2.0 - cy * self.scale

    def proj(self, x, y, z):
        px = (x - y) * self.cos_a * self.scale + self.ox
        py = ((x + y) * self.sin_a - z * 1.15) * self.scale + self.oy
        return px, py


def draw_poly(ctx, pts):
    ctx.move_to(pts[0][0], pts[0][1])
    for p in pts[1:]:
        ctx.line_to(p[0], p[1])
    ctx.close_path()


def draw_box(ctx, cam, x0, y0, z0, x1, y1, z1, rgb, alpha=1.0, label=None, is_dashed=False, edge_rgb=None, edge_alpha=0.32):
    p = cam.proj
    s = cam.w / 720.0
    b1 = p(x1, y0, z0)
    b2 = p(x1, y1, z0)
    b3 = p(x0, y1, z0)
    t0 = p(x0, y0, z1)
    t1 = p(x1, y0, z1)
    t2 = p(x1, y1, z1)
    t3 = p(x0, y1, z1)

    top_face = [t0, t1, t2, t3]
    right_face = [b1, b2, t2, t1]
    left_face = [b3, b2, t2, t3]

    if is_dashed:
        for face, mult in [(left_face, 0.92), (right_face, 0.86), (top_face, 1.0)]:
            draw_poly(ctx, face)
            ctx.set_source_rgba(*shade(rgb, mult), alpha)
            ctx.fill()
        ctx.set_dash([5 * s, 4 * s])
        ctx.set_line_width(1.25 * s)
        ctx.set_source_rgba(*rgb, 0.72)
        for a, b in [(t0, t1), (t1, t2), (t2, t3), (t3, t0), (b1, b2), (b2, b3), (b1, t1), (b2, t2), (b3, t3)]:
            ctx.move_to(*a)
            ctx.line_to(*b)
        ctx.stroke()
        ctx.set_dash([])
        if label:
            cx = (t0[0] + t2[0]) / 2.0
            cy = (t0[1] + t2[1]) / 2.0
            ctx.select_font_face("IBM Plex Mono", cairo.FONT_SLANT_NORMAL, cairo.FONT_WEIGHT_NORMAL)
            ctx.set_font_size(10.5 * s)
            ext = ctx.text_extents(label)
            ctx.set_source_rgba(*hex_to_rgb("#a62925"), 0.88)
            ctx.move_to(cx - ext.width / 2.0 - ext.x_bearing, cy + ext.height / 2.0 - 0.5)
            ctx.show_text(label)
        return

    sh = [p(x0 + 2.5, y0 + 2.5, 0), p(x1 + 2.5, y0 + 2.5, 0), p(x1 + 2.5, y1 + 2.5, 0), p(x0 + 2.5, y1 + 2.5, 0)]
    draw_poly(ctx, sh)
    ctx.set_source_rgba(0.106, 0.125, 0.157, 0.08 * alpha)
    ctx.fill()

    draw_poly(ctx, left_face)
    ctx.set_source_rgba(*shade(rgb, 0.88), alpha)
    ctx.fill()

    draw_poly(ctx, right_face)
    ctx.set_source_rgba(*shade(rgb, 0.72), alpha)
    ctx.fill()

    draw_poly(ctx, top_face)
    ctx.set_source_rgba(*tint(rgb, 0.16), alpha)
    ctx.fill()

    ec = edge_rgb if edge_rgb else (0.106, 0.125, 0.157)
    ctx.set_source_rgba(*ec, edge_alpha * alpha)
    ctx.set_line_width(0.95 * s)
    for face in (top_face, left_face, right_face):
        draw_poly(ctx, face)
        ctx.stroke()

    if label:
        cx = (t0[0] + t2[0]) / 2.0
        cy = (t0[1] + t2[1]) / 2.0
        if label.startswith("#"):
            cy += 5.5 * (cam.w / 640.0)
        ctx.select_font_face("IBM Plex Mono", cairo.FONT_SLANT_NORMAL, cairo.FONT_WEIGHT_BOLD)
        fs = 12.0 * (cam.w / 640.0) if label.startswith("#") else 10.0 * s
        ctx.set_font_size(fs)
        ext = ctx.text_extents(label)
        ctx.set_source_rgba(1, 1, 1, 0.96)
        ctx.move_to(cx - ext.width / 2.0 - ext.x_bearing, cy + ext.height / 2.0 - 0.8)
        ctx.show_text(label)


def render_frame(out_path, trace, poses_map, iter_val, hard_val, soft_val, out_w, out_h, is_quickstart=False):
    ss = 2
    W, H = out_w * ss, out_h * ss
    surf = cairo.ImageSurface(cairo.FORMAT_ARGB32, W, H)
    ctx = cairo.Context(surf)
    s = W / 720.0

    ctx.rectangle(0, 0, W, H)
    ctx.set_source_rgb(*hex_to_rgb("#f6f8fa"))
    ctx.fill()

    cam = IsoCamera(
        W, H, trace["world_w"], trace["world_h"], trace["world_d"],
        pad_top=36 * (H / 405.0 if not is_quickstart else H / 340.0),
        pad_bottom=20 * (H / 405.0 if not is_quickstart else H / 340.0),
    )

    ww, wh, wd = trace["world_w"], trace["world_h"], trace["world_d"]

    floor = [cam.proj(0, 0, 0), cam.proj(ww, 0, 0), cam.proj(ww, wh, 0), cam.proj(0, wh, 0)]
    draw_poly(ctx, floor)
    ctx.set_source_rgb(1.0, 1.0, 1.0)
    ctx.fill()

    step = 20 if is_quickstart else 30
    ctx.set_line_width(0.8 * s)
    ctx.set_source_rgb(*hex_to_rgb("#e4e9f0"))
    x = step
    while x < ww:
        ctx.move_to(*cam.proj(x, 0, 0))
        ctx.line_to(*cam.proj(x, wh, 0))
        x += step
    y = step
    while y < wh:
        ctx.move_to(*cam.proj(0, y, 0))
        ctx.line_to(*cam.proj(ww, y, 0))
        y += step
    ctx.stroke()

    ctx.set_line_width(1.1 * s)
    ctx.set_source_rgb(*hex_to_rgb("#bcc5d2"))
    draw_poly(ctx, floor)
    ctx.stroke()

    ctx.set_line_width(0.9 * s)
    ctx.set_source_rgb(*hex_to_rgb("#cfd6e0"))
    for (cx, cy) in [(0, 0), (ww, 0), (0, wh)]:
        ctx.move_to(*cam.proj(cx, cy, 0))
        ctx.line_to(*cam.proj(cx, cy, wd * 0.72))
    ctx.stroke()

    drawables = []
    for z in trace.get("zones") or []:
        cx = z["x"] + z["w"] / 2.0
        cy = z["y"] + z["h"] / 2.0
        drawables.append(("zone", cx + cy, z))

    item_by_id = {it["id"]: it for it in trace["items"]}
    color_map = {
        "#ff8018": "#ff8018",
        "#4b82b8": "#4b82b8",
        "#6d7d94": "#7d8796",
        "#55a37e": "#529173",
    }
    for eid, ps in poses_map.items():
        cx = (ps[0] + ps[3]) / 2.0
        cy = (ps[1] + ps[4]) / 2.0
        cz = (ps[2] + ps[5]) / 2.0
        drawables.append(("box", cx + cy + cz * 0.15 + eid * 0.001, (eid, ps, item_by_id[eid])))

    drawables.sort(key=lambda d: d[1])

    overlapping = set()
    eids = list(poses_map.keys())
    for i in range(len(eids)):
        a = poses_map[eids[i]]
        for j in range(i + 1, len(eids)):
            b = poses_map[eids[j]]
            if a[0] < b[3] - 0.5 and a[3] > b[0] + 0.5 and a[1] < b[4] - 0.5 and a[4] > b[1] + 0.5:
                overlapping.add(eids[i])
                overlapping.add(eids[j])
        for z in trace.get("zones") or []:
            if a[0] < z["x"] + z["w"] - 0.5 and a[3] > z["x"] + 0.5 and a[1] < z["y"] + z["h"] - 0.5 and a[4] > z["y"] + 0.5:
                overlapping.add(eids[i])

    for kind, _, payload in drawables:
        if kind == "zone":
            z = payload
            draw_box(
                ctx, cam, z["x"], z["y"], z["z"], z["x"] + z["w"], z["y"] + z["h"], z["z"] + z["d"],
                hex_to_rgb("#c93c37"), alpha=0.09, label=z["label"], is_dashed=True,
            )
        else:
            eid, ps, it = payload
            rgb = hex_to_rgb(color_map.get(it["color"], it["color"]))
            is_ov = eid in overlapping and hard_val > 0.01
            edge_rgb = hex_to_rgb("#c93c37") if is_ov else (0.106, 0.125, 0.157)
            edge_alpha = 0.85 if is_ov else 0.30
            alpha = 0.82 if is_ov else 0.98
            lbl = it["label"] if is_quickstart else None
            draw_box(
                ctx, cam, ps[0], ps[1], ps[2], ps[3], ps[4], ps[5],
                rgb, alpha=alpha, label=lbl, edge_rgb=edge_rgb, edge_alpha=edge_alpha,
            )

    for lk in trace.get("links", []):
        a = poses_map[lk["a"]]
        b = poses_map[lk["b"]]
        ax, ay, az = (a[0] + a[3]) / 2.0, (a[1] + a[4]) / 2.0, a[5] + 1.0
        bx, by, bz = (b[0] + b[3]) / 2.0, (b[1] + b[4]) / 2.0, b[5] + 1.0
        dist = math.sqrt((ax - bx) ** 2 + (ay - by) ** 2)
        ok = dist <= lk["max_dist"] + 0.5
        if is_quickstart:
            ax_e, ay_e = ax - 2.5, ay - 2.5
            bx_e, by_e = bx - 2.5, by - 2.5
        else:
            ax_e, ay_e, bx_e, by_e = ax, ay, bx, by
        pa = cam.proj(ax_e, ay_e, az)
        pb = cam.proj(bx_e, by_e, bz)

        col = hex_to_rgb("#2d7a47") if ok else hex_to_rgb("#8b95a5")
        ctx.set_line_width(1.6 * s)
        if not ok:
            ctx.set_dash([4.5 * s, 3.5 * s])
        ctx.set_source_rgba(*col, 0.9)
        ctx.move_to(*pa)
        ctx.line_to(*pb)
        ctx.stroke()
        ctx.set_dash([])

        for pt in (pa, pb):
            ctx.arc(pt[0], pt[1], 2.5 * s, 0, 2 * math.pi)
            ctx.set_source_rgb(*col)
            ctx.fill()

        if is_quickstart:
            mx = (pa[0] + pb[0]) / 2.0
            my = (pa[1] + pb[1]) / 2.0 - 11 * s
            lbl = f"d = {dist:.0f}"
            ctx.select_font_face("IBM Plex Mono", cairo.FONT_SLANT_NORMAL, cairo.FONT_WEIGHT_BOLD)
            ctx.set_font_size(11.0 * (W / 640.0))
            ext = ctx.text_extents(lbl)
            ctx.set_source_rgba(1, 1, 1, 0.85)
            ctx.rectangle(mx - ext.width / 2.0 - 3 * s, my - ext.height - 2 * s, ext.width + 6 * s, ext.height + 5 * s)
            ctx.fill()
            txt_col = hex_to_rgb("#1e5e25") if ok else hex_to_rgb("#8c5200")
            ctx.set_source_rgb(*txt_col)
            ctx.move_to(mx - ext.width / 2.0 - ext.x_bearing, my)
            ctx.show_text(lbl)

    fs_hud = 11.2 * (W / 720.0 if not is_quickstart else W / 640.0)
    ty = 23 * (W / 720.0 if not is_quickstart else W / 640.0)
    ctx.select_font_face("IBM Plex Mono", cairo.FONT_SLANT_NORMAL, cairo.FONT_WEIGHT_NORMAL)
    ctx.set_font_size(fs_hud)

    ctx.set_source_rgb(*hex_to_rgb("#57606a"))
    ctx.move_to(18 * s, ty)
    ctx.show_text(f"iter {iter_val}")

    status_txt = f"hard {hard_val:.0f}  soft {soft_val:.0f}"
    status_col = "#1e5e25" if hard_val <= 0.01 else "#8a1f1f"
    te = ctx.text_extents(status_txt)
    ctx.set_source_rgb(*hex_to_rgb(status_col))
    ctx.move_to(W - 18 * s - te.width - te.x_bearing, ty)
    ctx.show_text(status_txt)

    ctx.rectangle(0.5 * s, 0.5 * s, W - s, H - s)
    ctx.set_source_rgb(*hex_to_rgb("#dce2ec"))
    ctx.set_line_width(1.0 * s)
    ctx.stroke()

    tmp_png = str(out_path) + ".tmp.png"
    surf.write_to_png(tmp_png)
    im = Image.open(tmp_png).convert("RGB")
    im = im.resize((out_w, out_h), Image.Resampling.LANCZOS)
    im.save(out_path)
    Path(tmp_png).unlink(missing_ok=True)


def build_gif(trace_path, out_gif, work_dir, out_w, out_h, is_quickstart=False, keep_previews=False):
    trace = json.loads(Path(trace_path).read_text())
    frames = trace["frames"]

    kept = [frames[0]]
    for f in frames[1:]:
        kept.append(f)
        if f["hard"] <= 0.01 and f["soft"] <= 0.01:
            break
    frames = kept

    frames_dir = work_dir / (trace["title"] + "_frames")
    if frames_dir.exists():
        shutil.rmtree(frames_dir)
    frames_dir.mkdir(parents=True, exist_ok=True)

    fidx = 0
    tweens_per_seg = 12 if not is_quickstart else 14

    def pose_dict(snap):
        return {
            p["id"]: (
                float(p["min_x"]), float(p["min_y"]), float(p["min_z"]),
                float(p["max_x"]), float(p["max_y"]), float(p["max_z"]),
            )
            for p in snap["poses"]
        }

    p0 = pose_dict(frames[0])
    start_path = frames_dir / f"f_{fidx:04d}.png"
    render_frame(start_path, trace, p0, frames[0]["iter"], frames[0]["hard"], frames[0]["soft"], out_w, out_h, is_quickstart)
    if keep_previews:
        shutil.copy(start_path, work_dir / f"{trace['title']}_start.png")
    fidx += 1
    for _ in range(11):
        shutil.copy(start_path, frames_dir / f"f_{fidx:04d}.png")
        fidx += 1

    mid_saved = False
    for seg in range(len(frames) - 1):
        a_snap, b_snap = frames[seg], frames[seg + 1]
        pa, pb = pose_dict(a_snap), pose_dict(b_snap)
        for k in range(1, tweens_per_seg + 1):
            t = ease_in_out_cubic(k / tweens_per_seg)
            pm = {eid: tuple(lerp(pa[eid][c], pb[eid][c], t) for c in range(6)) for eid in pa}
            it_v = int(round(lerp(a_snap["iter"], b_snap["iter"], t)))
            h_v = lerp(a_snap["hard"], b_snap["hard"], t)
            s_v = lerp(a_snap["soft"], b_snap["soft"], t)
            fp = frames_dir / f"f_{fidx:04d}.png"
            render_frame(fp, trace, pm, it_v, h_v, s_v, out_w, out_h, is_quickstart)
            if keep_previews and not mid_saved and seg == max(0, (len(frames) - 2) // 2) and k == tweens_per_seg // 2:
                shutil.copy(fp, work_dir / f"{trace['title']}_mid.png")
                mid_saved = True
            fidx += 1

    end_path = frames_dir / f"f_{fidx - 1:04d}.png"
    if keep_previews:
        shutil.copy(end_path, work_dir / f"{trace['title']}_final.png")
    for _ in range(38):
        shutil.copy(end_path, frames_dir / f"f_{fidx:04d}.png")
        fidx += 1

    palette = frames_dir / "palette.png"
    subprocess.run([
        "ffmpeg", "-y", "-loglevel", "error",
        "-framerate", "20", "-i", str(frames_dir / "f_%04d.png"),
        "-vf", "palettegen=stats_mode=diff:max_colors=128",
        str(palette),
    ], check=True)
    subprocess.run([
        "ffmpeg", "-y", "-loglevel", "error",
        "-framerate", "20", "-i", str(frames_dir / "f_%04d.png"),
        "-i", str(palette),
        "-lavfi", "paletteuse=dither=bayer:bayer_scale=3:diff_mode=rectangle",
        str(out_gif),
    ], check=True)

    size_kb = Path(out_gif).stat().st_size / 1024.0
    print(f"wrote {out_gif} ({fidx} frames, {size_kb:.1f} KB)")


def main():
    parser = argparse.ArgumentParser(description="Render demo-3d.gif and quickstart.gif from solver traces.")
    parser.add_argument("trace_dir", type=Path)
    parser.add_argument("assets_dir", type=Path)
    parser.add_argument("--keep-previews", type=Path, default=None, help="Save start/mid/final preview PNGs here.")
    args = parser.parse_args()
    args.assets_dir.mkdir(parents=True, exist_ok=True)

    if args.keep_previews is not None:
        args.keep_previews.mkdir(parents=True, exist_ok=True)
        build_gif(args.trace_dir / "demo_trace.json", args.assets_dir / "demo-3d.gif", args.keep_previews, 720, 405, False, True)
        build_gif(args.trace_dir / "quickstart_trace.json", args.assets_dir / "quickstart.gif", args.keep_previews, 640, 340, True, True)
    else:
        with tempfile.TemporaryDirectory(prefix="arrangio-gifs-") as tmp:
            work_dir = Path(tmp)
            build_gif(args.trace_dir / "demo_trace.json", args.assets_dir / "demo-3d.gif", work_dir, 720, 405, False, False)
            build_gif(args.trace_dir / "quickstart_trace.json", args.assets_dir / "quickstart.gif", work_dir, 640, 340, True, False)


if __name__ == "__main__":
    main()
