#!/usr/bin/env python3
"""
SPARC metadata cross-analysis script.

Cross-references results.json with SPARC_Lelli2016c.mrt to produce
Hubble-type-stratified correlation statistics between ITT metrics and
MOND/baryonic physics quantities.

Usage:
    python3 scripts/analyze_meta.py [--data-dir .sparc-data]
"""

import json
import math
import sys
import argparse


def parse_sparc_meta(path):
    """Parse SPARC_Lelli2016c.mrt (fixed-width, whitespace-delimited).

    Fields (0-indexed after strip+split):
      0: Galaxy name, 1: T (Hubble type 0-11), 2: D, 3: e_D, 4: f_D,
      5: Inc, 6: e_Inc, 7: L[3.6], 8: e_L[3.6], 9: Reff, 10: SBeff,
      11: Rdisk, 12: SBdisk, 13: MHI, 14: RHI, 15: Vflat, 16: e_Vflat,
      17: Q (quality 1-3), 18+: Ref.
    """
    meta = {}
    in_data = False
    with open(path, "rb") as f:
        for line in f:
            s = line.decode("utf-8", errors="replace").rstrip()
            if "---" in s and not in_data:
                in_data = True
                continue
            if in_data and s.strip():
                parts = s.split()
                if len(parts) >= 17:
                    try:
                        t = int(parts[1])
                        q = int(parts[17])
                        if 0 <= t <= 11 and 1 <= q <= 3 and "=" not in parts[0]:
                            meta[parts[0]] = {
                                "T": t,
                                "Vflat": float(parts[15]),
                                "eVflat": float(parts[16]),
                                "Q": q,
                            }
                    except (ValueError, IndexError):
                        pass
    return meta


def pearson(xs, ys):
    n = len(xs)
    if n < 3:
        return None, None
    mx, my = sum(xs) / n, sum(ys) / n
    num = sum((x - mx) * (y - my) for x, y in zip(xs, ys))
    dx = math.sqrt(sum((x - mx) ** 2 for x in xs))
    dy = math.sqrt(sum((y - my) ** 2 for y in ys))
    if dx == 0 or dy == 0:
        return None, None
    r = num / (dx * dy)
    t = r * math.sqrt(n - 2) / math.sqrt(max(1e-15, 1 - r * r))
    return r, t


def sig_stars(t):
    if t is None:
        return ""
    at = abs(t)
    if at > 3.5:
        return "***"
    if at > 2.8:
        return "**"
    if at > 2.0:
        return "*"
    return ""


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--data-dir", default=".sparc-data")
    args = parser.parse_args()
    d = args.data_dir

    meta = parse_sparc_meta(f"{d}/sparc_meta.mrt")
    with open(f"{d}/results.json") as f:
        results = json.load(f)

    merged = []
    for g in results["galaxies"]:
        if g["name"] in meta:
            m = meta[g["name"]]
            merged.append({**g, **m})

    print(f"Galaxies matched: {len(merged)}/175")

    # Quality and Hubble type distributions
    q_counts = {}
    for g in merged:
        q_counts[g["Q"]] = q_counts.get(g["Q"], 0) + 1
    print(f"Quality: Q=1 (high)={q_counts.get(1,0)}, Q=2={q_counts.get(2,0)}, Q=3 (low)={q_counts.get(3,0)}")

    t_names = {
        0: "S0", 1: "Sa", 2: "Sab", 3: "Sb", 4: "Sbc", 5: "Sc",
        6: "Scd", 7: "Sd", 8: "Sdm", 9: "Sm", 10: "Im", 11: "BCD",
    }
    t_counts = {}
    for g in merged:
        t = t_names.get(g["T"], str(g["T"]))
        t_counts[t] = t_counts.get(t, 0) + 1
    print("Hubble types: " + ", ".join(f"{t}={c}" for t, c in t_counts.items()))

    # === 1. MOND radius vs Peak Tension Radius ===
    print("\n=== MOND radius vs Peak Tension Radius ===")
    print(f"{'Group':30s} {'n':>4} {'r':>7} {'t':>7} {'sig':>4}")
    groups = [
        ("All galaxies", merged),
        ("Q=1 only", [g for g in merged if g["Q"] == 1]),
        ("Q=1+2", [g for g in merged if g["Q"] <= 2]),
        ("Early (S0-Sb, T=0-3)", [g for g in merged if g["T"] <= 3]),
        ("Mid (Sbc-Sc, T=4-5)", [g for g in merged if 4 <= g["T"] <= 5]),
        ("Late (Scd-Sd, T=6-7)", [g for g in merged if 6 <= g["T"] <= 7]),
        ("Late+Q=1", [g for g in merged if 6 <= g["T"] <= 7 and g["Q"] == 1]),
        ("Irr (Sdm-Im, T=8-10)", [g for g in merged if 8 <= g["T"] <= 10]),
    ]
    for name, subset in groups:
        valid = [g for g in subset if g["mond_radius"] > 0 and g["peak_tension_radius"] > 0]
        if not valid:
            print(f"  {name:28s} {len(valid):>4}  (no MOND crossings)")
            continue
        xs = [g["mond_radius"] for g in valid]
        ys = [g["peak_tension_radius"] for g in valid]
        r, t = pearson(xs, ys)
        total = len(subset)
        deep = sum(1 for g in subset if g["mond_radius"] < 0)
        if r is None:
            print(f"  {name:28s} {len(valid):>4}  N/A (n<3)")
        else:
            print(f"  {name:28s} {len(valid):>4}  {r:6.3f}  {t:6.2f}  {sig_stars(t):3s}  [{deep} deep-MOND of {total}]")

    # === 2. JSD and Tension by morphology ===
    print("\n=== Global JSD and Mean Tension by Hubble Type ===")
    morph_groups = [
        ("Early (S0-Sb, T=0-3)", [g for g in merged if g["T"] <= 3]),
        ("Mid (Sbc-Sc, T=4-5)", [g for g in merged if 4 <= g["T"] <= 5]),
        ("Late (Scd-Sd, T=6-7)", [g for g in merged if 6 <= g["T"] <= 7]),
        ("Irr (Sdm-Im, T=8-10)", [g for g in merged if 8 <= g["T"] <= 10]),
        ("BCD (T=11)", [g for g in merged if g["T"] == 11]),
    ]
    print(f"  {'Group':30s} {'n':>4} {'mean_JSD':>9} {'mean_tau':>9} {'mean_deficit':>13} {'r(JSD,tau)':>11}")
    for name, subset in morph_groups:
        if not subset:
            continue
        jsds = [g["global_jsd"] for g in subset]
        taus = [g["mean_tension"] for g in subset]
        defs = [sum(b["deficit"] for b in g["bins"]) / len(g["bins"]) for g in subset if g["bins"]]
        r_jt, _ = pearson(jsds, taus)
        mj = sum(jsds) / len(jsds)
        mt = sum(taus) / len(taus)
        md = sum(defs) / len(defs) if defs else 0
        rstr = f"{r_jt:.3f}" if r_jt is not None else "N/A"
        print(f"  {name:30s} {len(subset):>4} {mj:9.4f} {mt:9.4f} {md:13.3f} {rstr:>11}")

    # === 3. Global statistics ===
    print("\n=== Global Correlations ===")
    all_jsd = [g["global_jsd"] for g in merged]
    all_tau = [g["mean_tension"] for g in merged]
    all_def = [sum(b["deficit"] for b in g["bins"]) / len(g["bins"]) for g in merged if g["bins"]]
    all_tau2 = [g["mean_tension"] for g in merged if g["bins"]]
    r_jt, t_jt = pearson(all_jsd, all_tau)
    r_dt, t_dt = pearson(all_def, all_tau2)
    print(f"  r(global_JSD, mean_tension) = {r_jt:.3f} {sig_stars(t_jt)}")
    print(f"  r(mean_deficit, mean_tension) = {r_dt:.3f} {sig_stars(t_dt)}")

    # === 4. Top tension galaxies ===
    print("\n=== Top 15 Galaxies by Mean Tension ===")
    by_tau = sorted(merged, key=lambda x: -x["mean_tension"])
    print(f"  {'Name':12s} {'T':>4} {'Q':>2} {'mean_tau':>9} {'JSD':>8} {'deficit':>8} {'mond_r':>8}")
    for g in by_tau[:15]:
        md = sum(b["deficit"] for b in g["bins"]) / len(g["bins"]) if g["bins"] else 0
        tn = t_names.get(g["T"], str(g["T"]))
        print(f"  {g['name']:12s} {tn:>5} {g['Q']:>2} {g['mean_tension']:9.4f} {g['global_jsd']:8.4f} {md:8.3f} {g['mond_radius']:8.2f}")

    # -- Profile class distribution ----------------------------------------------
    print("\n## Profile class distribution by Hubble type\n")
    classes = ['cusp', 'core', 'outer', 'flat']
    type_groups = {
        'Early (S0-Sb, T<=3)':   [g for g in merged if g['T'] <= 3],
        'Mid (Sbc-Sc, T=4-5)':   [g for g in merged if 4 <= g['T'] <= 5],
        'Late (Scd-Sd, T=6-7)':  [g for g in merged if 6 <= g['T'] <= 7],
        'Irr (T>=8)':             [g for g in merged if g['T'] >= 8],
    }
    header = f"{'Type':<24}" + "".join(f"{c:>8}" for c in classes) + f"{'n':>6}"
    print(header)
    print("-" * len(header))
    for label, group in type_groups.items():
        n = len(group)
        if n == 0:
            continue
        counts = {c: sum(1 for g in group if g.get('profile_class') == c) for c in classes}
        row = f"{label:<24}" + "".join(f"{counts[c]:>8}" for c in classes) + f"{n:>6}"
        print(row)

    # -- Profile class vs deficit ------------------------------------------------
    print("\n## Mean deficit by profile class\n")
    for cls in classes:
        subset = [g for g in merged if g.get('profile_class') == cls]
        if not subset:
            continue
        mean_def = sum(
            sum(b["deficit"] for b in g["bins"]) / len(g["bins"])
            for g in subset if g["bins"]
        ) / sum(1 for g in subset if g["bins"])
        print(f"  {cls:<8}: n={len(subset):>3}  mean_deficit={mean_def:.3f}")


if __name__ == "__main__":
    main()
