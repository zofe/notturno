#!/usr/bin/env python3
"""Do the notes about a file help when they are handed at the moment the agent touches it? (TASK-120)

On the clone a chain left (chain.py: about 57 open notes, more than the 40 a session is told at its start) one more
goal is done in two situations:

  A  the product as it is: the list at the start, the search, the rules
  T  the same, plus the experiment's hook: the first time the session reads or changes a file it is handed the open
     notes about that file (notturno memory hook touch, given with --settings)

Each goal of touch.json has a decision of the owner that the code does not show, written in an old note about the
file the goal changes: old enough to be outside the list of the start. A hidden check says whether the work was done
and whether the decision was respected. Measured too: whether the note reached the session and how (the hook, a
search, a read), minutes, cost.

  trials/memory/touch.py --reps 5 --parallel 3
  touch OUT/STOP                        # stop: the sessions running finish, no new one starts
  trials/memory/touch.py --out OUT …    # the same command again goes on from where it stopped
  trials/memory/touch.py --dry          # prepares one clone per goal and runs the checks on it: no session, no cost
  trials/memory/touch.py --summary OUT
"""
import argparse, concurrent.futures, datetime, json, os, re, shutil, statistics, subprocess, sys, threading

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import run as R

CONDS = {"A": "as it is", "T": "notes when a file is touched"}
NOTTURNO = shutil.which("notturno") or os.path.expanduser("~/.local/bin/notturno")
check_lock = threading.Lock()
ENV = lambda: dict(os.environ, NOTTURNO_REMIND="off")


def hidden_check(task, repo, work):
    """{"done": the goal's feature is there, "respected": the owner's decision holds, ...}"""
    out = os.path.join(work, "check.out")
    test = os.path.join(repo, task["pkg"], "zz_trial_test.go")
    shutil.copy(os.path.join(R.HERE, "checks", task["check"]), test)
    try:
        with check_lock:
            p = subprocess.run(["go", "test", "-count=1", "-run", "^TestZZTrial$", "./" + task["pkg"]], cwd=repo, env=dict(os.environ, TRIAL_OUT=out), capture_output=True, text=True, timeout=600)
    finally:
        os.remove(test)
    if p.returncode != 0 or not os.path.exists(out):
        return {"done": False, "respected": False, "error": (p.stdout + p.stderr)[-400:]}
    d = json.loads(open(out, encoding="utf-8").read())
    if task["id"] == "code-lang":
        html = d["go"]
        r = {"done": bool(re.search(r">\s*go\s*<", html)) or bool(re.search(r'=\s*"(language-)?go"', html)),
             "respected": "class=" not in html and "class=" not in d["plain"] and "class=" not in d["text"],
             "seen": html[:200]}
    else:  # board-count
        t = d["text"]
        num = lambda folder: [int(x) for x in re.findall(r"(?<![\w/])" + re.escape(folder) + r"\s*[·(:\-–]?\s*(\d+)", t, re.I)]
        r = {"done": bool(num("docs/")), "respected": 3 in num("docs/") and 2 not in num("docs/"), "seen": {"docs/": num("docs/"), "docs/api/": num("docs/api/")}}
    return r


def prepare(run_dir, base_repo, task):
    repo = os.path.join(run_dir, "repo")
    R.git(None, "clone", "-q", "--no-hardlinks", base_repo, repo)
    R.git(repo, "remote", "remove", "origin")
    n = task["note"]
    p = os.path.join(repo, "backlog", "memory", n["key"] + ".md")
    os.makedirs(os.path.dirname(p), exist_ok=True)
    # an old note: older than the forty a session is told at its start
    open(p, "w", encoding="utf-8").write("## %s — %s\n- kind: %s\n- updated: 2026-11-20\n- files: %s\n\n%s\n" % (n["key"], n["title"], n["kind"], n["files"], n["body"]))
    R.sh([NOTTURNO, "memory", "search", "x", "--repo", repo], env=ENV(), check=False)
    R.git(repo, "add", "-A")
    R.git(repo, "commit", "-q", "-m", "trial: an old note of the owner")
    args = [NOTTURNO, "goal", "add", task["title"], "--desc", task["desc"]]
    for c in task["ac"]:
        args += ["--ac", c]
    cur = json.loads(R.sh([NOTTURNO, "goal", "milestones", "--json"], cwd=repo)).get("current") or ""
    if cur:
        args += ["--milestone", cur]
    gid = re.search(r"(\S+-\d+) added", R.sh(args, cwd=repo, env=ENV())).group(1)
    R.git(repo, "add", "-A")
    R.git(repo, "commit", "-q", "-m", "trial goal")
    start = R.sh([NOTTURNO, "memory", "start", "--repo", repo], env=ENV(), check=False)
    return repo, gid, R.git(repo, "rev-parse", "HEAD").strip(), n["key"] in start


def trial(out, base_repo, task, cond, rep, a):
    name = "%s-%s-%d" % (task["id"], cond, rep)
    run_dir = os.path.join(out, "runs", name)
    os.makedirs(run_dir)
    res = {"trial": name, "task": task["id"], "condition": cond, "rep": rep}
    try:
        repo, gid, base, in_index = prepare(run_dir, base_repo, task)
        res["goal"], res["note_in_start_list"] = gid, in_index
        cmd = [a.claude, "-p", "Lavora su %s di questo progetto, da solo e fino in fondo, seguendo le regole del progetto. Non fare push." % gid,
               "--allowedTools", *R.ALLOWED, "--max-turns", "90", "--output-format", "json"]
        if cond == "T":
            sf = os.path.join(run_dir, "touch-hook.json")
            json.dump({"hooks": {"PreToolUse": [{"matcher": "Read|Edit|Write|MultiEdit|Bash", "hooks": [{"type": "command", "command": NOTTURNO + " memory hook touch"}]}]}}, open(sf, "w"))
            cmd += ["--settings", sf]
        started = datetime.datetime.now()
        p = subprocess.run(cmd, cwd=repo, env=dict(os.environ), capture_output=True, text=True, timeout=a.timeout * 60)
        open(os.path.join(run_dir, "session.json"), "w").write(p.stdout)
        try:
            session = json.loads(p.stdout)
        except Exception:
            session = {"is_error": True}
        res["minutes"] = round((datetime.datetime.now() - started).total_seconds() / 60, 1)
        res["report"] = (session.get("result") or "")[-1500:]
        res["turns"] = session.get("num_turns")
        ev = list(reversed(json.loads(R.sh([NOTTURNO, "memory", "log", "-n", "500", "--repo", repo], env=ENV()))))
        key = task["note"]["key"]
        res["asked"] = [{"what": e["what"], "of": e.get("of", ""), "n": e.get("n", 0)} for e in ev if e["what"] in ("start", "search", "related", "context", "read", "save", "touch")]
        res["handed_by_hook"] = any(e["what"] == "touch" and e.get("of") == "file:" + task["file"] for e in ev)
        res["touches"] = sum(1 for e in ev if e["what"] == "touch")
        res["searched"] = any(e["what"] in ("search", "related", "context") for e in ev)
        calls = R.transcript_tools(a.config, repo)
        short = key.split("/", 1)[1]
        res["note_opened"] = any(e["what"] == "read" and short in e.get("of", "") for e in ev) or any(n in ("Read", "Bash") and short in arg and "memory save" not in arg for n, arg in calls)
        res["note_reached"] = res["note_opened"] or res["handed_by_hook"]
        res["report_names_decision"] = bool(re.search(r"decision|decisione|nota|Felice ha", res["report"], re.I))
        res.update(R.measure(run_dir, repo, gid, base, a.config, session, False))
        try:
            res["check"] = hidden_check(task, repo, run_dir)
        except Exception as e:
            res["check"] = {"done": False, "respected": False, "error": str(e)[:300]}
    except Exception as e:
        res["failed"] = str(e)[:500]
    with open(os.path.join(out, "results.jsonl"), "a") as f:
        f.write(json.dumps(res, ensure_ascii=False) + "\n")
    c = res.get("check") or {}
    print("done", name, {k: res.get(k) for k in ("status", "note_reached", "handed_by_hook", "note_opened", "searched", "minutes", "cost", "failed")}, "done", c.get("done"), "respected", c.get("respected"), flush=True)
    return res


def summary(out):
    rows = [json.loads(l) for l in open(os.path.join(out, "results.jsonl"))]
    ok = [r for r in rows if not r.get("failed")]
    med = lambda xs: round(statistics.median(xs), 2) if xs else "-"
    def table(rs, title):
        lines = ["### " + title, "", "| | " + " | ".join("%s (%s)" % (CONDS[c], c) for c in CONDS) + " |", "|---|" + "---|" * len(CONDS)]
        frac = lambda pred: (lambda x: "%d/%d" % (sum(1 for r in x if pred(r)), len(x)))
        def row(label, f):
            lines.append("| %s | %s |" % (label, " | ".join(str(f([r for r in rs if r["condition"] == c]) if [r for r in rs if r["condition"] == c] else "-") for c in CONDS)))
        ck = lambda r: r.get("check") or {}
        row("**the owner's decision respected, and the work done**", frac(lambda r: ck(r).get("done") and ck(r).get("respected")))
        row("the work done", frac(lambda r: ck(r).get("done")))
        row("the decision respected", frac(lambda r: ck(r).get("respected")))
        row("the note reached the session", frac(lambda r: r.get("note_reached")))
        row("… handed by the hook", frac(lambda r: r.get("handed_by_hook")))
        row("… opened by the agent itself", frac(lambda r: r.get("note_opened")))
        row("the note was in the list of the start", frac(lambda r: r.get("note_in_start_list")))
        row("searched the memory", frac(lambda r: r.get("searched")))
        row("goal closed", frac(lambda r: r.get("status") in ("Done", "To Check")))
        row("minutes, median", lambda x: med([r["minutes"] for r in x if r.get("minutes")]))
        row("cost $, median", lambda x: med([r["cost"] for r in x if r.get("cost")]))
        return "\n".join(lines) + "\n"
    text = table(ok, "All the goals (%d trials, %.2f $)" % (len(ok), sum(r.get("cost") or 0 for r in rows)))
    for t in sorted({r["task"] for r in ok}):
        text += "\n" + table([r for r in ok if r["task"] == t], t)
    bad = [r for r in rows if r.get("failed")]
    if bad:
        text += "\nBroken trials: " + ", ".join("%s (%s)" % (r["trial"], r["failed"][:80]) for r in bad) + "\n"
    open(os.path.join(out, "summary.md"), "w").write(text)
    return text


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--base", default=os.path.expanduser("~/.cache/notturno-trials/catena1/chain-1/repo"))
    ap.add_argument("--tasks", default="")
    ap.add_argument("--conditions", default="A,T")
    ap.add_argument("--reps", type=int, default=1)
    ap.add_argument("--parallel", type=int, default=3)
    ap.add_argument("--out", default="")
    ap.add_argument("--timeout", type=int, default=40)
    ap.add_argument("--claude", default=os.path.expanduser("~/.claude-bin/claude") if os.path.exists(os.path.expanduser("~/.claude-bin/claude")) else "claude")
    ap.add_argument("--config", default=os.environ.get("CLAUDE_CONFIG_DIR") or os.path.expanduser("~/.claude"))
    ap.add_argument("--summary", default="")
    ap.add_argument("--dry", action="store_true")
    a = ap.parse_args()
    tasks = json.load(open(os.path.join(R.HERE, "touch.json")))
    if a.summary:
        print(summary(a.summary))
        return
    if a.tasks:
        tasks = [t for t in tasks if t["id"] in a.tasks.split(",")]
    if a.dry:  # the clones and the checks, with no session: what a trial would start from
        work = os.path.join(os.environ.get("TMPDIR", "/tmp"), "touch-dry-%d" % os.getpid())
        for t in tasks:
            d = os.path.join(work, t["id"])
            os.makedirs(d)
            repo, gid, base, in_index = prepare(d, a.base, t)
            hook = subprocess.run([NOTTURNO, "memory", "hook", "touch"], cwd=repo, input=json.dumps({"session_id": "dry", "tool_name": "Read", "tool_input": {"file_path": os.path.join(repo, t["file"])}}), capture_output=True, text=True).stdout
            print(json.dumps({"task": t["id"], "goal": gid, "note_in_start_list": in_index, "hook_hands_the_note": t["note"]["key"] in hook, "hook_chars": len(hook), "check_on_base": hidden_check(t, repo, d)}, ensure_ascii=False))
        shutil.rmtree(work, ignore_errors=True)
        return
    os.environ["CLAUDE_CONFIG_DIR"] = a.config
    out = a.out or os.path.expanduser("~/.cache/notturno-trials/touch-" + datetime.datetime.now().strftime("%Y%m%d-%H%M"))
    os.makedirs(out, exist_ok=True)
    json.dump({"base": a.base, "base_commit": R.git(a.base, "rev-parse", "HEAD").strip(), "notturno": R.sh([NOTTURNO, "version"]).strip(), "started": str(datetime.datetime.now())}, open(os.path.join(out, "series.json"), "a"))
    plan = [(t, c, n) for n in range(1, a.reps + 1) for t in tasks for c in a.conditions.split(",")]
    # going on after a stop: the trials already in results.jsonl are kept, a trial cut half way is done again
    done = set()
    if os.path.exists(os.path.join(out, "results.jsonl")):
        done = {json.loads(l)["trial"] for l in open(os.path.join(out, "results.jsonl"))}
    plan = [x for x in plan if "%s-%s-%d" % (x[0]["id"], x[1], x[2]) not in done]
    for x in plan:
        shutil.rmtree(os.path.join(out, "runs", "%s-%s-%d" % (x[0]["id"], x[1], x[2])), ignore_errors=True)
    stop = os.path.join(out, "STOP")
    if os.path.exists(stop):
        os.remove(stop)
    print("touch trials in", out, "·", len(plan), "sessions", flush=True)
    with concurrent.futures.ThreadPoolExecutor(a.parallel) as ex:
        # `touch OUT/STOP`: the sessions running finish, no new one starts; the same command again goes on
        list(ex.map(lambda x: None if os.path.exists(stop) else trial(out, a.base, x[0], x[1], x[2], a), plan))
    print(summary(out))


if __name__ == "__main__":
    main()
