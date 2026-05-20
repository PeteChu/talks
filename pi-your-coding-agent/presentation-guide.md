# Pi Your Coding Agent — Presentation Guide

> Section-by-section guide with talking points, visual ideas, delivery notes, and **Slidev transition & animation design**.

---

## Transition & Animation Legend

Throughout this guide, each slide includes a `🎬 Slidev Config` block with the exact frontmatter and animation directives to use:

| Notation                   | Meaning                                              |
| -------------------------- | ---------------------------------------------------- |
| `transition: fade-out`     | Slide-level transition (how this slide enters/exits) |
| `layout: center`           | Slide layout                                         |
| `v-click`                  | Element appears on click/advance                     |
| `v-click="3"`              | Element appears on a specific click number           |
| `v-motion :initial :enter` | Motion animation (position/opacity/scale)            |
| `v-switch`                 | Swap between states on click                         |
| `<v-clicks>`               | List items appear one-by-one                         |

---

## §1. Hook: "The Blank Canvas" (3 slides, ~1.5 min)

**Goal:** Show 4 tools → audience wonders _"how is that enough?"_ → reveal that less is the whole point.

---

### Slide 1: The Blank Canvas (~30s)

🎬 **Slidev Config:**

```yaml
layout: center
class: text-center
transition: fade
background: black
```

**Animation design:**

- Start on a **pure black screen** — no heading, no logo, nothing. The emptiness IS the point.
- Use `v-click` to reveal each tool name **one at a time**, creating a rhythmic heartbeat:

  ```html
  <div class="font-mono text-3xl text-green-400">
    <div v-click class="py-2">read</div>
    <div v-click class="py-2">bash</div>
    <div v-click class="py-2">edit</div>
    <div v-click class="py-2">write</div>
  </div>
  ```

- Each `v-click` adds one line — the audience sees the list build, creating anticipation for "is that all?"
- Use `v-motion` on each line to slide in from the left with a slight fade:

  ```html
  <div
    v-click
    v-motion
    :initial="{ x: -30, opacity: 0 }"
    :enter="{ x: 0, opacity: 1 }"
    class="py-2 font-mono text-3xl text-green-400"
  >
    read
  </div>
  ```

- **No progress indicator** — the black void makes the 4 tools feel even more stark.

**Visual:** Pure black. Green monospaced text. Terminal aesthetic.

**Speaker script:**

> "This is Pi."
> _(pause — let the audience stare)_
>
> "Four tools. That's it. Read a file. Run a command. Edit code. Write a file."

---

### Slide 2: The Tension (~30s)

🎬 **Slidev Config:**

```yaml
layout: two-cols
transition: slide-left
```

**Animation design:**

- **Left column (Pi):** The same 4 tools, small and calm. Already visible on slide enter — no animation needed. Clean, minimal, confident.
- **Right column (Typical agent):** Use `<v-clicks>` to reveal a chaotic list item-by-item, each one piling on top of the last:

  ```html
  ::right::
  <div class="text-sm opacity-80">
    <v-clicks>
      - MCP servers - Sub-agent orchestration - Permission popups - Sandboxed
      runtimes - Built-in search - Built-in browser - Built-in context manager -
      12 more built-in tools...
    </v-clicks>
  </div>
  ```

- The **visual contrast** between the calm left and the overflowing right does the storytelling.
- Optional: use `v-motion` on the right column to shake slightly as items accumulate, suggesting chaos:

  ```html
  <div
    v-motion
    :click-3="{ x: 2 }"
    :click-4="{ x: -2 }"
    :click-5="{ x: 1 }"
    :click-6="{ x: 0 }"
  ></div>
  ```

- The `slide-left` transition makes it feel like the "typical agent" world is pushing its weight forward.

**Visual:** Two-column split. Left: Pi's 4 tools (calm, green monospace). Right: scrolling list of bloat (gray, getting denser).

**Speaker script:**

> "Now look at what most agents ship with: 20+ built-in tools, MCP servers, sub-agent orchestration, permission popups, sandboxed runtimes… and then they say: _'Customize around all of this.'_"
>
> "You're not adapting the agent to your workflow. You're adapting **your** workflow to fit **its** opinions."

---

### Slide 3: The Reveal (~30s)

🎬 **Slidev Config:**

```yaml
layout: center
transition: fade-out
```

**Animation design:**

- The 4 tools sit at the **center** of the slide. Around them, use `v-motion` to fly in each extension concept from outside the viewport, one at a time, connecting to the center:

  ```html
  <div class="font-mono text-lg text-green-400">read · bash · edit · write</div>

  <!-- Each label flies in from a different direction -->
  <div
    v-click
    v-motion
    :initial="{ y: -120, opacity: 0 }"
    :enter="{ y: 0, opacity: 1, transition: { delay: 200 } }"
    class="absolute top-10 text-xl font-bold"
  >
    Skills
  </div>

  <div
    v-click
    v-motion
    :initial="{ x: 120, opacity: 0 }"
    :enter="{ x: 0, opacity: 1, transition: { delay: 200 } }"
    class="absolute right-10 text-xl font-bold"
  >
    Extensions
  </div>

  <div
    v-click
    v-motion
    :initial="{ y: 120, opacity: 0 }"
    :enter="{ y: 0, opacity: 1, transition: { delay: 200 } }"
    class="absolute bottom-10 text-xl font-bold"
  >
    Packages
  </div>

  <div
    v-click
    v-motion
    :initial="{ x: -120, opacity: 0 }"
    :enter="{ x: 0, opacity: 1, transition: { delay: 200 } }"
    class="absolute left-10 text-xl font-bold"
  >
    30+ Providers
  </div>

  <div
    v-click
    v-motion
    :initial="{ scale: 0.5, opacity: 0 }"
    :enter="{ scale: 1, opacity: 1 }"
    class="absolute bottom-5 text-sm italic"
  >
    "A smaller core makes a more powerful agent"
  </div>
  ```

- Each concept flies in from the **opposite direction** of where it lands, creating a starburst/explosion effect from the center.
- The tagline fades in last, anchoring the visual.
- Use `fade-out` as the exit transition — the starburst gently dissolves as we move to the next section.
- **Alternative:** Use a Mermaid mindmap diagram that builds with clicks:

  ```mermaid {scale: 0.7}
  mindmap
    root((4 Tools))
      Skills
      Extensions
      Packages
      30+ Providers
      SDK & RPC
  ```

**Visual:** Starburst / mind map. 4 tools at center, extensibility concepts radiating outward with connecting lines.

**Speaker script:**

> "Pi starts small _on purpose_. Everything else — skills to teach it reusable workflows, extensions to add your own tools, packages to bundle and share, 30+ LLM providers, even an SDK to embed Pi in your own app —"
>
> "— is something **you** choose to add. It's not a framework you work inside. It's a canvas you build on."
>
> "And by the end of this talk, you'll see how far these 4 tools can actually go."

---

### Hook Flow Summary

| Slide               | Duration | Emotion                                          | Key Transition                     |
| ------------------- | -------- | ------------------------------------------------ | ---------------------------------- |
| 1. The Blank Canvas | ~30s     | Curiosity — _"That's it?"_                       | `fade` (gentle, mysterious)        |
| 2. The Tension      | ~30s     | Recognition — _"Yeah, other agents ARE bloated"_ | `slide-left` (pushy, overwhelming) |
| 3. The Reveal       | ~30s     | Intrigue — _"Oh, so that's the trick"_           | `fade-out` (satisfying dissolve)   |

**Key beat:** The audience must leave this section with one question burning in their mind: _"How can 4 tools be enough?"_

**Transition into §2:**

> "Before I show you how these 4 tools become an entire ecosystem, let me quickly set the stage for anyone who hasn't used a coding agent before."

---

## §2. What is a Coding Agent? (1 slide, ~1 min)

**Goal:** Get everyone on the same page in 60 seconds. Don't over-explain — the audience has likely used one.

### Slide: "The Agent Loop"

🎬 **Slidev Config:**

```yaml
layout: default
transition: slide-up
```

**Animation design:**

- Show the loop as a **vertical flow with a return arrow**. Use `v-click` to build it step by step, but keep the rhythm fast (this is a 60-second slide):

  ```html
  <div class="text-center">
    <div
      v-click
      v-motion
      :initial="{ y: -20, opacity: 0 }"
      :enter="{ y: 0, opacity: 1 }"
    >
      🧑 You type a prompt
    </div>
    <div v-click>↓</div>
    <div
      v-click
      v-motion
      :initial="{ x: -20, opacity: 0 }"
      :enter="{ x: 0, opacity: 1 }"
    >
      🧠 LLM reasons about what to do
    </div>
    <div v-click>↓</div>
    <div
      v-click
      v-motion
      :initial="{ x: 20, opacity: 0 }"
      :enter="{ x: 0, opacity: 1 }"
    >
      🔧 Agent calls tools
    </div>
    <div v-click>↓</div>
    <div
      v-click
      v-motion
      :initial="{ x: -20, opacity: 0 }"
      :enter="{ x: 0, opacity: 1 }"
    >
      🧠 LLM sees results, reasons again
    </div>
    <div v-click>🔄 repeats until done</div>
  </div>
  ```

- Use **`slide-up` transition** — the "bottom-up" direction mirrors the loop building upward, then the audience visually "rises" into the next slide.
- **Alternative:** Use a Mermaid sequence diagram for a cleaner visual:

  ```mermaid {scale: 0.6}
  graph TD
    A[You type a prompt] --> B[LLM reasons]
    B --> C[Agent calls tools]
    C --> D[LLM sees results]
    D --> |repeats| B
    D --> |done| E[You get the result]
  ```

- Highlight the **repeats until done** arrow with `v-mark.circle` to draw attention to the loop:

  ```html
  <span v-mark.circle.amber="5">repeats until done</span>
  ```

**Visual:** A simple loop diagram building step by step.

**Speaker script:**

> "A coding agent is an LLM connected to tools in a loop. You describe what you want, the model figures out which tools to call, sees the results, and keeps going until the job is done.
>
> The key insight: **the model decides which tools to use and when**. You're not pressing buttons — you're having a conversation."

**Delivery notes:**

- ⚡ Keep this FAST. 60 seconds max.
- Don't name-drop competitors here. Save comparisons for later.
- The loop diagram is the only thing the audience needs to remember.

**Transition into §3:**

> "So if every agent is basically this loop… why do they all feel so different? Why do some feel like they're fighting you?"

---

## §3. Introducing Pi (1 slide, ~1 min)

**Goal:** Plant the thesis statement. The audience should now understand Pi's philosophy in one sentence.

### Slide: "Pi — Your Coding Agent"

🎬 **Slidev Config:**

```yaml
layout: statement
transition: fade-out
class: text-center
```

**Animation design:**

- Use the **`statement` layout** — designed for big, bold, single-idea slides. Perfect for a thesis.
- The tagline appears immediately (no animation — it should hit hard):

  ```html
  <h1 class="text-4xl font-bold">
    There are many agent harnesses,<br />but this one is
    <span class="text-primary">yours</span>.
  </h1>
  ```

- The word **"yours"** uses `v-motion` to subtly scale up on click, making it land with emphasis:

  ```html
  <span
    v-click
    v-motion
    :initial="{ scale: 1 }"
    :enter="{ scale: 1.15, transition: { duration: 400 } }"
    class="text-primary font-extrabold"
    >yours</span
  >
  ```

- The subtitle fades in after the tagline:

  ```html
  <p v-click.fade-in class="mt-8 text-xl opacity-70">
    Pi adapts to your workflows — not the other way around.
  </p>
  ```

- **`fade-out` transition** — the thesis dissolves cleanly, like turning a page. Gentle and confident.

**Visual:** Clean, bold text. Maybe the Pi logo.

**Speaker script:**

> "Pi is a coding agent with a different philosophy: start minimal, let you build up.
>
> Other agents ship with opinions — built-in tools, built-in servers, built-in guardrails. Pi ships with 4 tools and says: _'What else do you want?'_
>
> And you'd be surprised how much you can build from just 4 primitives."

**Delivery notes:**

- The tagline is the title of the talk. Say it with conviction.
- Don't list features here — that's what the next sections are for.
- This slide should feel like a promise: _"I'm about to show you something different."_

**Transition into §4:**

> "Let's look at how those 4 tools actually work — and why they're enough."

---

## §4. How Pi Works (1–2 slides, ~2 min)

**Goal:** Demystify the 4 tools + introduce the session tree (the "secret weapon"). This is where the audience starts to understand the architecture.

---

### Slide A: "4 Tools, Infinite Possibilities"

🎬 **Slidev Config:**

```yaml
layout: default
transition: slide-left
```

**Animation design:**

- Use a **2×2 grid** that builds with `<v-clicks>` — each tool card appears one at a time, like dealing cards:

  ```html
  <div class="grid grid-cols-2 gap-6 w-full max-w-2xl mx-auto">
    <v-clicks>
      <div class="p-6 rounded-lg border bg-gray-800">
        <div class="font-mono text-primary text-xl mb-2">read</div>
        <div class="text-sm opacity-70">Read any file — text, images, code</div>
      </div>
      <div class="p-6 rounded-lg border bg-gray-800">
        <div class="font-mono text-primary text-xl mb-2">bash</div>
        <div class="text-sm opacity-70">Execute any shell command</div>
      </div>
      <div class="p-6 rounded-lg border bg-gray-800">
        <div class="font-mono text-primary text-xl mb-2">edit</div>
        <div class="text-sm opacity-70">
          Make precise edits to existing files
        </div>
      </div>
      <div class="p-6 rounded-lg border bg-gray-800">
        <div class="font-mono text-primary text-xl mb-2">write</div>
        <div class="text-sm opacity-70">Create or overwrite files</div>
      </div>
    </v-clicks>
  </div>
  ```

- After all 4 cards are shown, use `v-click` to reveal a bottom callout:

  ```html
  <div
    v-click
    v-motion
    :initial="{ y: 20, opacity: 0 }"
    :enter="{ y: 0, opacity: 1 }"
    class="mt-8 text-center text-sm italic opacity-60"
  >
    "bash alone gives you git, npm, docker, curl, python… anything you can type
    in a terminal"
  </div>
  ```

- **`slide-left` transition** — keeps the forward momentum going into the session tree slide.

**Visual:** A clean 2×2 grid:

| Tool        | What it does                         |
| ----------- | ------------------------------------ |
| **`read`**  | Read any file (text, images, code)   |
| **`bash`**  | Execute any shell command            |
| **`edit`**  | Make precise edits to existing files |
| **`write`** | Create or overwrite files            |

**Speaker script:**

> "These 4 tools are Turing-complete. Between reading files, running commands, editing precisely, and creating new files — you can build anything.
>
> `bash` alone gives you access to every CLI tool on your system: git, npm, docker, curl, python… anything you can type in a terminal, Pi can run.
>
> But here's what makes Pi special: it doesn't _need_ more tools. It needs **context**. And that's where the session tree comes in."

---

### Slide B: "The Session Tree"

🎬 **Slidev Config:**

```yaml
layout: default
transition: fade-out
```

**Animation design:**

- Show the tree **growing branch by branch** using `v-click`. Each branch appears as a new path, visually demonstrating forking:

  ```html
  <div class="font-mono text-sm">
    <div class="text-primary">main</div>
    <div v-click>├── "Build auth module"</div>
    <div v-click>│ ├── ✓ Created login.ts</div>
    <div v-click>│ └── "Add OAuth" ← you are here</div>
    <div v-click>│ └── ✗ Tests failing</div>
    <div v-click class="text-amber">│ └── [fork] try different approach</div>
    <div v-click>│ ├── Fork A: "Fix with mocks" ✓</div>
    <div v-click>│ └── Fork B: "Fix with test DB" ✓</div>
  </div>
  ```

- After the tree is fully built, use `v-mark.circle` to highlight the fork point:

  ```html
  <span v-mark.circle.amber="5">[fork]</span>
  ```

- **Alternative:** Use a Mermaid flowchart that renders the tree visually:

  ```mermaid {scale: 0.5}
  graph TD
    A[Build auth module] --> B[Created login.ts]
    A --> C[Add OAuth]
    C --> D[Tests failing]
    D --> E[Fork A: Fix with mocks]
    D --> F[Fork B: Fix with test DB]
  ```

- End with a `v-click.fade-in` tagline that fades in below the tree:

  ```html
  <div v-click.fade-in class="mt-4 text-center italic">
    "Like git for your conversation"
  </div>
  ```

- **`fade-out` transition** — the tree gently dissolves, making way for the extensibility section.

**Visual:** A tree diagram showing branching conversations:

```
main
├── "Build auth module"
│   ├── ✓ Created login.ts
│   ├── ✓ Created auth.test.ts
│   └── "Add OAuth support"  ← you are here
│       ├── ✓ Added Google OAuth
│       └── ✗ Tests failing
│           └── [branch point] ── fork here, try different approach
│               ├── Fork A: "Fix with mocks"
│               └── Fork B: "Fix with test DB"
```

**Speaker script:**

> "Every Pi conversation is a **tree**, not a line. When the agent goes down a path that doesn't work, you don't have to start over. You can fork from any point, try a different approach, and keep both branches.
>
> Think of it like git for your conversation. You can label branches, summarize old ones, and navigate freely.
>
> This means you can be **bold** with Pi. Try something risky — if it doesn't work, fork and try again. The session tree has your back."

**Delivery notes:**

- 🔑 The session tree is Pi's most unique feature. Spend most of the 2 minutes here.
- If the audience has used ChatGPT or Claude, they know the pain of "one long linear conversation that goes off the rails." The tree is the antidote.
- Consider showing a quick screenshot of Pi's `/tree` command in the TUI.

**Transition into §5:**

> "So we have 4 tools and a conversation tree. But what if you want Pi to do more? What if you want it to know about _your_ specific workflow? That's where extensibility comes in."

---

## §5. Extensibility: Skills, Extensions & Packages (2–3 slides, ~4 min)

**Goal:** This is the meat of the talk. Show the three extensibility layers, each building on the last. The audience should leave understanding that Pi is a _platform_, not just a tool.

---

### Slide A: "Skills — Teach Pi Reusable Workflows" (~1.5 min)

🎬 **Slidev Config:**

```yaml
layout: two-cols
transition: slide-left
```

**Animation design:**

- **Left column:** A file tree that builds with `<v-clicks>`, showing the skill structure:

  ```html
  ::default::
  <h3>📁 my-skill/</h3>
  <v-clicks>
    - 📄 SKILL.md ← instructions for the agent - 📁 scripts/ - 📁 templates/
  </v-clicks>
  ```

- **Right column:** A simplified SKILL.md code block that highlights progressively with click-based line highlighting:

  ````markdown
  ```yaml {1-2|4|5-7|all}
  ---
  name: my-skill
  description: What this skill does
  ---
  # Instructions for the agent
  ## Setup
  ## Usage
  ```
  ````

  - Lines 1-2: frontmatter (name + description = progressive disclosure)
  - Line 4: the heading
  - Lines 5-7: full instructions (loaded on-demand)
  - `all`: everything visible together

- After both columns are revealed, `v-click.fade-in` a bottom callout:

  ```html
  <div
    v-click.fade-in
    class="mt-4 p-3 rounded bg-primary/10 text-sm text-center"
  >
    Skills implement the
    <strong>Agent Skills standard</strong> (agentskills.io)<br />
    Write once, use everywhere
  </div>
  ```

- **`slide-left`** keeps the forward momentum.

**Visual:** Show a simplified SKILL.md file alongside what it enables:

```
📁 my-skill/
  ├── SKILL.md        ← instructions for the agent
  ├── scripts/
  │   └── deploy.sh
  └── templates/
      └── config.json
```

**Speaker script:**

> "A **skill** is a folder with a `SKILL.md` file. That's it.
>
> The SKILL.md contains frontmatter — a name and description — and then instructions. When Pi encounters a task that matches the description, it reads the skill and follows the instructions.
>
> Skills can include scripts, templates, reference docs — anything the agent needs. But here's the clever part: **skills use progressive disclosure**. Pi only loads the full instructions when it needs them. Just the name and description sit in the system prompt, so there's almost zero overhead.
>
> Example: I have a skill called `slidev`. When I ask Pi to help me build a presentation, it reads the SKILL.md, which tells it about Slidev's Markdown format, Vue components, and how to run the dev server. Pi becomes a presentation expert — but only when I need it to be."

**Key point to land:**

> "Skills implement the **Agent Skills standard** (agentskills.io), so they work across different agent harnesses. Write once, use everywhere."

---

### Slide B: "Extensions — Add Your Own Tools & Behavior" (~1.5 min)

🎬 **Slidev Config:**

```yaml
layout: default
transition: slide-left
```

**Animation design:**

- Use **Magic Move** to show the two extension superpowers in sequence. Start with the `tool_call` hook, then morph to show `registerTool`:

  `````markdown
  ````md magic-move {lines: true}
  ```ts {1-5|all}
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

  ```ts {11-19|all}
  // 2nd: Register custom tools
  export default function (pi: ExtensionAPI) {
    pi.on("tool_call", async (event, ctx) => {
      if (event.input.command?.includes("rm -rf")) {
        const ok = await ctx.ui.confirm("Dangerous!", "Allow?");
        if (!ok) return { block: true };
      }
    });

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
  `````

- The **Magic Move** morphs the first code block into the second — the audience literally sees `registerTool` appear and grow out of the existing code. This visually demonstrates that extensions _build on top_ of the event system.
- After the code, use `v-click.fade-in` for the key takeaway:

  ```html
  <div v-click.fade-in class="mt-4 text-center text-sm italic opacity-70">
    "This is how Pi stays small — you add what you need in 20 lines of
    TypeScript"
  </div>
  ```

- **`slide-left`** keeps forward momentum through the extensibility section.

**Visual:** Code snippet (simplified from docs):

```typescript
export default function (pi: ExtensionAPI) {
  // Block dangerous commands
  pi.on("tool_call", async (event, ctx) => {
    if (event.input.command?.includes("rm -rf")) {
      const ok = await ctx.ui.confirm("Dangerous!", "Allow rm -rf?");
      if (!ok) return { block: true };
    }
  });

  // Register a custom tool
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

**Speaker script:**

> "Extensions are TypeScript modules that run with full system access. They can do two powerful things:
>
> **First, they can intercept and control tool calls.** Want to block `rm -rf`? Want to auto-commit after every edit? Want to add a safety check before deployments? Hook into the `tool_call` event and you decide what happens.
>
> **Second, they can register custom tools** that the LLM can call. `deploy`, `search`, `translate` — whatever you need. The LLM sees them as first-class tools, just like `read` and `bash`.
>
> Extensions can also add commands, keyboard shortcuts, custom UI components, and more. They have access to the full lifecycle of every agent turn."

**Key point to land:**

> "This is how Pi stays small. It doesn't build in permission systems or deployment tools or search — because **you** can add them in 20 lines of TypeScript."

---

### Slide C: "Packages — Bundle & Share" (~1 min)

🎬 **Slidev Config:**

```yaml
layout: default
transition: slide-up
```

**Animation design:**

- Use a **two-step reveal** — first the install commands, then the package.json structure:

  ```html
  <div
    v-click
    v-motion
    :initial="{ y: -20, opacity: 0 }"
    :enter="{ y: 0, opacity: 1 }"
  >
    <h3 class="mb-4">Install & Share</h3>
    <div class="font-mono text-sm">
      <div>$ pi install npm:@company/pi-tools</div>
      <div>$ pi install git:github.com/your-org/agent-config</div>
    </div>
  </div>
  ```

- Then the package.json appears below with `v-click`, using line highlighting to draw attention to the `pi` key:

  ````html
  <div
    v-click
    v-motion
    :initial="{ y: 20, opacity: 0 }"
    :enter="{ y: 0, opacity: 1 }"
  >
    ```json {5-9} { "name": "my-team-tools", "pi": { "extensions":
    ["./extensions"], "skills": ["./skills"], "prompts": ["./prompts"] } }
  </div>
  ````

  </div>
  ```

- End with a `v-click.fade-in` tagline:

  ```html
  <div v-click.fade-in class="mt-4 text-center text-sm italic">
    From "my personal agent" → "our team's agent"
  </div>
  ```

- **`slide-up` transition** — lifts the audience into the SDK section, creating a sense of elevation (from ground-level tools → higher-level platform).

**Visual:** npm/git install commands + a package.json with `pi` key:

```bash
pi install npm:@company/pi-tools
pi install git:github.com/your-org/agent-config
```

```json
{
  "name": "my-team-tools",
  "pi": {
    "extensions": ["./extensions"],
    "skills": ["./skills"],
    "prompts": ["./prompts"]
  }
}
```

**Speaker script:**

> "Once you've built skills and extensions, you can bundle them into a **Pi Package** and share via npm or git.
>
> Your team runs `pi install` and everyone gets the same tools, the same skills, the same configuration. Project-level packages go in `.pi/settings.json` and can be committed to the repo.
>
> This is how you go from 'my personal agent' to 'our team's agent.'"

**Delivery notes:**

- 🔑 The progression matters: **Skills** (declarative, no code) → **Extensions** (code, full power) → **Packages** (share with team). Each level unlocks more.
- For Skills, mention that Pi can create skills for you ("pi can create skills" — it eats its own dog food).
- For Extensions, the `rm -rf` example is relatable and immediately understood.
- For Packages, emphasize the team/organization angle — this is where Pi becomes a team multiplier.

**Also mention briefly on the same slide or a sub-slide:**

> "And Pi supports 30+ LLM providers out of the box. Anthropic, OpenAI, Google, local models via Ollama, even custom providers. Switch with a single flag or keybinding. Your extensions and skills work regardless of which model you're using."

**Transition into §6:**

> "What if you don't want a terminal UI at all? What if you want to embed Pi inside your own app? That's where the SDK comes in."

---

## §6. SDK & RPC (1 slide, ~1 min)

**Goal:** Show that Pi is not just a CLI tool — it's a programmable platform. Keep it brief but exciting.

### Slide: "Embed Pi Anywhere"

🎬 **Slidev Config:**

```yaml
layout: default
transition: fade-out
```

**Animation design:**

- Three-column comparison table appears all at once (no click animation — this is a 60-second slide, keep it fast):

  ```html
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
  ```

- Use `v-click` once to reveal the code snippet below the cards:

  ````html
  <div
    v-click
    v-motion
    :initial="{ y: 30, opacity: 0 }"
    :enter="{ y: 0, opacity: 1 }"
  >
    ```ts import { createAgentSession } from "@earendil-works/pi-coding-agent";
    const { session } = await createAgentSession(); await session.prompt("Build
    me a REST API");
  </div>
  ````

  </div>
  ```

- **`fade-out`** — gentle exit, signaling the audience we're shifting tone from "features" to "comparison".

**Visual:** Three-column card layout (SDK / RPC / CLI) + code snippet:

| SDK                             | RPC             | CLI         |
| ------------------------------- | --------------- | ----------- |
| `import { createAgentSession }` | `pi --mode rpc` | `pi`        |
| Same process                    | Subprocess      | Terminal    |
| TypeScript                      | Any language    | Interactive |

**Speaker script:**

> "Pi has a full SDK. Five lines of TypeScript and you have an agent running in your own app.
>
> Need something language-agnostic? RPC mode gives you a JSON protocol over stdin/stdout. Python, Go, Rust — anything that can spawn a process can drive Pi.
>
> Same agent. Same tools. Same extensions. Just a different interface."

**Delivery notes:**

- ⚡ Keep this SHORT. 60 seconds. The SDK is impressive but doesn't need a deep dive.
- The key message: Pi is not a black box. It's an API.
- If someone asks "can I use it in my VS Code extension / web app / CI pipeline?" — the answer is yes, and this slide is why.

**Transition into §7:**

> "So let's zoom out. How does Pi actually compare to what else is out there?"

---

## §7. Pi vs Others (1 slide, ~1 min)

**Goal:** A clean, honest comparison that highlights Pi's philosophy without bashing competitors.

### Slide: "The Comparison"

🎬 **Slidev Config:**

```yaml
layout: default
transition: slide-up
```

**Animation design:**

- Show the comparison table with rows appearing via `<v-clicks>`, one dimension at a time. This lets you narrate each row instead of making the audience read the whole table:

  ```html
  <table class="w-full text-sm">
    <thead>
      <tr>
        <th></th>
        <th class="text-gray">Typical Agent</th>
        <th class="text-primary">Pi</th>
      </tr>
    </thead>
    <v-clicks>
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
    </v-clicks>
  </table>
  ```

- After all rows, use `v-click` to fade in the closing thesis as a bold statement below the table:

  ```html
  <div v-click.fade-in class="mt-6 text-center font-bold text-xl">
    "A smaller core makes a more powerful agent,<br />because
    <em>you</em> decide what power means."
  </div>
  ```

- Use `v-mark.underline` on the "Pi" column header to draw attention:

  ```html
  <span v-mark.underline.primary="1">Pi</span>
  ```

- **`slide-up` transition** — the comparison slides upward, making way for the recap to slide in from below.

**Visual:** A comparison table:

|               | Typical Agent      | Pi                           |
| ------------- | ------------------ | ---------------------------- |
| Philosophy    | Batteries included | Blank canvas                 |
| Tools         | 20+ built-in       | 4 core, add your own         |
| Extensibility | MCP, plugins       | Skills, Extensions, Packages |
| Provider      | 1–2                | 30+                          |
| Permission    | Built-in popups    | Opt-in via extensions        |
| Embedding     | Limited            | Full SDK + RPC               |
| Session       | Linear chat        | Tree with branching          |

**Speaker script:**

> "I'm not here to tell you other agents are bad. They're great — especially if their built-in workflow matches yours.
>
> Pi is for when it doesn't. When you want to choose your own model. When you want to add your own tools. When you want to embed an agent in your product. When you want your team to share a consistent setup.
>
> Pi's bet is simple: **a smaller core makes a more powerful agent**, because _you_ decide what power means."

**Delivery notes:**

- Be respectful of competitors. The audience may be using them.
- The table speaks for itself — don't read it line by line.
- Land on the closing line with conviction. It's the thesis of the whole talk.

**Transition into §8:**

> "Let me show you all of this in action."

---

## §8. Recap & Takeaways (1 slide, ~1 min)

**Goal:** Give the audience 3 things to remember. This is what they'll recall when someone asks "what was that talk about?"

### Slide: "Three Things to Remember"

🎬 **Slidev Config:**

```yaml
layout: center
transition: slide-up
class: text-center
```

**Animation design:**

- Three items appear **one at a time** with `v-click`, each with a large number and a bold statement. Use `v-motion` to make each item slide in from the left:

  ```html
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
  ```

- Each number is oversized (text-6xl) and semi-transparent — it's a visual anchor, not the focus.
- The consistent left-slide direction creates a rhythm: 1, 2, 3 — bam, bam, bam.
- **`slide-up` transition** — lifts into the demo section, creating forward momentum.

**Visual:** Three bold items with large numbers:

1. **Pi starts with 4 tools** — and that's a feature, not a limitation
2. **Skills → Extensions → Packages** — from personal to team-scale
3. **Your agent, your way** — 30+ providers, full SDK, tree-based sessions

**Speaker script:**

> "Three things I want you to take away:
>
> **One:** Pi starts with just 4 tools. Not because it's limited — because that minimalism _is_ the architecture. Everything else is opt-in.
>
> **Two:** The extensibility ladder goes from Skills — simple Markdown instructions — to Extensions — full TypeScript power — to Packages — shareable bundles for your team.
>
> **Three:** Pi is _yours_. Your model, your tools, your workflow, your UI if you want. It's not an agent that tolerates customization. It's an agent _designed_ to be customized."

**Transition into §9:**

> "Now let me show you a live demo."

---

## §9. Live Demo (~5 min)

🎬 **Slidev Config:**

```yaml
layout: center
transition: fade
class: text-center
```

**Animation design for the demo title card:**

- Simple centered text: **"Live Demo"** with a terminal icon.
- Use `v-motion` on the text to scale in, signaling "action incoming":

  ```html
  <div
    v-motion
    :initial="{ scale: 0.9, opacity: 0 }"
    :enter="{ scale: 1, opacity: 1, transition: { duration: 500 } }"
    class="text-5xl font-bold"
  >
    ⚡ Live Demo
  </div>
  ```

- **`fade` transition** in both directions — clean switch to/from the live terminal.

_(Demo script is separate — this section just outlines what to show)_

**Demo flow (suggested):**

1. **Start Pi** — show the TUI briefly (10s)
2. **The 4 tools in action** — ask Pi to do something simple: read a file, edit it, run a test (30s)
3. **Session tree** — fork a conversation, try a different approach, show `/tree` (1 min)
4. **A Skill** — use your Slidev skill (or another skill) to show how Pi loads specialized knowledge (1 min)
5. **An Extension** — show a custom tool or permission gate in action (1 min)
6. **Provider switching** — `Ctrl+P` to cycle models mid-conversation (30s)
7. **Wrap-up** — back to slides for Q&A transition (10s)

**Demo tips:**

- 🎯 Have a pre-prepared project ready. Don't demo on something unfamiliar.
- ⏱️ Time yourself. 5 minutes goes fast.
- 🛡️ Have a backup: pre-record a demo video in case of network/hardware issues.
- 🗣️ Narrate what you're doing. "Now I'm going to ask Pi to…"

---

## §10. Q&A

🎬 **Slidev Config:**

```yaml
layout: center
transition: fade-out
class: text-center
```

**Animation design:**

- Large **"Questions?"** heading with contact info below.
- Use `v-click` to reveal links one at a time:

  ```html
  <h1 class="text-5xl font-bold mb-12">Questions?</h1>
  <div class="space-y-3 text-lg">
    <div v-click.fade-in>🌐 pi.dev</div>
    <div v-click.fade-in>📦 github.com/earendil-works/pi</div>
    <div v-click.fade-in>💬 agentskills.io</div>
  </div>
  ```

- **`fade-out`** — gentle closing. The talk ends softly.

**Slide:** "Questions?" + your contact info / GitHub link / Pi website

**Anticipated questions to prepare for:**

| Question                                                   | Answer hint                                                                                                                                    |
| ---------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| "How is Pi different from Claude Code / Copilot / Cursor?" | Philosophy: minimal core + you add what you need. Others ship batteries, Pi ships a battery holder.                                            |
| "Can I use it with model X?"                               | 30+ providers, custom provider support, even local models via Ollama.                                                                          |
| "Is it production-ready?"                                  | Open source, active development. Emphasize SDK/RPC for production use cases.                                                                   |
| "How do MCP servers compare to extensions?"                | Extensions are more powerful — they can intercept events, manage state, add UI. MCP is tool-only. Pi can use MCP through extensions if needed. |
| "What about safety / permissions?"                         | Opt-in via extensions. You decide the guardrails. No built-in permission popups.                                                               |
| "How much does it cost?"                                   | Pi is open source. You pay for your LLM API usage.                                                                                             |

---

## Timing Summary

| Section                    | Duration | Cumulative |
| -------------------------- | -------- | ---------- |
| 1. Hook (Blank Canvas)     | 1.5 min  | 1.5 min    |
| 2. What is a Coding Agent? | 1 min    | 2.5 min    |
| 3. Introducing Pi          | 1 min    | 3.5 min    |
| 4. How Pi Works            | 2 min    | 5.5 min    |
| 5. Extensibility           | 4 min    | 9.5 min    |
| 6. SDK & RPC               | 1 min    | 10.5 min   |
| 7. Pi vs Others            | 1 min    | 11.5 min   |
| 8. Recap                   | 1 min    | 12.5 min   |
| 9. Live Demo               | 5 min    | 17.5 min   |
| 10. Q&A                    | 2.5 min  | 20 min     |

---

## Transition Flow Map

The overall transition narrative across the entire deck:

```
§1 Hook           fade → slide-left → fade-out    (mysterious → confrontational → satisfying)
  ↓
§2 Agent Loop     slide-up                         (rising up, building knowledge)
  ↓
§3 Thesis         fade-out                         (gentle, confident landing)
  ↓
§4 How Pi Works   slide-left → fade-out            (forward momentum → soft transition to meat)
  ↓
§5 Extensibility  slide-left → slide-left → slide-up  (steady forward, then lifting to platform level)
  ↓
§6 SDK & RPC      fade-out                         (soft shift from features to comparison)
  ↓
§7 Comparison     slide-up                         (lifting toward conclusion)
  ↓
§8 Recap          slide-up                         (final lift into demo)
  ↓
§9 Demo           fade ↔ fade                      (clean switch to/from terminal)
  ↓
§10 Q&A           fade-out                         (gentle close)
```

**Transition principles used:**

| Principle           | Where                                   | Why                                                                     |
| ------------------- | --------------------------------------- | ----------------------------------------------------------------------- |
| `fade` / `fade-out` | Hooks, thesis, SDK, Q&A                 | Moments of reflection — the audience should pause and absorb            |
| `slide-left`        | Tension, tools, extensibility           | Forward momentum — the talk is building, keep pushing                   |
| `slide-up`          | Agent loop, packages, comparison, recap | Elevation — we're leveling up, going deeper, rising to the next concept |
