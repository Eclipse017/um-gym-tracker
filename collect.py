#!/usr/bin/env python3
"""Fetch UM fitness room / swimming pool usage and append to CSV files."""
import csv
import datetime
import json
import os
import re
import sys
import urllib.request

BASE = "https://isw.um.edu.mo/cdweb/pubapi/usages/"
HEADERS = {"Accept": "application/json", "User-Agent": "Mozilla/5.0 (um-gym-tracker)"}


def fetch(name):
    req = urllib.request.Request(BASE + name, headers=HEADERS)
    with urllib.request.urlopen(req, timeout=30) as resp:
        return json.load(resp)


def pair(text):
    """'21 / 30' -> (21, 30); anything else -> ('', '')."""
    m = re.fullmatch(r"\s*(\d+)\s*/\s*(\d+)\s*", str(text or ""))
    return (int(m.group(1)), int(m.group(2))) if m else ("", "")


def append(path, header, row):
    rows = []
    if os.path.exists(path):
        with open(path, newline="") as f:
            rows = list(csv.reader(f))
    if rows and rows[-1][0] == row[0]:
        return False
    with open(path, "a", newline="") as f:
        w = csv.writer(f)
        if not rows:
            w.writerow(header)
        w.writerow(row)
    return True


def stats(path, days=30):
    """Average head count per (weekday, hour) over the last `days` days of the CSV.

    Times are Macau wall-clock as reported by the endpoint; weekday 0 is Monday.
    """
    with open(path, newline="") as f:
        rows = list(csv.DictReader(f))
    parsed = []
    for r in rows:
        try:
            t = datetime.datetime.strptime(r["time"], "%Y-%m-%d %H:%M:%S")
            parsed.append((t, int(r["users"]), int(r["cap"])))
        except (KeyError, ValueError):
            continue
    if not parsed:
        return None
    last = max(t for t, _, _ in parsed)
    since = last - datetime.timedelta(days=days)
    recent = [p for p in parsed if p[0] > since]
    sums = {}
    for t, users, _ in recent:
        key = (t.weekday(), t.hour)
        total, n = sums.get(key, (0, 0))
        sums[key] = (total + users, n + 1)
    return {
        "days": days,
        "from": min(t for t, _, _ in recent).strftime("%Y-%m-%d %H:%M:%S"),
        "to": last.strftime("%Y-%m-%d %H:%M:%S"),
        "samples": len(recent),
        "cap": max(cap for _, _, cap in recent),
        "cells": [
            {"wd": wd, "h": h, "avg": round(total / n, 1), "n": n}
            for (wd, h), (total, n) in sorted(sums.items())
        ],
    }


def main(out_dir):
    os.makedirs(out_dir, exist_ok=True)
    latest = {}
    failed = False

    try:
        d = fetch("fitness-room")
        users, cap = pair(d.get("usage-count"))
        team, team_cap = pair(d.get("um-team-usage-count"))
        waiting = str(d.get("num-of-waiting", "")).strip()
        waiting = int(waiting) if waiting.isdigit() else ""
        if users == "":
            raise ValueError(f"unexpected usage-count: {d.get('usage-count')!r}")
        row = [d["data-time"], users, cap, team, team_cap, waiting]
        header = ["time", "users", "cap", "team", "team_cap", "waiting"]
        append(os.path.join(out_dir, "fitness.csv"), header, row)
        latest["fitness"] = dict(zip(header, row))
    except Exception as e:  # keep going so the pool is still recorded
        print(f"fitness-room failed: {e}", file=sys.stderr)
        failed = True

    try:
        d = fetch("swimming-pool")
        users, cap = pair(d.get("usage-count"))
        status = d.get("cdapp.usage-page.swimmingpool.content.force-text", "")
        row = [d["data-time"], users, cap, status]
        header = ["time", "users", "cap", "status"]
        append(os.path.join(out_dir, "pool.csv"), header, row)
        latest["pool"] = dict(zip(header, row))
    except Exception as e:
        print(f"swimming-pool failed: {e}", file=sys.stderr)
        failed = True

    fitness_csv = os.path.join(out_dir, "fitness.csv")
    if os.path.exists(fitness_csv):
        summary = stats(fitness_csv)
        if summary:
            with open(os.path.join(out_dir, "stats30.json"), "w") as f:
                json.dump(summary, f, separators=(",", ":"))

    if latest:
        with open(os.path.join(out_dir, "latest.json"), "w") as f:
            json.dump(latest, f, ensure_ascii=False)
    print(json.dumps(latest, ensure_ascii=False))
    return 1 if failed and "fitness" not in latest else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1] if len(sys.argv) > 1 else "data"))
