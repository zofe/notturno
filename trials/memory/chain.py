#!/usr/bin/env python3
"""A chain of sessions on ONE clone (TASK-89): does the memory's graph fill up by itself, and does it start to answer?

The goals of chain.json are done one after another, each by a new headless Claude Code session on the same clone, so
each session finds what the earlier ones left (their commits, their notes). After each one: the notes, the graph's
links by kind, what the session asked the memory and whether it got an answer, the Linux suite.

  trials/memory/chain.py --chains 2          # two independent chains, in parallel
  trials/memory/chain.py --summary OUT

Same needs and same costs per session as run.py (about 1-1.5 $, 5-12 minutes).
"""
import argparse, collections, concurrent.futures, datetime, json, os, subprocess, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import run as R


def graph_of(repo):
    env = dict(os.environ, NOTTURNO_REMIND="off")
    try:
        g = json.loads(R.sh(["notturno", "memory", "graph", "--repo", repo], env=env))
    except Exception:
        return {}
    notes = [n["id"] for n in g["nodes"] if n["type"] == "note"]
    linked = {e["src"] for e in g["edges"] if e["src"].startswith("note:")}
    return {"notes": len(notes), "notes_linked": len(linked & set(notes)), "edges": dict(collections.Counter(e["rel"] for e in g["edges"]))}


def chain(out, commit, n, steps, a):
    cdir = os.path.join(out, "chain-%d" % n)
    os.makedirs(cdir)
    repo = os.path.join(cdir, "repo")
    R.git(None, "clone", "-q", "--no-hardlinks", R.REPO, repo)
    R.git(repo, "checkout", "-q", commit)
    R.git(repo, "remote", "remove", "origin")
    seen_events = 0
    for i, task in enumerate(steps, 1):
        res = {"chain": n, "step": i, "task": task["id"]}
        try:
            args = ["notturno", "goal", "add", task["title"], "--desc", task["desc"]]
            for c in task["ac"]:
                args += ["--ac", c]
            cur = json.loads(R.sh(["notturno", "goal", "milestones", "--json"], cwd=repo)).get("current") or ""
            if cur:
                args += ["--milestone", cur]
            import re
            gid = re.search(r"(\S+-\d+) added", R.sh(args, cwd=repo, env=dict(os.environ, NOTTURNO_REMIND="off"))).group(1)
            R.git(repo, "add", "-A")
            R.git(repo, "commit", "-q", "-m", "trial goal %d" % i)
            base = R.git(repo, "rev-parse", "HEAD").strip()
            res["goal"], res["before"] = gid, graph_of(repo)
            # the product as it is: the project's hooks (they run in an untrusted folder too) and the reminders
            cmd = [a.claude, "-p", "Lavora su %s di questo progetto, da solo e fino in fondo, seguendo le regole del progetto. Non fare push." % gid,
                   "--allowedTools", *R.ALLOWED, "--max-turns", "90", "--output-format", "json"]
            started = datetime.datetime.now()
            p = subprocess.run(cmd, cwd=repo, capture_output=True, text=True, timeout=a.timeout * 60)
            open(os.path.join(cdir, "session-%d.json" % i), "w").write(p.stdout)
            try:
                session = json.loads(p.stdout)
            except Exception:
                session = {"is_error": True}
            res["minutes"] = round((datetime.datetime.now() - started).total_seconds() / 60, 1)
            res["report"] = (session.get("result") or "")[-1200:]
            # this session's part of the memory's log (the clone has one log for the whole chain)
            ev = list(reversed(json.loads(R.sh(["notturno", "memory", "log", "-n", "2000", "--repo", repo], env=dict(os.environ, NOTTURNO_REMIND="off")))))
            mine, seen_events = ev[seen_events:], len(ev)
            res["asked"] = [{"what": e["what"], "of": e.get("of", ""), "n": e.get("n", 0)} for e in mine if e["what"] in ("search", "related", "context", "read", "save")]
            res["graph_asked"] = sum(1 for e in mine if e["what"] in ("related", "context"))
            res["graph_answered"] = sum(1 for e in mine if e["what"] in ("related", "context") and e.get("n"))
            m = R.measure(cdir, repo, gid, base, a.config, session, a.grade)
            for k in ("cost", "status", "dod", "criteria", "notes", "notes_linked", "code_files", "linux_tests", "linux_fail", "commits", "uncommitted", "tools", "docker_runs", "memory_files_read"):
                res[k] = m.get(k)
            if m.get("uncommitted"):  # what a session left uncommitted would be the next one's: keep the chain clean
                R.git(repo, "add", "-A")
                R.git(repo, "commit", "-q", "-m", "trial: left uncommitted by step %d" % i)
            res["after"] = graph_of(repo)
        except Exception as e:
            res["failed"] = str(e)[:500]
        with open(os.path.join(out, "chain.jsonl"), "a") as f:
            f.write(json.dumps(res, ensure_ascii=False) + "\n")
        print("chain", n, "step", i, task["id"], {k: res.get(k) for k in ("status", "graph_asked", "graph_answered", "notes", "linux_tests", "minutes", "failed")}, res.get("after"), flush=True)


def summary(out):
    rows = [json.loads(l) for l in open(os.path.join(out, "chain.jsonl"))]
    lines = ["| chain | step | goal | status | Linux | asked graph | answered | searches | notes saved (linked) | notes in graph | links about / touched | min | $ |", "|---|---|---|---|---|---|---|---|---|---|---|---|---|"]
    for r in sorted(rows, key=lambda r: (r["chain"], r["step"])):
        a = r.get("after") or {}
        e = a.get("edges") or {}
        lines.append("| %s | %s | %s | %s | %s | %s | %s | %s | %s (%s) | %s | %s / %s | %s | %s |" % (
            r["chain"], r["step"], r["task"], r.get("status") or (r.get("failed") or "")[:30], r.get("linux_tests"), r.get("graph_asked"), r.get("graph_answered"),
            sum(1 for x in r.get("asked") or [] if x["what"] == "search"), len(r.get("notes") or []), r.get("notes_linked"), a.get("notes"), e.get("about"), e.get("touched"),
            r.get("minutes"), round(r.get("cost") or 0, 2)))
    text = "\n".join(lines) + "\n"
    open(os.path.join(out, "chain.md"), "w").write(text)
    return text


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--chains", type=int, default=1)
    ap.add_argument("--steps", type=int, default=0, help="only the first N goals of chain.json")
    ap.add_argument("--commit", default="HEAD")
    ap.add_argument("--out", default="")
    ap.add_argument("--timeout", type=int, default=40)
    ap.add_argument("--claude", default=os.path.expanduser("~/.claude-bin/claude") if os.path.exists(os.path.expanduser("~/.claude-bin/claude")) else "claude")
    ap.add_argument("--config", default=os.environ.get("CLAUDE_CONFIG_DIR") or os.path.expanduser("~/.claude"))
    ap.add_argument("--no-grade", dest="grade", action="store_false")
    ap.add_argument("--summary", default="")
    a = ap.parse_args()
    if a.summary:
        print(summary(a.summary))
        return
    os.environ["CLAUDE_CONFIG_DIR"] = a.config
    steps = json.load(open(os.path.join(R.HERE, "chain.json")))
    if a.steps:
        steps = steps[:a.steps]
    commit = R.git(R.REPO, "rev-parse", a.commit).strip()
    out = a.out or os.path.expanduser("~/.cache/notturno-trials/chain-" + datetime.datetime.now().strftime("%Y%m%d-%H%M"))
    os.makedirs(out, exist_ok=True)
    json.dump({"commit": commit, "notturno": R.sh(["notturno", "version"]).strip(), "started": str(datetime.datetime.now())}, open(os.path.join(out, "series.json"), "w"))
    print("chains in", out, "·", a.chains, "×", len(steps), "sessions at", commit[:7], flush=True)
    with concurrent.futures.ThreadPoolExecutor(a.chains) as ex:
        list(ex.map(lambda n: chain(out, commit, n, steps, a), range(1, a.chains + 1)))
    print(summary(out))


if __name__ == "__main__":
    main()
