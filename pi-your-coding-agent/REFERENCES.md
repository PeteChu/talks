# References & Source Material

> Resource file for crafting the "Pi YOUR Coding Agent" presentation. Organized by outline section.

---

## Table of Contents

1. [Hook: Why Most Coding Agents Dictate Your Workflow](#1-hook)
2. [What is a Coding Agent?](#2-what-is-a-coding-agent)
3. [Introducing Pi Coding Agent](#3-introducing-pi)
4. [How Pi Works](#4-how-pi-works)
5. [How Pi Differs from Other Agents](#5-how-pi-differs)
6. [Key Features](#6-key-features)
7. [Social Proof & Community Feedback](#7-social-proof--community-feedback)
8. [Author & Origin Story](#8-author--origin-story)

---

## 1. Hook

### The Problem with "One Size Fits All" Agents

> "The model's attention is finite. Your instructions aren't competing with a few sensible defaults — they're competing with thousands of tokens of product logic you didn't write and don't need. And they're losing."
>
> — Mansoor Majeed, [Why I switched from Claude Code to Pi](https://blog.esc.sh/claude-code-to-pi/)

**Key stat:** Claude Code's system prompt is ~20k tokens before your first message. Pi's is ~1000 tokens.

**Anthropic's own postmortem (April 23, 2026):** Three separate product-layer changes — a reasoning effort downgrade, a session-clearing bug, and a **system prompt tweak** — compounded into weeks of erratic behavior. The model wasn't the problem. The harness was. The API was unaffected the entire time.

> Source: [Anthropic April 23 Postmortem](https://www.anthropic.com/engineering/april-23-postmortem)

---

## 2. What is a Coding Agent?

**Definition:** A coding agent harness wraps around an LLM, handling tool calls, memory/context, file operations, and the agent loop (prompt → LLM response → tool execution → repeat).

**Analogy (from XDA article):** "It's not that far off an IDE in practice."

**Key components of any coding agent:**

- System prompt (instructions to the model)
- Tool set (file I/O, shell execution, etc.)
- Session/context management
- Provider/model integration

**Source:** [XDA - Why I replaced Claude Code and OpenCode with Pi](https://www.xda-developers.com/replaced-claude-code-and-opencode-with-pi/)

---

## 3. Introducing Pi

### Tagline

> "Adapt pi to your workflows, not the other way around."

### Elevator Pitch

Pi is an open-source, minimal terminal coding agent harness. It ships with 4 tools (read, write, edit, bash), a system prompt under 1,000 tokens, and no MCP, no sub-agents, no permission popups. Everything else is opt-in via extensions.

### Quick Start

```bash
curl -fsSL https://pi.dev/install.sh | sh
export ANTHROPIC_API_KEY=sk-ant-...
pi
```

**Source:**

- [pi.dev](https://pi.dev)
- [GitHub README](https://github.com/badlogic/pi-mono)
- NPM: `@earendil-works/pi-coding-agent` — **477,445 downloads/month** (as of May 2026)

---

## 4. How Pi Works

### 4 Default Tools

| Tool    | Purpose                            |
| ------- | ---------------------------------- |
| `read`  | Read file contents (text + images) |
| `bash`  | Execute shell commands             |
| `edit`  | Precise text replacement in files  |
| `write` | Create or overwrite files          |

Optional: `grep`, `find`, `ls`

### Session Tree Structure

Sessions stored as JSONL with `id`/`parentId` tree structure enabling:

- **`/tree`** — Navigate to any point in session, continue from there
- **`/fork`** — Create new session from a previous message
- **`/clone`** — Duplicate current branch into new session
- **Labels** — Bookmark entries for navigation
- **Compaction** — Auto or manual context summarization

**Source:** [README - Sessions](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/README.md)

---

## 5. How Pi Differs from Other Agents

### Multi-Provider Support (30+ providers)

**Subscriptions:** Anthropic Claude Pro/Max, OpenAI ChatGPT Plus/Pro (Codex), GitHub Copilot

**API Keys:** Anthropic, OpenAI, Azure OpenAI, DeepSeek, Google Gemini, Google Vertex, Amazon Bedrock, Mistral, Groq, Cerebras, Cloudflare (AI Gateway + Workers AI), xAI, OpenRouter, Vercel AI Gateway, ZAI, OpenCode Zen/Go, Hugging Face, Fireworks, Together AI, Kimi, MiniMax, Xiaomi MiMo (3 regions)

**Source:** [docs/providers.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/providers.md)

### Minimal Core, Maximal Extensibility

| Feature               | Pi's Stance                                                               | Alternative                       |
| --------------------- | ------------------------------------------------------------------------- | --------------------------------- |
| **MCP**               | No. Build CLI tools with READMEs (Skills) or an extension for MCP support | Built-in in Claude Code, OpenCode |
| **Sub-agents**        | No. Spawn via tmux or build your own with extensions                      | Built-in plan/sub-agent modes     |
| **Permission popups** | No. Run in a container or build your own confirmation flow                | Default in Claude Code            |
| **Plan mode**         | No. Write plans to files or build with extensions                         | Built-in in many agents           |
| **Background bash**   | No. Use tmux for full observability                                       | Built-in in some agents           |

**Source:** [README - Philosophy](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/README.md)

> "No MCP. Build CLI tools with READMEs, or build an extension that adds MCP support."
> "No permission popups. Run in a container, or build your own confirmation flow with extensions inline with your environment."

### Comparison Table (from XDA)

|                   | Pi                      | OpenCode                 | Claude Code       |
| ----------------- | ----------------------- | ------------------------ | ----------------- |
| **Creator**       | Mario Zechner           | Open-source community    | Anthropic         |
| **System prompt** | <1,000 tokens           | Larger                   | ~20,000 tokens    |
| **Tools**         | 4 core + opt-in         | Claude-style + LSP + MCP | Huge built-in set |
| **Safety**        | YOLO (you're in charge) | Safer defaults           | Deny-first        |
| **Model support** | 30+ providers           | 75+ via Models.dev       | Mostly Claude     |

**Source:** [XDA - Why I replaced Claude Code and OpenCode with Pi](https://www.xda-developers.com/replaced-claude-code-and-opencode-with-pi/)

### SDK & RPC

**SDK** — Embed Pi in your own apps:

```typescript
import {
  createAgentSession,
  SessionManager,
} from "@earendil-works/pi-coding-agent";

const { session } = await createAgentSession({
  sessionManager: SessionManager.inMemory(),
});
await session.prompt("What files are in the current directory?");
```

**RPC Mode** — For non-Node.js integrations over stdin/stdout:

```bash
pi --mode rpc
```

**Real-world SDK example:** [openclaw/openclaw](https://github.com/openclaw/openclaw)

**Source:** [docs/sdk.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/sdk.md)

---

## 6. Key Features

### Skills

On-demand capability packages following the [Agent Skills standard](https://agentskills.io). A skill is a directory with `SKILL.md` + helper scripts.

**How it works (progressive disclosure):**

1. At startup, Pi extracts skill names + descriptions
2. System prompt includes available skills (small footprint)
3. When task matches, agent reads full `SKILL.md` on-demand
4. Agent follows instructions, using relative paths to scripts

**Example:**

````markdown
---
name: brave-search
description: Web search and content extraction via Brave Search API.
---

# Brave Search

## Setup

```bash
cd /path/to/brave-search && npm install
```
````

````

**Source:**
- [docs/skills.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/skills.md)
- [Agent Skills Standard](https://agentskills.io)
- [badlogic/pi-skills](https://github.com/badlogic/pi-skills) — 1,731 ⭐

### Extensions

TypeScript modules that extend Pi with anything:

```typescript
export default function (pi: ExtensionAPI) {
  pi.registerTool({ name: "deploy", ... });
  pi.registerCommand("stats", { ... });
  pi.on("tool_call", async (event, ctx) => { ... });
}
````

**What extensions can do:**

- Custom tools (or replace built-in tools)
- Sub-agents and plan mode
- Permission gates and path protection
- Custom compaction and summarization
- Custom UI components, status lines, footers
- Git checkpointing and auto-commit
- SSH and sandbox execution
- MCP server integration
- Games (yes, Doom runs in Pi)

**Source:** [docs/extensions.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/extensions.md)

### Pi Packages

Bundle and share via npm or git:

```bash
pi install npm:@foo/pi-tools
pi install git:github.com/user/repo
pi list
pi update
```

**Security note:** "Pi packages run with full system access. Review source code before installing."

**Source:** [docs/packages.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/packages.md)

---

## 7. Social Proof & Community Feedback

### Community Metrics (as of May 2026)

| Metric                    | Value                                                                  |
| ------------------------- | ---------------------------------------------------------------------- |
| **NPM monthly downloads** | 477,445                                                                |
| **pi-skills repo**        | 1,731 ⭐                                                               |
| **awesome-pi-agent**      | 932 ⭐                                                                 |
| **pi-vs-claude-code**     | 1,028 ⭐                                                               |
| **r/PiCodingAgent**       | Active subreddit                                                       |
| **Discord**               | [discord.com/invite/3cU7Bz4UPx](https://discord.com/invite/3cU7Bz4UPx) |

### Notable Community Projects

| Project                                                           | Stars    | Description                                                                       |
| ----------------------------------------------------------------- | -------- | --------------------------------------------------------------------------------- |
| [agent-of-empires](https://github.com/njbrake/agent-of-empires)   | 2,270 ⭐ | Multi-agent orchestration (Claude Code, Pi, Codex, etc.) via tmux + git worktrees |
| [pi-skills](https://github.com/badlogic/pi-skills)                | 1,731 ⭐ | Official skills: web search, browser automation, Google APIs, transcription       |
| [pi-vs-claude-code](https://github.com/disler/pi-vs-claude-code)  | 1,028 ⭐ | Comparison benchmark between Pi and Claude Code                                   |
| [overstory](https://github.com/jayminwest/overstory)              | 1,298 ⭐ | Multi-agent orchestration with pluggable adapters for Pi                          |
| [awesome-pi-agent](https://github.com/qualisero/awesome-pi-agent) | 932 ⭐   | Curated directory of Pi add-ons, tools, skills, resources                         |

### Top Reddit Posts

**r/LocalLLaMA — 495 upvotes, 207 comments:**

> "Been using PI Coding Agent with local Qwen3.6 35b for a while now and its actually insane"

**r/LocalLLM — 80 upvotes, 72 comments:**

> "Pi coding agent is amazing (or how I learned to stop worrying and leave OpenCode)"
>
> "Warning: long post ahead. On the plus side, it's completely humbling..."

**r/PiCodingAgent — 119 upvotes, 44 comments:**

> "My powerful Pi agent Setup" — showcases custom setup with extensions

**r/ClaudeCode — 43 upvotes, 40 comments:**

> "Change your coding agent to pi" — from the Claude Code subreddit itself

**r/PiCodingAgent — 36 upvotes, 30 comments:**

> "Thoughts on PI (I currently use Opencode)?" — migration discussion

**r/aiagents — 7 upvotes:**

> "I tried Pi open-source coding agent after watching Mario Zechner's talk"

### Blog Posts & Articles

#### [Why I switched from Claude Code to Pi](https://blog.esc.sh/claude-code-to-pi/) — Mansoor Majeed

> "I never have to fight with it. It does exactly what I ask it to do. It feels like a really smart tool rather than a yes-man."

Key points:

- Claude Code's ~20k token system prompt buries user instructions under product logic
- Pi's ~500 token prompt gives model attention back to your task
- Custom system prompt enforces "discussion first, code later" workflow
- Extensions for scratch workspace, split-fork, `/continue` for context management
- **"Building a frontier model is hard. Building a harness is not. Most of the problems you're hitting aren't the model — they're the harness."**

#### [A Week with My Pi Agent](https://michalvanko.dev/blog/2026-04-01-week-with-my-pi-agent) — Michal Vanko

> "Other agentic CLIs are like taxi cars... With Pi, you build your own ride."

Key points:

- Used Pi exclusively for a week without writing a single line of code manually
- Created custom `/commit` command that opens commit message in Zellij pane for review
- `/clarify` prompt template is the most powerful part of his workflow — asks agent to ask clarifying questions first
- **"I can't imagine now working without it. Once you experience this kind of boost it's unthinkable to go back."**

#### [XDA: Why I replaced Claude Code and OpenCode with Pi](https://www.xda-developers.com/replaced-claude-code-and-opencode-with-pi/) — Joe Rice-Jones

Key points:

- Pi's <1,000 token system prompt means "more thinking for your bucks"
- "Pi can create extensions for itself" — self-modifying harness
- Minimal + predictable, while still extensible
- Comparison table of Pi vs OpenCode vs Claude Code

#### [Is Pi better than Claude Code?](https://newsletter.owainlewis.com/p/is-pi-better-than-claude-code) — Owain Lewis Newsletter

#### [From Claude Code to Pi: Building an AI Agent Harness](https://www.reinforcementcoding.com/blog/from-claude-code-to-pi-building-ai-agent-harness)

### YouTube Coverage

| Video                                                                                                    | Channel    | Views  |
| -------------------------------------------------------------------------------------------------------- | ---------- | ------ |
| [The Pi Coding Agent: The ONLY REAL Claude Code COMPETITOR](https://www.youtube.com/watch?v=f8cfH5XX-XU) | IndyDevDan | 197.2K |
| [Pi Coding Agent (video)](https://www.youtube.com/watch?v=BZ0w0JhPQ9o)                                   | —          | —      |

### Hacker News

| Post                                                                                                                 | Points |
| -------------------------------------------------------------------------------------------------------------------- | ------ |
| [Show HN: Pi-hosts – Give the Pi coding agent access to your servers](https://news.ycombinator.com/item?id=47943466) | 23     |
| [Show HN: Pi-coding-agent Emacs front end](https://news.ycombinator.com/item?id=46579787)                            | 4      |
| [Parallel Pi coding agents in a sandbox](https://news.ycombinator.com/item?id=47973320)                              | 3      |

### Notable Users/Endorsers

- **Armin Ronacher** (@mitsuhiko, creator of Flask) — [Blog post about Pi](https://lucumr.pocoo.org/2026/1/31/pi/); maintains [agent-stuff](https://github.com/mitsuhiko/agent-stuff) repo with Pi extensions
- **Mansoor Majeed** — [Clawd](https://github.com/MansoorMajeed/Clawd): custom coding agent built on Pi
- **Michal Vanko** — [my-pi-agent](https://github.com/michalvankodev/my-pi-agent): personal Pi setup with custom extensions

---

## 8. Author & Origin Story

### Mario Zechner (@badlogicgames)

- Developer, coach, speaker
- Previously built [Sitegeist](https://sitegeist.ai) (browser-use agent)
- Website: [mariozechner.at](https://mariozechner.at)
- X/Twitter: [@badlogicgames](https://x.com/badlogicgames)

### Why He Built Pi

From his [blog post](https://mariozechner.at/posts/2025-11-30-pi-coding-agent/):

> "I preferred Claude Code for most of my work... Over the past few months, Claude Code has turned into a spaceship with 80% of functionality I have no use for. The system prompt and tools also change on every release, which breaks my workflows and changes model behavior. I hate that. Also, it flickers."

> "I want to inspect every aspect of my interactions with the model. Basically no harness allows that."

> "My philosophy: if I don't need it, it won't be built. And I don't need a lot of things."

### Architecture (4 packages)

1. **[@earendil-works/pi-ai](https://www.npmjs.com/package/@earendil-works/pi-ai)** — Unified LLM API (multi-provider, streaming, tool calling, context handoff)
2. **[@earendil-works/pi-agent-core](https://www.npmjs.com/package/@earendil-works/pi-agent-core)** — Agent loop (tool execution, validation, event streaming)
3. **[@earendil-works/pi-tui](https://www.npmjs.com/package/@earendil-works/pi-tui)** — Terminal UI framework (differential rendering, components)
4. **[@earendil-works/pi-coding-agent](https://www.npmjs.com/package/@earendil-works/pi-coding-agent)** — The CLI that wires it all together

### Key Blog Posts by Mario

| Post                                                            | Date       | URL                                                                                    |
| --------------------------------------------------------------- | ---------- | -------------------------------------------------------------------------------------- |
| What I learned building an opinionated and minimal coding agent | 2025-11-30 | [mariozechner.at](https://mariozechner.at/posts/2025-11-30-pi-coding-agent/)           |
| What if you don't need MCP?                                     | 2025-11-02 | [mariozechner.at](https://mariozechner.at/posts/2025-11-02-what-if-you-dont-need-mcp/) |
| Share your OSS coding agent sessions                            | —          | [X post](https://x.com/badlogicgames/status/2037811643774652911)                       |
| How I publish my pi-mono sessions (video)                       | —          | [X post](https://x.com/badlogicgames/status/2041151967695634619)                       |

### OSS Session Sharing

Pi encourages sharing coding agent sessions to improve models and evaluations:

- Tool: [badlogic/pi-share-hf](https://github.com/badlogic/pi-share-hf) — publish to HuggingFace
- Dataset: [badlogicgames/pi-mono on HuggingFace](https://huggingface.co/datasets/badlogicgames/pi-mono)

---

## Quick Reference: Pi Documentation Links

| Doc                   | Path                                                                                                                   |
| --------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| Main README           | [packages/coding-agent/README.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/README.md)       |
| Extensions API        | [docs/extensions.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/extensions.md)           |
| Skills                | [docs/skills.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/skills.md)                   |
| Pi Packages           | [docs/packages.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/packages.md)               |
| Providers             | [docs/providers.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/providers.md)             |
| Custom Models         | [docs/models.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/models.md)                   |
| Custom Providers      | [docs/custom-provider.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/custom-provider.md) |
| SDK                   | [docs/sdk.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/sdk.md)                         |
| RPC Mode              | [docs/rpc.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/rpc.md)                         |
| Keybindings           | [docs/keybindings.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/keybindings.md)         |
| Session Format        | [docs/session-format.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/session-format.md)   |
| Compaction            | [docs/compaction.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/compaction.md)           |
| Settings              | [docs/settings.md](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/settings.md)               |
| Agent Skills Standard | [agentskills.io](https://agentskills.io)                                                                               |
| Package Gallery       | [pi.dev/packages](https://pi.dev/packages)                                                                             |
| Discord               | [discord.com/invite/3cU7Bz4UPx](https://discord.com/invite/3cU7Bz4UPx)                                                 |
