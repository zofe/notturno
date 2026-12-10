# ☾ Notturno

**The night shift for your coding agents.** *Notturno* is Italian for "nocturnal": the work that goes on at night.

Notturno keeps [Claude Code](https://claude.com/claude-code) agents working on your projects from an always-on
Linux box. Each project wakes up on a schedule or when you write, works on its goals, and reports to its own
Telegram group. When you want, you step into the agent's very conversation from the Claude app, claude.ai/code
or a terminal, and the project waits for you.

One binary, no dependencies, a web panel and Telegram.

It puts into practice Anthropic's article [Building always-on agents](https://claude.com/it/resources/articles/building-always-on-agents):
inbox, timers, memory, permissions and outbox around Claude Code. [docs/about.md](docs/about.md) sums up the
article and the goals of the project.

> Prototype. It runs real projects, but the shape is still moving: see [docs/design.md](docs/design.md).

## How it works

```
                         memory: goals file, CLAUDE.md, the conversation
                                    ▲ reads and writes
 timer ──┐                          │
 message ┼──▶ queue (inbox) ──▶ run: claude -p ──▶ report ──▶ Telegram group (outbox)
 reply ──┘        ▲                 │                              │
                  │                 ▼ only what they allow         │
                  │      permissions: .claude/settings*.json       │
                  └──────── sleeps until the next event ◀──────────┘
```

- **Projects**: git repositories on the box, each with an owner, a goals file (`agent/goals.md`), timers and a
  Telegram group.
- **Runs**: headless `claude -p` turns that continue the project's conversation. Messages that arrive while
  it works go together into the next run. Usage limits pause the project and it retries by itself.
- **Schedule**: `every 3h`, `daily 08:00`, `every 2h 08:00-21:00`; wake-ups (⏰) and recaps to the group (📋).
- **Telegram**: one bot, one group per project. Add the bot to a group and link it from the panel. In the group:
  plain messages go to the agent, a reply to a report goes back into its conversation, and `/status`, `/run`,
  `/open`, `/stepin` (stops a run at work and opens its conversation), `/close`, `/pause`, `/resume`, `/new`
  (Italian: `/stato`, `/vai`, `/apri`, `/intervieni`, `/chiudi`…).
- **Your session**: `/open` (or 📱 in the panel) starts `claude --resume <conversation> --remote-control` in
  tmux. You find it in the Claude app (Code) and on claude.ai/code, with no VPN, and in the panel's terminal.
  The project waits until you close it, or until an hour passes with no activity.
- **States**, the same words everywhere: *idle*, *working*, *in your hands*, *usage limit*, *paused*.

## Install (prototype)

On the box (Debian/Ubuntu), as the user that will run the agents:

```bash
sudo apt -y install git tmux ttyd && sudo systemctl disable --now ttyd   # the ttyd package starts a login service: off
curl -fsSL https://claude.ai/install.sh | bash                          # Claude Code
claude auth login        # your account: needed by Remote Control (/open)
claude setup-token       # optional: a long-lived token for headless runs (put it in the env file)

GOBIN=~/.local/bin go install github.com/zofe/notturno@latest            # Go 1.22+
mkdir -p ~/.notturno && cp deploy/env.example ~/.notturno/env && chmod 600 ~/.notturno/env   # set a password
cp deploy/notturno.service ~/.config/systemd/user/
systemctl --user enable --now notturno && loginctl enable-linger $USER
```

Then open `http://<box>:8790`, add a project, and follow the Telegram page to create the bot and the groups.

Each project needs permissions for headless runs in `.claude/settings.local.json` (what the agent may do without
asking). [docs/starter.md](docs/starter.md) suggests how to prepare a repository for an agent that works alone.

## Next

SQLite store; one worker per Linux user (each person's runs, sessions and Claude login isolated); `notturno
install`; forks at a crossroads (a new project from another, its own repository and group); a terminal UI;
per-project containers. Ideas and opinions are welcome in the issues.

## License

MIT
