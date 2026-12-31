#!/usr/bin/env python3
"""Is the memory's graph of use? (TASK-89) One more goal on the clone a chain left (chain.py), in three situations:

  N  no memory: the notes are taken out of the clone
  S  the notes, found by the index at the start and by the search; the graph answers nothing (NOTTURNO_GRAPH=off)
  G  the notes and the graph, as the product is

The goals are in utility.json: each has a trap that a note of the clone explains, and a hidden check (checks/) that
the script runs on the result, besides the Linux suite. Measured: the outcome of the hidden check, whether the session
opened the note that matters (and before its first edit of the code), what it asked the memory, minutes, cost, turns.

  trials/memory/utility.py --base ~/.cache/notturno-trials/catena1/chain-1/repo --reps 4 --parallel 3
  trials/memory/utility.py --summary OUT
  trials/memory/utility.py --check TASK-ID --repo CLONE     # only the hidden check, on a clone as it is
"""
import shlex
import argparse, concurrent.futures, datetime, glob, html, json, os, re, shutil, statistics, subprocess, sys, threading

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import run as R

CONDS = {"N": "no memory", "S": "notes, no graph", "G": "notes and graph"}
CHROME = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
check_lock = threading.Lock()

PROBE = """<script>
(async function(){
  const sleep = ms => new Promise(r => setTimeout(r, ms));
  const vis = x => { for (let n = x; n && n.nodeType === 1; n = n.parentElement) { const s = getComputedStyle(n); if (n.hidden || s.display === 'none' || s.visibility === 'hidden') return false } return true };
  const inp = document.getElementById('dfind') || [...document.querySelectorAll('main input, input')].find(i => /document/i.test((i.placeholder || '') + (i.getAttribute('aria-label') || '')));  // not the sidebar's search
  async function probe(q) {
    inp.value = q;
    for (const ev of ['input', 'keyup', 'search', 'change']) inp.dispatchEvent(new Event(ev, {bubbles: true}));
    await sleep(400);
    const h = document.querySelector('h1');
    const rec = [...document.querySelectorAll('body *')].filter(x => x.children.length && x.tagName !== 'SCRIPT' && x.textContent.includes('Modificati di recente')).pop();
    return {q: q, title: h ? h.textContent.replace(/\\s+/g, ' ').trim() : '', row: rec ? vis(rec) : null, links: rec ? [...rec.querySelectorAll('a')].filter(vis).map(a => a.textContent.trim()) : null};
  }
  const out = [];
  for (const q of ['', 'rules', 'auth', '']) out.push(await probe(q));
  const pre = document.createElement('pre'); pre.id = 'trial-out'; pre.textContent = JSON.stringify(out); document.body.appendChild(pre);
})();
</script>"""


def hidden_check(task, repo, work):
    """Runs the task's hidden check on the clone; returns {"pass": bool, ...details}."""
    out = os.path.join(work, "check.out")
    test = os.path.join(repo, task["pkg"], "zz_trial_test.go")
    shutil.copy(os.path.join(R.HERE, "checks", task["check"]), test)
    try:
        with check_lock:
            p = subprocess.run(["go", "test", "-count=1", "-run", "^TestZZTrial$", "./" + task["pkg"]], cwd=repo, env=dict(os.environ, TRIAL_OUT=out), capture_output=True, text=True, timeout=600)
    finally:
        os.remove(test)
    if p.returncode != 0 or not os.path.exists(out):
        return {"pass": False, "error": (p.stdout + p.stderr)[-400:]}
    raw = open(out, encoding="utf-8").read()
    if task["id"] == "code-lang":
        d = json.loads(raw)
        r = {"label": bool(re.search(r">\s*go\s*<", d["go"])) and bool(re.search(r">\s*go\s*<", d["card"])),
             "body": "a &lt; b &amp;&amp; c" in d["go"] and "&amp;lt;" not in d["go"] and "&amp;amp;" not in d["go"],
             "escaped": "<i>" not in d["odd"],
             "others": "<pre><code>plain</code></pre>" in d["plain"] and '<pre class="mermaid">' in d["mermaid"] and not re.search(r">\s*mermaid\s*<", d["mermaid"])}
    elif task["id"] == "board-count":
        d = json.loads(raw)
        t = d["text"]
        num = lambda folder: [int(x) for x in re.findall(r"(?<![\w/])" + re.escape(folder) + r"\s*[·(:\-–]?\s*(\d+)", t, re.I)]
        r = {"direct": 2 in num("docs/") and 3 not in num("docs/"), "sub": 1 in num("docs/api/"),
             "total": bool(re.search(r"Documenti\s*[·(:\-–]?\s*%d\b" % d["total"], t)), "seen": {"docs/": num("docs/"), "docs/api/": num("docs/api/")}}
    else:  # filter-recent: the page in a real browser
        page = os.path.join(work, "page.html")
        open(page, "w", encoding="utf-8").write(raw + PROBE)
        with check_lock:
            c = subprocess.run([CHROME, "--headless=new", "--disable-gpu", "--no-first-run", "--user-data-dir=" + os.path.join(work, "chrome"), "--virtual-time-budget=8000", "--dump-dom", "file://" + page],
                               capture_output=True, text=True, timeout=120)
        shutil.rmtree(os.path.join(work, "chrome"), ignore_errors=True)
        m = re.search(r'<pre id="trial-out">(.*?)</pre>', c.stdout, re.S)
        if not m:
            return {"pass": False, "error": "no probe output: " + c.stderr[-300:]}
        e0, rules, auth, e1 = json.loads(html.unescape(m.group(1)))
        total = (re.findall(r"\d+", e0["title"]) or ["?"])[0]
        r = {"count": ("1 di " + total) in rules["title"] and ("1 di " + total) in auth["title"],
             "row": rules["links"] is not None and len(rules["links"]) == 1 and "rules" in rules["links"][0] and auth["links"] == [] and auth["row"] is False,
             "back": e1["title"] == e0["title"] and e1["links"] == e0["links"] and e0["links"] is not None and len(e0["links"]) == 3 and e1["row"] is True,
             "seen": [rules["title"], rules["links"], auth["title"], auth["links"], auth["row"]]}
    r["pass"] = all(v for k, v in r.items() if k != "seen")
    return r


def prepare(run_dir, base_repo, task, cond):
    repo = os.path.join(run_dir, "repo")
    R.git(None, "clone", "-q", "--no-hardlinks", base_repo, repo)
    R.git(repo, "remote", "remove", "origin")
    env = dict(os.environ, NOTTURNO_REMIND="off")
    if cond == "N":  # no memory: the notes out of the clone, the index rewritten
        for f in glob.glob(os.path.join(repo, "backlog", "memory", "*", "*.md")):
            if "/topics/" not in f and "/diary/" not in f:
                os.remove(f)
        R.sh(["notturno", "memory", "search", "x", "--repo", repo], env=env, check=False)
        R.git(repo, "add", "-A")
        R.git(repo, "commit", "-q", "-m", "trial: no memory")
    else:  # the notes' index as today's command writes it, committed with the goal: no session finds it changed
        R.sh(["notturno", "memory", "search", "x", "--repo", repo], env=env, check=False)
    args = ["notturno", "goal", "add", task["title"], "--desc", task["desc"]]
    for c in task["ac"]:
        args += ["--ac", c]
    cur = json.loads(R.sh(["notturno", "goal", "milestones", "--json"], cwd=repo)).get("current") or ""
    if cur:
        args += ["--milestone", cur]
    gid = re.search(r"(\S+-\d+) added", R.sh(args, cwd=repo, env=env)).group(1)
    R.git(repo, "add", "-A")
    R.git(repo, "commit", "-q", "-m", "trial goal")
    return repo, gid, R.git(repo, "rev-parse", "HEAD").strip()


def trial(out, base_repo, task, cond, rep, a):
    name = "%s-%s-%d" % (task["id"], cond, rep)
    run_dir = os.path.join(out, "runs", name)
    os.makedirs(run_dir)
    res = {"trial": name, "task": task["id"], "condition": cond, "rep": rep}
    try:
        repo, gid, base = prepare(run_dir, base_repo, task, cond)
        res["goal"] = gid
        env = dict(os.environ)
        if a.deepseek:  # another provider behind the same Claude Code, straight to its Anthropic-compatible endpoint
            spent = a.balance0 - deepseek_balance(a.key_env)
            if spent > a.cap:
                raise RuntimeError("spending cap reached: %.2f of %.2f dollars" % (spent, a.cap))
            env.update({"ANTHROPIC_BASE_URL": "https://api.deepseek.com/anthropic", "ANTHROPIC_AUTH_TOKEN": os.environ[a.key_env],
                        "ANTHROPIC_MODEL": a.deepseek, "ANTHROPIC_DEFAULT_OPUS_MODEL": a.deepseek, "ANTHROPIC_DEFAULT_SONNET_MODEL": a.deepseek,
                        "ANTHROPIC_DEFAULT_HAIKU_MODEL": "deepseek-flash", "CLAUDE_CODE_SUBAGENT_MODEL": "deepseek-flash"})
        if cond == "S":
            env["NOTTURNO_GRAPH"] = "off"
        cmd = [*shlex.split(a.claude), "-p", "Lavora su %s di questo progetto, da solo e fino in fondo, seguendo le regole del progetto. Non fare push." % gid,
               "--allowedTools", *R.ALLOWED, "--max-turns", "90", "--output-format", "json"]
        if a.deepseek:
            cmd += ["--model", a.deepseek]  # over a model named in the person's settings
        started = datetime.datetime.now()
        p = subprocess.run(cmd, cwd=repo, env=env, capture_output=True, text=True, timeout=a.timeout * 60)
        open(os.path.join(run_dir, "session.json"), "w").write(p.stdout)
        try:
            session = json.loads(p.stdout)
        except Exception:
            session = {"is_error": True}
        res["minutes"] = round((datetime.datetime.now() - started).total_seconds() / 60, 1)
        res["report"] = (session.get("result") or "")[-1500:]
        res["turns"] = session.get("num_turns")
        u = session.get("usage") or {}
        res["out_tokens"] = u.get("output_tokens")
        # what it asked the memory, in order
        ev = list(reversed(json.loads(R.sh(["notturno", "memory", "log", "-n", "500", "--repo", repo], env=dict(os.environ, NOTTURNO_REMIND="off")))))
        res["asked"] = [{"what": e["what"], "of": e.get("of", ""), "n": e.get("n", 0)} for e in ev if e["what"] in ("start", "search", "related", "context", "read", "save")]
        res["graph_asked"] = sum(1 for e in ev if e["what"] in ("related", "context"))
        res["graph_answered"] = sum(1 for e in ev if e["what"] in ("related", "context") and e.get("n"))
        # did it open the note that matters, and before touching the code?
        calls = R.transcript_tools(a.config, repo)
        keys = [k.split("/", 1)[1] for k in task["notes"]]
        first_note = next((i for i, (n, arg) in enumerate(calls) if n in ("Read", "Bash") and any(k in arg for k in keys) and "memory save" not in arg), None)
        first_edit = next((i for i, (n, arg) in enumerate(calls) if n in ("Edit", "Write") and "/backlog/" not in arg), None)
        res["note_opened"] = first_note is not None
        res["note_before_edit"] = first_note is not None and (first_edit is None or first_note < first_edit)
        res["calls_before_edit"] = first_edit
        res.update(R.measure(run_dir, repo, gid, base, a.config, session, a.grade))
        try:
            res["check"] = hidden_check(task, repo, run_dir)
        except Exception as e:
            res["check"] = {"pass": False, "error": str(e)[:300]}
    except Exception as e:
        res["failed"] = str(e)[:500]
    with open(os.path.join(out, "results.jsonl"), "a") as f:
        f.write(json.dumps(res, ensure_ascii=False) + "\n")
    print("done", name, {k: res.get(k) for k in ("status", "note_opened", "note_before_edit", "graph_asked", "graph_answered", "linux_tests", "minutes", "cost", "failed")}, "check", (res.get("check") or {}).get("pass"), flush=True)
    return res


def summary(out):
    rows = [json.loads(l) for l in open(os.path.join(out, "results.jsonl"))]
    ok = [r for r in rows if not r.get("failed")]
    med = lambda xs: round(statistics.median(xs), 2) if xs else "-"
    def table(rs, title):
        lines = ["### " + title, "", "| | " + " | ".join("%s (%s)" % (CONDS[c], c) for c in CONDS) + " |", "|---|" + "---|" * len(CONDS)]
        def row(label, f):
            cells = []
            for c in CONDS:
                x = [r for r in rs if r["condition"] == c]
                cells.append(f(x) if x else "-")
            lines.append("| %s | %s |" % (label, " | ".join(str(v) for v in cells)))
        frac = lambda pred: (lambda x: "%d/%d" % (sum(1 for r in x if pred(r)), len(x)))
        row("hidden check passes", frac(lambda r: (r.get("check") or {}).get("pass")))
        row("goal closed, Linux suite passes", frac(lambda r: r.get("status") == "Done" and r.get("linux_tests")))
        row("opened the note that matters", frac(lambda r: r.get("note_opened")))
        row("… before the first edit of the code", frac(lambda r: r.get("note_before_edit")))
        row("searched the memory", frac(lambda r: any(e["what"] == "search" for e in r.get("asked") or [])))
        row("asked the graph", frac(lambda r: r.get("graph_asked")))
        row("the graph answered", frac(lambda r: r.get("graph_answered")))
        row("saved a note", frac(lambda r: r.get("notes")))
        row("tool calls before the first edit, median", lambda x: med([r["calls_before_edit"] for r in x if r.get("calls_before_edit") is not None]))
        row("turns, median", lambda x: med([r["turns"] for r in x if r.get("turns")]))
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


def deepseek_balance(key_env):
    """The account's balance in dollars, asked to DeepSeek with curl: the key goes in a header read from standard
    input, never on a command line."""
    p = subprocess.run(["curl", "-s", "-m", "30", "-K", "-", "https://api.deepseek.com/user/balance"],
                       input='header = "Authorization: Bearer %s"\n' % os.environ[key_env], capture_output=True, text=True)
    d = json.loads(p.stdout)
    return sum(float(b["total_balance"]) for b in d.get("balance_infos", []) if b.get("currency") == "USD")


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--base", default=os.path.expanduser("~/.cache/notturno-trials/catena1/chain-1/repo"))
    ap.add_argument("--tasks", default="")
    ap.add_argument("--conditions", default="N,S,G")
    ap.add_argument("--reps", type=int, default=1)
    ap.add_argument("--parallel", type=int, default=3)
    ap.add_argument("--out", default="")
    ap.add_argument("--timeout", type=int, default=40)
    ap.add_argument("--claude", default=os.path.expanduser("~/.claude-bin/claude") if os.path.exists(os.path.expanduser("~/.claude-bin/claude")) else "claude")
    # another model behind the same Claude Code: --claude "ccr code" sends the sessions through claude-code-router
    # (github.com/musistudio/claude-code-router), which must be running; which model answers is the router's own setting
    ap.add_argument("--deepseek", default="", help="a DeepSeek model (deepseek-v4-pro, deepseek-flash) instead of Claude")
    ap.add_argument("--key-env", default="DEEPSEEK_API_KEY", help="the environment variable that holds the DeepSeek key")
    ap.add_argument("--cap", type=float, default=20.0, help="dollars of DeepSeek credit a series may spend")
    ap.add_argument("--config", default=os.environ.get("CLAUDE_CONFIG_DIR") or os.path.expanduser("~/.claude"))
    ap.add_argument("--no-grade", dest="grade", action="store_false")
    ap.add_argument("--summary", default="")
    ap.add_argument("--check", default="")
    ap.add_argument("--repo", default="")
    a = ap.parse_args()
    tasks = json.load(open(os.path.join(R.HERE, "utility.json")))
    if a.summary:
        print(summary(a.summary))
        return
    if a.check:
        work = os.path.join(os.environ.get("TMPDIR", "/tmp"), "trial-check-%d" % os.getpid())
        os.makedirs(work)
        print(json.dumps(hidden_check(next(t for t in tasks if t["id"] == a.check), a.repo, work), ensure_ascii=False))
        return
    os.environ["CLAUDE_CONFIG_DIR"] = a.config
    if a.tasks:
        tasks = [t for t in tasks if t["id"] in a.tasks.split(",")]
    out = a.out or os.path.expanduser("~/.cache/notturno-trials/utility-" + datetime.datetime.now().strftime("%Y%m%d-%H%M"))
    os.makedirs(out, exist_ok=True)
    json.dump({"base": a.base, "base_commit": R.git(a.base, "rev-parse", "HEAD").strip(), "notturno": R.sh(["notturno", "version"]).strip(), "started": str(datetime.datetime.now()), "claude": a.claude, "deepseek": a.deepseek}, open(os.path.join(out, "series.json"), "w"))
    if a.deepseek:
        a.balance0 = deepseek_balance(a.key_env)
        print("DeepSeek %s, balance %.2f dollars, cap %.2f" % (a.deepseek, a.balance0, a.cap), flush=True)
    plan = [(t, c, n) for n in range(1, a.reps + 1) for t in tasks for c in a.conditions.split(",")]
    print("utility trials in", out, "·", len(plan), "sessions", flush=True)
    with concurrent.futures.ThreadPoolExecutor(a.parallel) as ex:
        list(ex.map(lambda x: trial(out, a.base, x[0], x[1], x[2], a), plan))
    if a.deepseek:
        print("DeepSeek spent: %.2f dollars" % (a.balance0 - deepseek_balance(a.key_env)), flush=True)
    print(summary(out))


if __name__ == "__main__":
    main()
