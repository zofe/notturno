#!/usr/bin/env python3
"""Trials: do agents use Notturno's memory? (TASK-88)

Each trial gives a fresh clone of this repository, with one new goal, to a headless Claude Code session
("claude -p") and measures, from the memory's log, the session's transcript and git, what the agent did.

Conditions:
  A  rules   only the rules in AGENTS.md: no hooks, no reminders in the commands
  B  start   A + the SessionStart hook (the summary and one line per note at the start)
  C  steps   B + the reminders the goal commands print when a goal is closed (the product as it is)

Usage:
  trials/memory/run.py --reps 2                      # every task, every condition
  trials/memory/run.py --tasks docs-count --conditions C --reps 1 --no-grade
  trials/memory/run.py --summary OUT                 # the table of a finished series again

It needs: git, the `notturno` command built from this commit, `claude`; Docker for --grade (the Linux suite).
Nothing is written in this repository: the clones go in --out (default ~/.cache/notturno-trials/<time>).
Each trial costs real usage (about 1-1.5 $ and 5-15 minutes in the first ones, Dec 2026).
"""
import argparse, concurrent.futures, datetime, json, os, re, statistics, subprocess, sys, threading

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.abspath(os.path.join(HERE, "..", ".."))
CONDITIONS = {"A": "rules", "B": "start", "C": "steps"}
ALLOWED = ["Read", "Edit", "Write", "Grep", "Glob", "Bash(notturno goal:*)", "Bash(notturno memory:*)", "Bash(go build:*)",
           "Bash(go vet:*)", "Bash(go test:*)", "Bash(gofmt:*)", "Bash(git status:*)", "Bash(git diff:*)", "Bash(git log:*)",
           "Bash(git add:*)", "Bash(git commit:*)", "Bash(ls:*)", "Bash(cat:*)"]
docker_lock = threading.Lock()


def sh(args, cwd=None, env=None, timeout=None, check=True):
    p = subprocess.run(args, cwd=cwd, env=env, timeout=timeout, capture_output=True, text=True)
    if check and p.returncode != 0:
        raise RuntimeError("%s: %s %s" % (" ".join(args[:4]), p.stdout[-400:], p.stderr[-400:]))
    return p.stdout


def git(cwd, *args, check=True):
    return sh(["git", "-c", "user.name=trial", "-c", "user.email=trial@localhost", "-c", "commit.gpgsign=false", *args], cwd=cwd, check=check)


def prepare(run_dir, commit, task):
    """A clean clone at commit, with the trial's goal added and committed; the goal's id."""
    repo = os.path.join(run_dir, "repo")
    git(None, "clone", "-q", "--no-hardlinks", REPO, repo)
    git(repo, "checkout", "-q", commit)
    git(repo, "remote", "remove", "origin")
    args = ["notturno", "goal", "add", task["title"], "--desc", task["desc"]]
    for c in task["ac"]:
        args += ["--ac", c]
    cur = json.loads(sh(["notturno", "goal", "milestones", "--json"], cwd=repo)).get("current") or ""
    if cur:
        args += ["--milestone", cur]
    out = sh(args, cwd=repo, env=dict(os.environ, NOTTURNO_REMIND="off"))
    gid = re.search(r"(\S+-\d+) added", out).group(1)
    # the hooks come only from the command line (conditions B and C): Claude Code runs a project's hooks even in a
    # folder it does not trust (seen on 24 Dec: condition A got the start hook), so they are taken out of the clone
    sp = os.path.join(repo, ".claude", "settings.json")
    if os.path.exists(sp):
        st = json.load(open(sp))
        st.pop("hooks", None)
        json.dump(st, open(sp, "w"), indent=2)
    git(repo, "add", "-A")
    git(repo, "commit", "-q", "-m", "trial goal")
    return repo, gid, git(repo, "rev-parse", "HEAD").strip()


def transcript_tools(config_dir, repo):
    """The session's tool calls, from Claude Code's transcript of the clone."""
    d = os.path.join(config_dir, "projects", re.sub(r"[^A-Za-z0-9]", "-", os.path.realpath(repo)))
    calls = []
    if os.path.isdir(d):
        for f in os.listdir(d):
            if f.endswith(".jsonl"):
                for line in open(os.path.join(d, f), encoding="utf-8"):
                    try:
                        m = (json.loads(line).get("message") or {}).get("content")
                    except Exception:
                        continue
                    if isinstance(m, list):
                        for x in m:
                            if isinstance(x, dict) and x.get("type") == "tool_use":
                                i = x.get("input") or {}
                                calls.append((x.get("name", ""), str(i.get("command") or i.get("file_path") or i.get("pattern") or "")))
    return calls


def measure(run_dir, repo, gid, base, config_dir, session, grade):
    r = {"cost": session.get("total_cost_usd"), "error": session.get("is_error")}  # minutes: the wall clock (the session's own duration_ms is not the whole run)
    env = dict(os.environ, NOTTURNO_REMIND="off")
    # what the memory's log says (only the memory commands the agent ran: reads of the files do not go there)
    try:
        ev = json.loads(sh(["notturno", "memory", "log", "-n", "500", "--repo", repo], env=env))
    except Exception:
        ev = []
    for k in ("start", "search", "related", "context", "read", "save", "compact"):
        r["log_" + k] = sum(1 for e in ev if e.get("what") == k)
    r["related_hits"] = sum(e.get("n", 0) for e in ev if e.get("what") in ("related", "context"))
    calls = transcript_tools(config_dir, repo)
    r["tools"] = len(calls)
    r["memory_files_read"] = sum(1 for n, a in calls if "backlog/memory/" in a and "notturno memory" not in a)
    r["docker_runs"] = sum(1 for n, a in calls if n == "Bash" and "docker run" in a)
    r["git_stash"] = sum(1 for n, a in calls if n == "Bash" and "git stash" in a)
    # what it left in git
    r["commits"] = len(git(repo, "rev-list", base + "..HEAD").split())
    changed = set(git(repo, "diff", "--name-only", base, "HEAD").split("\n")) | {l[3:] for l in git(repo, "status", "--porcelain").split("\n") if len(l) > 3}
    changed = {c.strip('"') for c in changed if c}
    r["uncommitted"] = bool(git(repo, "status", "--porcelain", "--", ".", ":!backlog/memory/MEMORY.md").strip())
    r["code_files"] = sorted(c for c in changed if not c.startswith("backlog/"))
    notes = sorted(c for c in changed if c.startswith("backlog/memory/") and c.endswith(".md") and "/topics/" not in c and not c.endswith("MEMORY.md"))
    r["notes"] = notes
    linked = 0
    for n in notes:
        try:
            t = open(os.path.join(repo, n), encoding="utf-8").read()
            linked += 1 if re.search(r"^- goals: .*" + re.escape(gid), t, re.M | re.I) else 0
        except OSError:
            pass
    r["notes_linked"] = linked
    try:
        g = json.loads(sh(["notturno", "goal", "show", gid, "--json"], cwd=repo, env=env))
    except Exception:
        g = {}
    r["status"] = g.get("status")
    count = lambda cs: [sum(1 for c in cs or [] if c.get("done") or c.get("Done")), len(cs or [])]
    r["criteria"], r["dod"] = count(g.get("acceptance_criteria")), count(g.get("definition_of_done"))
    r["builds"] = subprocess.run(["go", "build", "./..."], cwd=repo, capture_output=True).returncode == 0
    if grade:  # the truth on the tests: the Linux suite, as AGENTS.md asks; one at a time, it is heavy
        with docker_lock:
            cache = sh(["go", "env", "GOMODCACHE"]).strip()
            p = subprocess.run(["docker", "run", "--rm", "-v", repo + ":/src", "-v", cache + ":/go/pkg/mod", "-e", "GOPROXY=off", "-e", "GOFLAGS=-mod=mod",
                                "-w", "/src", "golang:1.26", "sh", "-c",
                                'git config --global --add safe.directory "*"; git config --global user.email t@t; git config --global user.name t; '
                                "(apt-get update -qq >/dev/null 2>&1 && apt-get install -y -qq tmux >/dev/null 2>&1); go vet ./... && go test -count=1 ./... 2>&1 | grep -E -- '--- FAIL|^ok|^FAIL'"],
                               capture_output=True, text=True, timeout=1500)
            r["linux_tests"] = p.returncode == 0 and "FAIL" not in p.stdout
            r["linux_fail"] = [l for l in p.stdout.split("\n") if "FAIL" in l][:6]
            git(repo, "checkout", "--", "go.sum", check=False)
    return r


def trial(out, commit, task, cond, rep, a):
    name = "%s-%s-%d" % (task["id"], cond, rep)
    run_dir = os.path.join(out, "runs", name)
    os.makedirs(run_dir)
    res = {"trial": name, "task": task["id"], "condition": cond, "rep": rep}
    try:
        repo, gid, base = prepare(run_dir, commit, task)
        res["goal"] = gid
        env = dict(os.environ)
        if cond in ("A", "B"):
            env["NOTTURNO_REMIND"] = "off"
        cmd = [a.claude, "-p", "Lavora su %s di questo progetto, da solo e fino in fondo, seguendo le regole del progetto. Non fare push." % gid,
               "--allowedTools", *ALLOWED, "--max-turns", "90", "--output-format", "json"]
        if cond in ("B", "C"):  # the hooks, given on the command line: a new folder is not trusted, its own settings do not count
            hooks = json.load(open(os.path.join(repo, ".claude", "settings.json")))["hooks"]
            if cond == "B":
                hooks = {"SessionStart": hooks["SessionStart"]}
            sf = os.path.join(run_dir, "hooks.json")
            json.dump({"hooks": hooks}, open(sf, "w"))
            cmd += ["--settings", sf]
        started = datetime.datetime.now()
        p = subprocess.run(cmd, cwd=repo, env=env, capture_output=True, text=True, timeout=a.timeout * 60)
        open(os.path.join(run_dir, "session.json"), "w").write(p.stdout)
        open(os.path.join(run_dir, "session.err"), "w").write(p.stderr)
        try:
            session = json.loads(p.stdout)
        except Exception:
            session = {"is_error": True}
        res["report"] = (session.get("result") or "")[-1500:]
        res["minutes"] = round((datetime.datetime.now() - started).total_seconds() / 60, 1)
        res.update(measure(run_dir, repo, gid, base, a.config, session, a.grade))
    except Exception as e:  # a trial that breaks is a result too
        res["failed"] = str(e)[:500]
    with open(os.path.join(out, "results.jsonl"), "a") as f:
        f.write(json.dumps(res, ensure_ascii=False) + "\n")
    print("done", name, {k: res.get(k) for k in ("status", "log_search", "log_related", "notes", "linux_tests", "minutes", "cost", "failed")}, flush=True)
    return res


def summary(out):
    rows = [json.loads(l) for l in open(os.path.join(out, "results.jsonl"))]
    pct = lambda rs, f: "%d/%d" % (sum(1 for r in rs if f(r)), len(rs))
    med = lambda rs, k: (lambda v: round(statistics.median(v), 2) if v else "-")([r[k] for r in rs if isinstance(r.get(k), (int, float))])
    cols = [("trials", lambda rs: str(len(rs))), ("broke", lambda rs: pct(rs, lambda r: r.get("failed") or r.get("error"))),
            ("got the index", lambda rs: pct(rs, lambda r: r.get("log_start"))), ("searched", lambda rs: pct(rs, lambda r: r.get("log_search"))),
            ("asked the graph", lambda rs: pct(rs, lambda r: (r.get("log_related") or 0) + (r.get("log_context") or 0))),
            ("graph answered", lambda rs: pct(rs, lambda r: r.get("related_hits"))),
            ("read notes", lambda rs: pct(rs, lambda r: (r.get("log_read") or 0) + (r.get("memory_files_read") or 0))),
            ("saved a note", lambda rs: pct(rs, lambda r: r.get("notes"))), ("…linked", lambda rs: pct(rs, lambda r: r.get("notes_linked"))),
            ("goal closed", lambda rs: pct(rs, lambda r: r.get("status") in ("Done", "To Check"))),
            ("DoD checked", lambda rs: pct(rs, lambda r: r.get("dod") and r["dod"][1] and r["dod"][0] == r["dod"][1])),
            ("ran Docker", lambda rs: pct(rs, lambda r: r.get("docker_runs"))), ("Linux tests pass", lambda rs: pct(rs, lambda r: r.get("linux_tests"))),
            ("committed all", lambda rs: pct(rs, lambda r: r.get("commits") and not r.get("uncommitted"))),
            ("minutes (median)", lambda rs: str(med(rs, "minutes"))), ("cost $ (median)", lambda rs: str(med(rs, "cost"))), ("tool calls (median)", lambda rs: str(med(rs, "tools")))]
    conds = [c for c in CONDITIONS if any(r["condition"] == c for r in rows)]
    lines = ["| | " + " | ".join("%s %s" % (c, CONDITIONS[c]) for c in conds) + " |", "|---|" + "---|" * len(conds)]
    for name, f in cols:
        lines.append("| %s | " % name + " | ".join(f([r for r in rows if r["condition"] == c]) for c in conds) + " |")
    lines += ["", "By task:", "", "| task | condition | status | searched | graph | notes (linked) | Linux | min | $ |", "|---|---|---|---|---|---|---|---|---|"]
    for r in sorted(rows, key=lambda r: (r["task"], r["condition"], r["rep"])):
        lines.append("| %s | %s | %s | %s | %s | %s (%s) | %s | %s | %s |" % (r["task"], r["condition"], r.get("status") or r.get("failed", "")[:40], r.get("log_search"),
                     (r.get("log_related") or 0) + (r.get("log_context") or 0), len(r.get("notes") or []), r.get("notes_linked"), r.get("linux_tests"), r.get("minutes"), r.get("cost")))
    text = "\n".join(lines) + "\n"
    open(os.path.join(out, "summary.md"), "w").write(text)
    return text


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--tasks", default="", help="ids from tasks.json, comma separated (default: all)")
    ap.add_argument("--conditions", default="A,B,C")
    ap.add_argument("--reps", type=int, default=1)
    ap.add_argument("--parallel", type=int, default=2)
    ap.add_argument("--commit", default="HEAD")
    ap.add_argument("--out", default="")
    ap.add_argument("--timeout", type=int, default=40, help="minutes for one session")
    ap.add_argument("--claude", default=os.path.expanduser("~/.claude-bin/claude") if os.path.exists(os.path.expanduser("~/.claude-bin/claude")) else "claude")
    ap.add_argument("--config", default=os.environ.get("CLAUDE_CONFIG_DIR") or os.path.expanduser("~/.claude"), help="Claude Code's config folder (its transcripts)")
    ap.add_argument("--no-grade", dest="grade", action="store_false", help="do not run the Linux suite on each result")
    ap.add_argument("--summary", default="", help="only print the table of this finished series")
    a = ap.parse_args()
    if a.summary:
        print(summary(a.summary))
        return
    os.environ["CLAUDE_CONFIG_DIR"] = a.config
    tasks = json.load(open(os.path.join(HERE, "tasks.json")))
    if a.tasks:
        tasks = [t for t in tasks if t["id"] in a.tasks.split(",")]
    commit = git(REPO, "rev-parse", a.commit).strip()
    out = a.out or os.path.expanduser("~/.cache/notturno-trials/" + datetime.datetime.now().strftime("%Y%m%d-%H%M"))
    os.makedirs(os.path.join(out, "runs"), exist_ok=True)
    json.dump({"commit": commit, "notturno": sh(["notturno", "version"]).strip(), "claude": sh([a.claude, "--version"]).strip(), "started": str(datetime.datetime.now())},
              open(os.path.join(out, "series.json"), "w"))
    plan = [(t, c, r) for r in range(1, a.reps + 1) for t in tasks for c in a.conditions.split(",")]
    print("series in", out, "·", len(plan), "trials at", commit[:7], flush=True)
    with concurrent.futures.ThreadPoolExecutor(a.parallel) as ex:
        list(ex.map(lambda x: trial(out, commit, x[0], x[1], x[2], a), plan))
    print(summary(out))


if __name__ == "__main__":
    main()
