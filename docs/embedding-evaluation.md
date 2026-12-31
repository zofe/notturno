# Notturno — search by meaning with a local model, evaluated

*An evaluation, 30 Dec 2026. Nothing of Notturno was changed: the trial ran in a temporary folder on the box.*
**Verified** was built or measured as said; **Hypothesis** is not checked.

The question (Felice): can [GoMLX](https://github.com/gomlx/gomlx) and [Hugot](https://github.com/knights-analytics/hugot),
which uses it as a pure Go engine, let Notturno find notes and goals by meaning and not only by shared words, also
between Italian and English? Real use to look at: [rcliao/ghost](https://github.com/rcliao/ghost), which puts this
search beside SQLite FTS5 (no license in the repository: ideas only, no code). Then Felice asked whether smaller
models exist, and wished for notes *managed* with a model, not only searched.

Background: `docs/memory-evaluation.md` found that an Italian question on English text fails in every FTS5 search
(BM25 does not translate) and suggested the other language's key words on each note; `docs/supervisor.md` compared
MemPalace (semantic, Python) with BM25 and said: revisit a search by meaning only if questions without shared words
turn out to matter.

## The libraries (verified on GitHub, 30 Dec 2026)

| | License | Latest | Notes |
|---|---|---|---|
| GoMLX | Apache-2.0 | commit 30 Dec 2026 | ML framework; its `gobackend` runs ONNX graphs in Go, no cgo. |
| Hugot | Apache-2.0 | v0.9.1, 12 Dec 2026 | Hugging Face pipelines (embeddings, classification…) on three backends: Go (always on), ONNX Runtime and XLA (both need native libraries). Text *generation* needs ONNX Runtime GenAI. Requires Go 1.27. |
| ghost | **none** | 26 Dec 2026 | Agent memory, one binary, SQLite. Hugot v0.6.4 (older than the fix of issue 154). |

**Issue 154** (memory that grows, Hugot): on the Go backend every new text length compiled and kept a new executable
(about 130 MB each); closed on 30 Oct 2026, fixed in v0.8.5 by compiling with dynamic shapes. Verified here: 100 texts
of 100 different lengths one after another, the resident memory did not grow (1.59 GB peak, 1.25 GB at the end).

## The trial (verified, this box: 2 virtual CPUs with AVX2, 3.9 GB RAM, no swap)

Hugot v0.9.1, Go 1.27.5, `CGO_ENABLED=0 go build -trimpath`. The material: Notturno's 36 notes (`backlog/memory/`) and
124 goals (`backlog/tasks/`, `backlog/completed/`), each embedded as its title plus its first 1500 characters.

### Build

- It builds with `CGO_ENABLED=0`. **Notturno with Hugot linked in: 75.9 MB against 29.9 MB (+46 MB), and no longer
  statically linked** (it needs the system's libc and libdl: Hugot always imports its CUDA bindings, which load
  libraries through `purego`). Hugot adds 21 modules and raises `go.mod` to Go 1.27 (Notturno is at 1.26).
- The models are separate downloads from Hugging Face: about **460 MB** each in float32.

### Memory and speed of a transformer model (Hugot, Go backend)

| Model (ONNX) | File | Resident memory | 20 words | 120 words | 400 words |
|---|---|---|---|---|---|
| `paraphrase-multilingual-MiniLM-L12-v2`, float32 | 458 MB | 1.6 GB (1.0 GB with `GOMEMLIMIT`, peak 1.4) | 170 ms | 828 ms | 3.3 s |
| the same, built with `GOEXPERIMENT=simd` | | the same | **19 ms** | **61 ms** | **216 ms** |
| `multilingual-e5-small`, float32, simd | 465 MB | 1.0–1.6 GB | 19 ms | 60 ms | 210 ms |
| `multilingual-e5-small`, int8 (`qint8_avx512_vnni`), simd | 118 MB | 0.5–0.6 GB | 271 ms | 1.4 s | 5.1 s |
| `paraphrase-multilingual-MiniLM-L12-v2`, uint8 (`quint8_avx2`), simd | 118 MB | 0.5–0.6 GB | 2.7 s | 13.9 s | 43 s |
| `multilingual-e5-small`, float16 (`O4`) | 235 MB | — | fails to compile in the Go backend | | |

Loading a model takes 0.7–1.9 s. Embedding the 160 notes and goals: about 40 s with float32 and simd, 8 minutes with
int8. `notturno serve` uses 42 MB today.

So the int8 files halve the memory but run 5 to 50 times slower here (**hypothesis**: the Go backend's integer
matrix product has no SIMD path yet), and float16 does not run.

### A static model: no transformer at all

[Model2Vec](https://github.com/MinishLab/model2vec) models (`minishlab/potion-multilingual-128M`, MIT) are a table of
one vector per token, distilled from a transformer (here from `bge-m3`): a text's vector is the average of its tokens'
vectors. Hugot cannot load its ONNX file ("input offsets not recognized"), so the probe does it in about 150 lines of
plain Go: the tokenizer of `gomlx/go-huggingface` (`hftokenizer`, reading `tokenizer.json`) and the table read from
`model.safetensors`, kept as int8 with one scale per row.

- **Binary**: 7.5 MB for the whole probe (an empty Go program is 2.3 MB), **statically linked**, 7 modules.
- **Memory**: 290–390 MB resident (the table is 500,353 tokens × 256: 128 MB as int8; most of the rest is the
  parsed `tokenizer.json`).
- **Speed**: 0.05 ms for 5 words, 0.2 ms for 20, 5 ms for 120, 20 ms for 400; the 160 notes and goals in 2.4 s;
  loading 2 s.
- **Download**: 512 MB of float32 (the safetensors file); 128 MB if stored as int8 (**hypothesis**: not built as a file).

### Does it find what the current search does not?

18 questions, 9 in English and 9 in Italian, rephrased on purpose with words that are not in the note or goal
(notes are in Italian). Counted: the expected note or goal among the first 5. The current search is
`notturno memory search`, counting only its note and goal results (it also returns documents, which the models did
not index), so it is favoured.

| Search | Found |
|---|---|
| Current (FTS5, BM25) | 6 of 18 |
| MiniLM multilingual, float32 | 11 |
| e5 multilingual, float32 | 12 |
| e5 multilingual, int8 | 13 |
| **Static (potion multilingual), int8** | **12** |

- Found only by the models, for example: "un filmato per far conoscere il progetto" → TASK-16 *video promozionale*;
  "why can't runs read the conversation transcripts" → the Italian note on runs and conversation files; "refuse a new
  goal when too many are outside any milestone" → the note on the brake.
- Missed by all: "quanta memoria ha la macchina sempre accesa", "strumento in Python per ricordare le conversazioni,
  scartato" (MemPalace), "la chiave segreta non deve comparire tra gli argomenti del processo". The current search
  finds "how much RAM…" (third), the models do not.
- Exact names (`byFolder`, `RawWrite`, `iframe`): found first by both. "TASK-57 lock": BM25 first, e5 missed it.
- **Scores**: e5's top results all fall in 0.79–0.85 and the median of all pairs is 0.87, so a threshold for
  "nothing relevant" is hard; the static model spreads them (median of all pairs 0.56, the closest pairs 0.86–0.95).

These are questions written by someone who knew where the answer was, and avoided its words on purpose: they show
the kind of question the models answer, not how often such questions come.

### Look-alikes

The closest pairs among the 160, with e5 and with the static model, are real relations: first a note and the one that
replaced it (written in different words), then twin goals (TASK-117 and 119 on notes not rewritten; TASK-43 and 44 on
compaction; TASK-29 and 31 on Approve and Answer from the card; with e5 also the milestone note and TASK-36). Today
`Similar` (`internal/backlog/tidy.go`) compares the words of titles, and the save's look-alikes compare words.

## From ghost (ideas only)

- Hybrid retrieval: FTS5, a `LIKE` pass and the vectors merged by Reciprocal Rank Fusion (k = 20), then a light rerank;
  an optional local cross-encoder.
- The model downloaded on first use; English MiniLM by default, multilingual as an option after measuring that the
  English model bridged languages 1 time in 20.
- Texts cut into 1024-character pieces; vectors off in the tests, so they need no download.
- Lifecycle without an LLM (`ghost reflect`: promote, decay, link similar, prune).

## Hypotheses (not tried)

- In the command line (`notturno memory search`, a process per call) a transformer model would cost its load and its
  memory at every call; it fits only in `notturno serve`. The static model loads in 2 s and could be kept by `serve`
  too.
- Merging BM25 and the vectors (RRF) would keep the strengths of both: on these 18 questions, either one finds 13.
- Pruning the static table to the tokens of Italian and English would cut its size and memory further.
- `GOEXPERIMENT=simd` is an experiment: its gain on Apple chips and on Windows is not known.
- Dropping Hugot and using GoMLX's packages directly might give back a static binary; with the static model it is
  not needed.
- A local *generative* model (to write or merge notes) is out of reach here: Hugot needs ONNX Runtime GenAI for it
  (native libraries, not pure Go), and this box has no GPU and 3.9 GB of memory.

## What a model could do for the notes, beyond search

With vectors (no AI service, no tokens):
1. At save: the look-alike notes in either language, so a note is replaced (`--supersedes`) instead of duplicated.
2. On the board: the goals that look like a new one, by meaning and across languages, beside the words of `Similar`.
3. Notes linked to the goals and files they talk about even when they do not name them.
4. Groups of notes on one theme, as candidates for a review like the one that took 56 notes to 18 (TASK-106).

With Claude, which Notturno already runs: a review of the memory where the vectors pick the candidate groups
(near-duplicates, notes close to a closed goal, old notes close to a newer one) and Claude reads only those and
proposes *merge*, *replace* or *retire*, which the owner accepts on the Memory page. The vectors keep the tokens
small; the decision stays the owner's, as for constraints.

## Conclusion

- **Hugot in the binary: not worth it.** The gain in retrieval is real, but it costs +46 MB, a binary no longer
  static, Go 1.27, 21 modules, a 460 MB download and about 1 GB of memory held (0.5 GB with int8, too slow here).
- **A static multilingual model is worth a goal.** Same retrieval as e5 on this trial, a static binary, about
  5 MB of code, 0.3–0.4 GB of memory, milliseconds per text, scores that allow a threshold. It needs only the
  tokenizer package of `go-huggingface` (a new dependency, Apache-2.0, to approve) and a model downloaded on first use
  (a large file, against "nothing but the files it prepares": also to decide).
- First step, if approved: vectors beside the FTS5 index (merged by RRF), and the look-alikes at save and on the
  board; the memory review by Claude after, measured.

## Not verified

18 questions on one project, one run each; written by the person who knew the answers. Not tried: RRF merging, a
pruned table, the static model on a Mac or Windows, any model inside a real agent run, the static model's other
sizes (`potion-base-8M` is English only).

## Measured on real searches (31 Dec 2026, on the Mac)

What was missing above: searches written by agents that did not know the answer. Two sets, the static model
(`potion-multilingual-128M`) against the search as it is, on the notes only.

**Set A: the December trials** (`trials/memory`, series Usefulness 1, Touch 1 and 2). 73 sessions on three tasks whose
needed notes are known; the agents' own searches are in the memory logs of each clone: 51 searches (34 distinct) in
33 sessions; 28 sessions with the notes present never searched.

| the needed note is… | first | in the first 3 | in the first 5 |
|---|---|---|---|
| as the agent sees it today (first 8 results, notes, goals and documents) | 32 | 42 | 42 |
| today's search, notes only | 34 | 45 | 45 |
| static model, notes only | 36 | 46 | 50 |
| the two merged (RRF) | 43 | 49 | 50 |

of 51. What today's search misses: a question in English for a note in Italian (`code block language`), and a word
the note does not have (`lavagna documenti board`). What the model misses or ranks low: `filtro documenti recenti`
(fifth), `blocco codice documenti` (not in the first ten).

Did the misses matter? In the 4 sessions with a search that missed, the agent opened the needed note all the same
(from the list it gets at the start, or with another search), and 3 of 4 respected it; the one that did not had read
it. With the notes present the needed note was opened in 57 sessions of 61, searched or not.

**Set B: the 13 searches made while really working on Notturno** (22-28 Dec, from the conversations; no known
answer, judged by reading the first three results). The model is not better, and for one-word or jargon searches it
is worse: `compattazione`, `release`, `pending`, `nota testo originale sorgente` get the right note from today's
search and unrelated notes from the model, with low scores (0.2-0.3). It always answers something: for `deploy`,
which no note is about, it returns three notes at 0.27 where today's search rightly returns none.

**Conclusion.** Merged with today's search the model would raise the needed note in the first three from 42-45 to 49
of 51 on descriptive, several-word searches, mostly across languages. It did not change what the agents did, because
they reach the notes from the start list; and on the short searches of real work it adds noise unless a threshold
cuts it. Not worth a new dependency and a downloaded model now. If searches across languages become common, the way
is the merged ranking with a threshold, never the model alone.

Limits: three tasks and five needed notes in set A; set B is 13 searches judged by one reader, on today's notes and
not on those of the day; neither set has searches by people.
