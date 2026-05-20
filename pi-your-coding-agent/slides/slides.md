---
theme: seriph
title: "Pi Your Coding Agent"
info: |
  A smaller core makes a more powerful agent
class: text-center
transition: slide-left
drawings:
  persist: false
duration: 20min
comark: true
---

# Pi Your Coding Agent

<div class="text-xl opacity-70 mt-4">
A smaller core makes a more powerful agent
</div>

<div class="mt-12 text-sm opacity-50">
Press Space to begin
</div>

<!--
Presenter notes:
Start with silence. Let the title slide sit for a moment before beginning.

Then set the frame:
"Most agents get powerful by adding more. Pi takes the opposite bet: make the core small, then let you shape everything around it."
-->

---

```yaml
layout: center
class: text-center
transition: fade
background: black
```

<div class="font-mono text-3xl text-green-400">
<div v-click v-motion :initial="{ x: -30, opacity: 0 }" :enter="{ x: 0, opacity: 1 }" class="py-2">read</div>
<div v-click v-motion :initial="{ x: -30, opacity: 0 }" :enter="{ x: 0, opacity: 1 }" class="py-2">bash</div>
<div v-click v-motion :initial="{ x: -30, opacity: 0 }" :enter="{ x: 0, opacity: 1 }" class="py-2">edit</div>
<div v-click v-motion :initial="{ x: -30, opacity: 0 }" :enter="{ x: 0, opacity: 1 }" class="py-2">write</div>
</div>

<!--
Presenter notes:
"This is the core surface area of Pi."
(pause — let the audience stare)
"Four primitives: read a file, run a command, edit code, write a file. Not everything Pi can ever do — just the tiny center it starts from."

"Before I argue that this is enough, let's compare it with the shape most coding agents start from."
-->

---

```yaml
layout: two-cols
transition: slide-left
```

# How Much Would You Use in Your Workflow?

<div class="font-mono text-green-400 mt-8">
<div class="text-lg font-bold mb-4">Pi</div>
<div class="text-sm opacity-70">read</div>
<div class="text-sm opacity-70">bash</div>
<div class="text-sm opacity-70">edit</div>
<div class="text-sm opacity-70">write</div>
</div>

::right::

<div class="mt-8">
<div class="text-lg font-bold mb-4">Typical Agent</div>

- MCP servers
- Sub-agent orchestration
- Permission popups
- Sandboxed runtimes
- Built-in search
- Built-in browser
- Built-in context manager
- 20 more built-in tools...

</div>

<!--
Presenter notes:
"If you use coding agents today, this probably looks familiar: MCP servers, sub-agent orchestration, permission popups, sandboxed runtimes, built-in search, built-in browser…"

"None of these are bad features. The question is: how much default surface area do you want to carry before the agent even understands your workflow?"

"Pi flips that default: start with four primitives, then add only the pieces your workflow earns."
-->

---

```yaml
layout: center
transition: fade-out
```

<div class="text-center">
<div class="font-mono text-lg text-green-400 mb-8">read · bash · edit · write</div>

<div v-click v-motion :initial="{ y: -120, opacity: 0 }" :enter="{ y: 0, opacity: 1, transition: { delay: 200 } }" class="absolute top-16 text-xl font-bold">
Skills
</div>

<div v-click v-motion :initial="{ x: 120, opacity: 0 }" :enter="{ x: 0, opacity: 1, transition: { delay: 200 } }" class="absolute right-16 text-xl font-bold">
Extensions
</div>

<div v-click v-motion :initial="{ y: 120, opacity: 0 }" :enter="{ y: 0, opacity: 1, transition: { delay: 200 } }" class="absolute bottom-16 text-xl font-bold">
Packages
</div>

<div v-click v-motion :initial="{ x: -120, opacity: 0 }" :enter="{ x: 0, opacity: 1, transition: { delay: 200 } }" class="absolute left-16 text-xl font-bold">
30+ Providers
</div>

<div v-click v-motion :initial="{ scale: 0.5, opacity: 0 }" :enter="{ scale: 1, opacity: 1 }" class="absolute bottom-5 text-sm italic opacity-70">
"A smaller core makes a more powerful agent"
</div>
</div>

<!--
Presenter notes:
"Starting small does not mean staying small. It means the center is intentionally small."

"The green core is stable. Around it are opt-in layers: Skills teach repeatable workflows, Extensions add behavior and tools, Packages share a setup, and providers or the SDK let Pi run where you need it."

"These labels are a preview. First, let's ground the idea in what every coding agent is actually doing under the hood."
-->

---

```yaml
layout: default
transition: slide-up
```

# The Agent Loop

<div class="text-center mt-8 text-lg">
<div>🧑 You type a prompt</div>
<v-click>
  <div class="text-2xl py-1">↓</div>
  <div>🧠 LLM reasons about what to do</div>
</v-click>
<v-click>
  <div class="text-2xl py-1">↓</div>
  <div>🔧 Agent calls tools</div>
</v-click>
<v-click>
  <div class="text-2xl py-1">↓</div>
  <div>🧠 LLM sees results, reasons again</div>
</v-click>
<v-click>
  <div class="text-2xl py-1">↓</div>
  <div class="font-bold text-primary">🔄 repeats until done</div>
</v-click>
</div>

<!--
Presenter notes:
"A coding agent is an LLM connected to tools in a loop. You describe what you want, the model figures out which tools to call, sees the results, and keeps going until the job is done."

"The key insight: **the model decides which tools to use and when**. You're not pressing buttons — you're having a conversation."

"So the product question becomes: what is the smallest, clearest action surface we can give the model without boxing you in?"
-->

---

```yaml
layout: statement
transition: fade-out
class: text-center
```

# There are many agent harnesses,<br />but this one is <span v-motion :initial="{ scale: 1 }" :enter="{ scale: 1.15, transition: { duration: 400 } }" class="text-primary font-extrabold">yours</span>

<p class="mt-8 text-xl opacity-70">
Pi adapts to your workflows — not the other way around.
</p>

<!--
Presenter notes:
"That's where Pi's philosophy matters: start minimal, then let you build up."

"Other agents can be customizable too, but they usually begin with a thick default workflow. Pi begins with four tools and asks: _'What else do you want?'_"

"Now let's zoom into that core before we add the optional layers back."
-->

---

```yaml
layout: default
transition: slide-left
```

# 4 Tools, Infinite Possibilities

<div class="grid grid-cols-2 gap-6 w-full max-w-2xl mx-auto mt-8">
<div class="p-6 rounded-lg border bg-gray-800/50">
<div class="font-mono text-primary text-xl mb-2">read</div>
<div class="text-sm opacity-70">Read any file — text, images, code</div>
</div>

<div class="p-6 rounded-lg border bg-gray-800/50">
<div class="font-mono text-primary text-xl mb-2">bash</div>
<div class="text-sm opacity-70">Execute any shell command</div>
</div>

<div class="p-6 rounded-lg border bg-gray-800/50">
<div class="font-mono text-primary text-xl mb-2">edit</div>
<div class="text-sm opacity-70">Make precise edits to existing files</div>
</div>

<div class="p-6 rounded-lg border bg-gray-800/50">
<div class="font-mono text-primary text-xl mb-2">write</div>
<div class="text-sm opacity-70">Create or overwrite files</div>
</div>
</div>

<div class="mt-8 text-center text-sm italic opacity-60">
"bash alone gives you git, npm, docker, curl, python… anything you can type in a terminal"
</div>

<!--
Presenter notes:
"These four tools are composable primitives. Between reading files, running commands, editing precisely, and creating new files, Pi can operate on real projects without a giant built-in toolbox."

"`bash` alone gives access to every CLI tool on your system: git, npm, docker, curl, python… anything you can type in a terminal, Pi can run."

"The point isn't that Pi should never have more tools. The point is that it doesn't need a huge default toolbox to be useful. When you do need more, you add it intentionally."

"Once actions are simple, the differentiator becomes context and recoverability. That's where the session tree comes in."
-->

---

```yaml
layout: default
transition: fade-out
```

# The Session Tree

<div class="font-mono text-sm mt-6">
<div v-click class="text-primary" v-motion :initial="{ x: -20, opacity: 0 }" :enter="{ x: 0, opacity: 1 }">main</div>
<div v-click v-motion :initial="{ x: -20, opacity: 0 }" :enter="{ x: 0, opacity: 1 }">└── Ask Pi: "Make Settings page responsive"</div>
<div v-click v-motion :initial="{ x: -20, opacity: 0 }" :enter="{ x: 0, opacity: 1 }">&nbsp;&nbsp;&nbsp;&nbsp;├── ✓ Read current component</div>
<div v-click v-motion :initial="{ x: -20, opacity: 0 }" :enter="{ x: 0, opacity: 1 }">&nbsp;&nbsp;&nbsp;&nbsp;└── ✓ Changed CSS grid <span class="text-primary">← fork point</span></div>
<div v-click v-motion :initial="{ x: -20, opacity: 0 }" :enter="{ x: 0, opacity: 1 }">&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;├── Attempt 1: "rewrite layout"</div>
<div v-click v-motion :initial="{ x: -20, opacity: 0 }" :enter="{ x: 0, opacity: 1 }">&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;│&nbsp;&nbsp;&nbsp;└── ✗ Broke desktop view</div>
<div v-click class="text-amber" v-motion :initial="{ scale: 0.8, opacity: 0 }" :enter="{ scale: 1, opacity: 1 }">&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;└── <span v-mark="{ at: 7, color: 'orange', type: 'circle' }">[fork]</span> Attempt 2: "small CSS fix" ← you are here</div>
<div v-click v-motion :initial="{ x: -20, opacity: 0 }" :enter="{ x: 0, opacity: 1 }">&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;└── ✓ Works on mobile + desktop</div>
</div>

<div v-click class="mt-6 text-center italic opacity-70" v-motion :initial="{ y: 20, opacity: 0 }" :enter="{ y: 0, opacity: 1 }">
"Like git for your conversation"
</div>

<!--
Presenter notes:
"Every Pi conversation is a **tree**, not a line. In this example, you reach a known-good point, try a big rewrite, and it breaks desktop view. Instead of starting over, you fork from the good point and try a smaller fix."

"Think of it like git for your conversation. You can label branches, summarize old ones, and navigate freely."

"That gives you recoverable context. Next, let's make context reusable across conversations — that's what Skills are for."
-->

---

```yaml
layout: two-cols
transition: slide-left
```

# Skills — Teach Pi Reusable Workflows

<h3 class="mb-4">📁 my-skill/</h3>

- 📄 SKILL.md ← instructions for the agent
- 📁 scripts/
- 📁 templates/

<div class="mt-6 p-3 rounded bg-primary/10 text-sm">
Skills implement the <strong>Agent Skills standard</strong> (agentskills.io)<br />
Write once, use everywhere
</div>

::right::

```yaml {1-4|5-7|all}
---
name: my-skill
description: What this skill does
---
# Instructions for the agent
## Setup
## Usage
```

<!--
Presenter notes:
"We just talked about context inside one conversation. A **skill** is context you can carry across conversations."

"A skill is a folder with a `SKILL.md` file. The frontmatter gives Pi a name and description; the body gives it instructions. When a task matches the description, Pi loads the skill and follows it."

"Skills can include scripts, templates, and reference docs. They use progressive disclosure: only the name and description sit in the system prompt, and the full instructions load only when needed."

"Instructions scale surprisingly far. But sometimes you don't just want to teach Pi what to do — you want to change what Pi can do. That's Extensions."
-->

---

```yaml
layout: default
transition: slide-left
```

# Extensions — Add Your Own Tools & Behavior

````md magic-move {lines: true}
```ts {1-9|3-8|4-7}
// 1st: Intercept tool calls
export default function (pi: ExtensionAPI) {
  pi.on("tool_call", async (event, ctx) => {
    if (event.input.command?.includes("rm -rf")) {
      const ok = await ctx.ui.confirm("Dangerous!", "Allow?");
      if (!ok) return { block: true };
    }
  });
}
```

```ts {10-21|all}
// 1st: Intercept tool calls
export default function (pi: ExtensionAPI) {
  pi.on("tool_call", async (event, ctx) => {
    if (event.input.command?.includes("rm -rf")) {
      const ok = await ctx.ui.confirm("Dangerous!", "Allow?");
      if (!ok) return { block: true };
    }
  });

  // 2nd: Register custom tools
  // NEW: The LLM sees this as a first-class tool
  pi.registerTool({
    name: "deploy",
    description: "Deploy to staging",
    parameters: Type.Object({ env: Type.String() }),
    async execute(_id, params) {
      return {
        content: [{ type: "text", text: `Deployed to ${params.env}!` }],
      };
    },
  });
}
```
````

<div class="mt-4 text-center text-sm italic opacity-70">
"This is how Pi stays small — you add what you need in 20 lines of TypeScript"
</div>

<!--
Presenter notes:
"Extensions are the next rung: TypeScript modules that run with full system access. They can do two powerful things."

"First, they can intercept and control tool calls. Want to block `rm -rf`? Auto-commit after every edit? Add a safety check before deployments? Hook into the `tool_call` event and you decide what happens."

"Second, they can register custom tools that the LLM can call: `deploy`, `search`, `translate` — whatever your workflow needs."

"Notice the pattern: Pi's core stays small, and extra power is an explicit choice. Once a skill or extension becomes useful beyond one person, you package it."
-->

---

```yaml
layout: default
transition: slide-up
```

# Packages — Bundle & Share

<h3 class="mb-4">Install & Share</h3>
<div class="font-mono text-sm">
<div>$ pi install npm:@company/pi-tools</div>
<div>$ pi install git:github.com/your-org/agent-config</div>
</div>

<div class="mt-6">

```json {3-7}
{
  "name": "my-team-tools",
  "pi": {
    "extensions": ["./extensions"],
    "skills": ["./skills"],
    "prompts": ["./prompts"]
  }
}
```

</div>

<div class="mt-4 text-center text-sm italic">
From "my personal agent" → "our team's agent"
</div>

<!--
Presenter notes:
"Once you've built skills and extensions, you can bundle them into a **Pi Package** and share via npm or git."

"Your team runs `pi install` and everyone gets the same tools, the same skills, and the same configuration. Project-level packages go in `.pi/settings.json` and can be committed to the repo."

"This is how you go from 'my personal agent' to 'our team's agent.'"

"Providers fit the same philosophy: Anthropic, OpenAI, Google, local models via Ollama, even custom providers. Your workflow should not be locked to one model."

"And the same agent does not have to live only in the terminal. Pi can also be embedded."
-->

---

```yaml
layout: default
transition: fade-out
```

# Embed Pi Anywhere

<div class="grid grid-cols-3 gap-8 mt-8">
<div class="p-6 rounded border text-center">
<div class="text-3xl mb-3">📦</div>
<div class="font-bold mb-1">SDK</div>
<div class="font-mono text-xs">import { createAgentSession }</div>
<div class="text-xs opacity-60 mt-2">Same process · TypeScript</div>
</div>

<div class="p-6 rounded border text-center">
<div class="text-3xl mb-3">🔌</div>
<div class="font-bold mb-1">RPC</div>
<div class="font-mono text-xs">pi --mode rpc</div>
<div class="text-xs opacity-60 mt-2">Subprocess · Any language</div>
</div>

<div class="p-6 rounded border text-center">
<div class="text-3xl mb-3">💻</div>
<div class="font-bold mb-1">CLI</div>
<div class="font-mono text-xs">pi</div>
<div class="text-xs opacity-60 mt-2">Terminal · Interactive</div>
</div>
</div>

<div
  v-click
  v-motion
  :initial="{ y: 30, opacity: 0 }"
  :enter="{ y: 0, opacity: 1 }"
  class="mt-8"
>

```ts
import {
  createAgentSession,
  SessionManager,
} from "@earendil-works/pi-coding-agent";

const { session } = await createAgentSession({
  sessionManager: SessionManager.inMemory(),
});
await session.prompt("What files are in the current directory?");
```

</div>

<!--
Presenter notes:
"Pi has a full SDK. Five lines of TypeScript and you have an agent running in your own app."

"Need something language-agnostic? RPC mode gives you a JSON protocol over stdin/stdout. Python, Go, Rust — anything that can spawn a process can drive Pi."

"Same agent. Same tools. Same skills and extensions. Just a different interface."

"At this point, the pattern should be clear: small core, optional layers, portable interface. So now the comparison becomes simple."
-->

---

```yaml
layout: default
transition: slide-up
```

# The Comparison

<table class="w-full text-sm mt-6">
<thead>
<tr>
<th></th>
<th class="text-gray-400">Typical Agent</th>
<th class="text-primary">Pi</th>
</tr>
</thead>
<tbody>
<tr>
<td>Philosophy</td>
<td>Batteries included</td>
<td>Blank canvas</td>
</tr>
<tr>
<td>Tools</td>
<td>20+ built-in</td>
<td>4 core, add your own</td>
</tr>
<tr>
<td>Extensibility</td>
<td>MCP, plugins</td>
<td>Skills, Extensions, Packages</td>
</tr>
<tr>
<td>Provider</td>
<td>1–2</td>
<td>30+</td>
</tr>
<tr>
<td>Permission</td>
<td>Built-in popups</td>
<td>Opt-in via extensions</td>
</tr>
<tr>
<td>Embedding</td>
<td>Limited</td>
<td>Full SDK + RPC</td>
</tr>
<tr>
<td>Session</td>
<td>Linear chat</td>
<td>Tree with branching</td>
</tr>
</tbody>
</table>

<div class="mt-6 text-center font-bold text-xl">
"A smaller core makes a more powerful agent,<br />because <em>you</em> decide what power means."
</div>

<!--
Presenter notes:
"I'm not here to tell you other agents are bad. They're great — especially if their built-in workflow matches yours."

"Pi is for when you want defaults you can replace: your model, your tools, your guardrails, your team setup, or even your own product integration."

"This is the thesis we've been building toward: **a smaller core makes a more powerful agent**, because _you_ decide what power means."

"Let's compress that into three things to remember."
-->

---

```yaml
layout: center
transition: slide-up
class: text-center
```

# Three Things to Remember

<div class="text-left max-w-xl mx-auto">
  <div
    v-click
    v-motion
    :initial="{ x: -50, opacity: 0 }"
    :enter="{ x: 0, opacity: 1 }"
    class="mb-8"
  >
    <div class="text-6xl font-bold text-primary opacity-30">1</div>
    <div class="text-xl font-bold">Pi starts with 4 tools</div>
    <div class="text-sm opacity-60">
      And that's a feature, not a limitation
    </div>
  </div>

  <div
    v-click
    v-motion
    :initial="{ x: -50, opacity: 0 }"
    :enter="{ x: 0, opacity: 1, transition: { delay: 100 } }"
    class="mb-8"
  >
    <div class="text-6xl font-bold text-primary opacity-30">2</div>
    <div class="text-xl font-bold">Skills → Extensions → Packages</div>
    <div class="text-sm opacity-60">From personal to team-scale</div>
  </div>

  <div
    v-click
    v-motion
    :initial="{ x: -50, opacity: 0 }"
    :enter="{ x: 0, opacity: 1, transition: { delay: 100 } }"
    class="mb-8"
  >
    <div class="text-6xl font-bold text-primary opacity-30">3</div>
    <div class="text-xl font-bold">Your agent, your way</div>
    <div class="text-sm opacity-60">
      30+ providers, full SDK, tree-based sessions
    </div>
  </div>

</div>

<!--
Presenter notes:
"Three things I want you to take away — and they map exactly to the story we just walked through:"

"**One:** Pi starts with just 4 tools. Not because it's limited — because that minimalism _is_ the architecture. Everything else is opt-in."

"**Two:** The extensibility ladder goes from Skills — reusable instructions — to Extensions — full TypeScript power — to Packages — shareable bundles for your team."

"**Three:** Pi is _yours_. Your model, your tools, your workflow, your UI if you want. It's not an agent that tolerates customization. It's an agent _designed_ to be customized."

"Now let's prove the flow with a live demo."
-->

---

```yaml
layout: center
transition: fade
class: text-center
```

<div v-motion :initial="{ scale: 0.9, opacity: 0 }" :enter="{ scale: 1, opacity: 1, transition: { duration: 500 } }" class="text-5xl font-bold">
⚡ Live Demo
</div>

<!--
Presenter notes:
Demo flow follows the same arc as the talk:
1. Start Pi — show the TUI briefly (10s)
2. Core primitives — ask Pi to read, bash, edit, or write something small (30s)
3. Recoverable context — fork a conversation, show /tree (1 min)
4. Reusable context — use your Slidev skill (1 min)
5. Explicit extra power — show a custom tool or permission gate extension (1 min)
6. Portable choice — switch providers with Ctrl+P (30s)
7. Wrap-up — back to slides for Q&A (10s)
-->

---

```yaml
layout: center
transition: fade-out
class: text-center
```

# Questions?

<div class="space-y-3 text-lg mt-12">
<div>🌐 pi.dev</div>
<div>📦 github.com/earendil-works/pi</div>
<div>💬 agentskills.io</div>
</div>

<!--
Presenter notes:
Anticipated questions:
- "How is Pi different from Claude Code / Copilot / Cursor?" → Philosophy: minimal core + you add what you need
- "Can I use it with model X?" → 30+ providers, custom provider support, local models via Ollama
- "Is it production-ready?" → Open source, active development, SDK/RPC for production
- "How do MCP servers compare to extensions?" → Extensions are more powerful — intercept events, manage state, add UI
- "What about safety / permissions?" → Opt-in via extensions. You decide the guardrails.
- "How much does it cost?" → Pi is open source. You pay for your LLM API usage.
-->
