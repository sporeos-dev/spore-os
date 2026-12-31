# Spore OS | Can someone else build the other half?

**Second reading, 30 December 2026.** The first version asked why anyone would install this twice. That's still a good adoption question. It was the wrong first question for a project whose immediate purpose is to validate an application mesh under one hub, with same-owner hubs and independently governed social connections to explore later. A satellite can use a network without becoming another hub.

**My revised call: keep the timeline idea. Skip the feed product.** Build one small situation where the user, rather than the original app developer, decides which inputs belong together, how to see them and when to stop. Let a second author implement a view you didn't design. That tells you something a popular Git helper might never tell you. See [the critique against your goals](./Spore-Protocol-Design-and-Potential.md#does-the-approach-fit-your-goals) and [the worked timeline experiment](./Spore-Protocol-Design-and-Potential.md#20-the-timeline-as-a-protocol-experiment).

**How to use this note:** sections 1, 7, 12 and 13 are the protocol-first recommendation. Sections 2–6 explain the adoption costs you still inherit; 8–11 are field notes for when you invite people to use or extend the result. This is an open-source experiment, not a business plan.

**Evidence boundary:** the goal changed; the evidence didn't. No new user interviews, independent implementations, security assurances or live cross-device tests are implied. The screens and thresholds are proposed experiments, not measured results.

## 1. If you read only one page

| | Helps validate the protocol | Could fool us or block the test |
|---|---|---|
| **Internal** | **Strengths:** a real hub, inspectable calls, multiple clients, separate applications and permission decisions. You can replace a participant and observe the result on one machine. | **Weaknesses:** one author can silently supply the missing semantics. Routing a message doesn't establish what a correction means, what's current after a restart or which fields a second viewer should receive. |
| **External** | **Opportunities:** invite someone to build the missing half of a small interaction. A new output can be useful to existing sources on its first day, without a marketplace or mass adoption. | **Threats:** ordinary APIs plus a shared data format might do the same job more cheaply. Existing desktop conventions have participants already. Local success can also tempt us to overpromise remote identity, privacy or availability. |

**I'd collect four separate results. Don't average them into one score.**

| Claim | Evidence I would accept for a first pass | Seductive substitute |
|---|---|---|
| **The wire works.** | Two clients and the real hub agree on success, refusal and a missing participant. Record which implementation each used. | Two demos using the same helper agree with each other. |
| **The meaning travels.** | A person with only the public example handles a correction, a withdrawal and a late start correctly, without talking to you. | Matching field names and a screenshot. |
| **Spore helped.** | Adding an unrelated view or changing a source costs less work, or preserves a useful guarantee the simpler version lost. Count changes to the coordinator too. | The new behavior works, but every important decision is hardcoded in the app you wrote. |
| **Someone wants the result.** | They choose the interaction again on the next real occasion or adapt it for a need of their own. | Praise, even informed praise, for the architecture. |

**A consequence I missed the first time:** a person can dislike the timeline and still give you an excellent protocol result. They may replace it with a single light that means “the speaker needs to wrap up,” using the same sources without asking for changes. Conversely, five delighted users of a timeline whose integrations you hand-wired would be evidence for an app, not for an open protocol.

**What I would keep from the adoption critique:** don't ask strangers to debug an installation to answer a question about interoperability. Give the first author a prepared local setup, label the assistance, and test installation separately later. A prepared environment is legitimate for one test and a disqualifying shortcut for the other.

### The SWOT changes when ownership changes

| Scope | Strength to exploit | Weakness to expose | Opportunity worth testing | Threat to take seriously |
|---|---|---|---|---|
| **1 · Apps on one hub** | One place to explain a choice between independently running apps. | A convenient default can hide who owns a connection. | A person swaps one output for one evening, then restores the default without editing either app. | A fixed plugin or two-line script may be both simpler and better. |
| **1 · Satellite** | A useful display or input needn't administer a daemon. | The central machine's availability becomes part of the experience. | A spare phone is a temporary stage timer, not a second copy of the operator's desktop. | The phone sleeps, the old time stays visible, and the operator trusts a stale display. |
| **2 · Common administration** | Keep local resources useful on each hub and expose only a few operations between them. | Naming, offline behavior and conflicting defaults must be explained to one operator. | A home studio and workroom use the same tool with deliberately different outputs. | “Mine” gets mistaken for “all interchangeable.” A cue plays in the wrong room, or dependence on one coordinator defeats local independence. |
| **3 · Independent people** | Participants can choose different apps and leave independently. | The cost of explaining consent, unwanted contact and audience changes doesn't go away. | Share a limited role in an existing experience, such as suggesting the next track without managing the library. | An invitation requiring a complete installation loses to an ordinary link. A compulsory directory, client or store recreates the dependence you wanted to avoid. |

These are not four user groups to recruit at once. A successful satellite trial says little about whether a second hub should accept a request. A successful same-owner connection says little about whether a stranger wants an invitation. **Don't make the next layer the reward for finishing the previous layer.** Add it only when someone can name the useful action blocked by the present boundary.

### The ecosystem risk I'd now put above lack of users

You can end up rewarding the winner even with an open wire protocol. The first excellent app can quietly become the only place where settings, meaning and recovery live. Competitors can technically connect but have to imitate it to function. A useful sign of openness is that the **first-party app can lose a job**: a third party replaces its view, the user's saved arrangement remains understandable, and the original app still has a reason to participate as a source.

Give people one dependable default. Then ask three different people to do one thing each: an operator changes a destination, a developer supplies an alternative, and a recipient declines the connection. If any must ask the original host's author for an exception, identify exactly what the host monopolizes. Some responsibilities, such as a local permission decision, should stay central. The colors, layout and meaning of every application shouldn't.

## 2. The actual stranger's journey

Imagine a developer seeing a screenshot on a forum. They have never heard the names Mycelium, Hyphae or Witness. They have a working computer and unfinished work. You get one short interruption.

| Moment | Their private question | What earns the next minute | What makes them leave |
|---|---|---|---|
| See a post | Is this for me? | A recognizable task and visible result in the first screen. | A diagram of a protocol they don't yet need. |
| Click through | What do I have to replace? | “Keep your editor, shell and notes. Here is what gets added.” | The impression that they must change operating systems. |
| Consider installation | What will run, read, write and stay around? | An honest platform-specific inventory, removal process and non-sensitive demo. | A privileged installation step before any explanation. |
| First run | Did it work? | One self-contained action with a visible output and confirmation of where it went. | A prompt waiting for a node they didn't know they needed. |
| First customization | Is this useful for my situation? | Change a destination or select a repo without compiling a node. | Learn several repositories and a new permission model to change one field. |
| Something breaks | Is this fixable? | Explain the first failed handoff and the next safe action. | Generic error, no clear owner, unclear whether work happened. |
| Next morning | Why open it again? | Yesterday's saved result becomes today's starting point. | The demo ended when the terminal closed. |
| Recommend it | Can I explain it to somebody else? | A shareable recipe and one paragraph describing prerequisites. | “It's hard to explain, just clone these repos.” |
| Contribute | Will anyone use or maintain my change? | A small bounded task, known compatibility target, review expectations. | A permanent support obligation for an unstable interface. |

This is why I would distinguish **attention**, **trial**, **first success**, **repeat use**, **recommendation** and **contribution**. A project can be extremely good at generating interest while failing almost everyone who tries to become a regular user.

## 3. Strengths — what I would protect

### S1. The protocol can show its work

The [root README](../README.md) demonstrates a file picker and a readable reply. The implementation goes further: aliases, stage selection, declared inputs, effective calls and a distinction between progress and completion. These are ingredients for a product that explains the handoff instead of simply blinking and returning an exit code.

**Why a user might care:** they can learn by modifying one working example. **Why it may not be enough:** a wire transcript includes bookkeeping a person shouldn't need on day one. Show the ordinary invocation first, make the routed messages one expansion away. Keep that expansion useful enough for a curious user to become a contributor.

### S2. A small node can have more than one audience

An application's output can be useful to a shell, a UI, another application and a test. That is a plausible reason to write an integration even when an application already has its own CLI. The best demonstration isn't a giant orchestration. It's a tiny capability unexpectedly becoming useful somewhere else.

**Prove it:** make a Git summary feed both a draft preview and a local notebook. Replace Git with a manual thought. Neither sink should change. If the adapters are tightly coupled, this is a goal rather than an achieved strength.

### S3. Local operation removes one kind of hesitation

A local workflow can operate on a plane, without a hosted account or a remote model. This is attractive for project context, personal notes and long-running jobs. A plain artifact such as Markdown can outlive the project, reducing the fear of adopting a niche tool.

**Don't overstate it:** local does not mean private by definition, nor does it mean every optional node is offline. Tell people which demo works without the Internet after installation, what local diagnostics are retained and what optional features contact an external service.

### S4. The project has more than a paper protocol

There are [client libraries and starters](../../spore-client-libs/README.md), [core nodes](../../spore-core-nodes/README.md), real test fixtures and [platform build work](../../spore-install/README.md). That is a meaningful advantage over inviting strangers to implement an entire idea from a blank page. The guard walkthrough demonstrates how much can be learned from a small in-memory fixture.

**Convert that into adoption:** one starter should give an author an immediate success, a meaningful failure and a second consumer. A new node that answers only its own bundled example doesn't yet demonstrate why membership in a shared environment is valuable.

### S5. An author with real workflows is an advantage

Your Git, alias, shell and notes experiments give you a continuous source of believable problems. You can change the protocol and feel the consequences the next morning. That's a powerful feedback mechanism for a small open-source project.

**The counterweight:** you know where all the pieces live. You can spot a missing daemon, rebuild a native library or interpret a module name without noticing you did it. Your own successful install is weak onboarding evidence. Ask someone who hasn't watched you develop the project.

## 4. Weaknesses — what I would fix before seeking attention

### W1. “OS” is memorable and expensive

Spore OS sounds like something a person might boot, install on a partition, run in a VM or use instead of their desktop. An IPC protocol is not what many readers will expect. Then “local-first IPC protocol” tells a different audience something accurate but offers little immediate reason to try it.

**My call:** keep the name for now. Test a functional subtitle before renaming anything. Example: **“Make the apps you already use work together on your computer.”** Follow it immediately with a concrete before/after. For a developer-facing page, try **“Expose one local action. Use it from a shell, another app or a launcher.”** Ask people what they think they must install *before* explaining the project.

### W2. The installation bargain is upside down

The local [installer README](../../spore-install/README.md) describes local builds, system paths, service registration, a Linux systemd requirement and native dependencies. The [release tooling README](../../spore-os-releases/README.md) describes a separate publication and catalog flow. I would verify the current actual download path before repeating either document's release-status claims. Multiple apparent authorities already create a question for a newcomer.

**The problem isn't simply command count.** A trusted tool can justify a substantial install. An unknown tool asking for a service-level commitment before demonstrating value cannot rely on that trust. Offer a clearly labeled recorded or fixture-based tour, then a current supported install path with an equally visible removal path. Do not suggest the fixture has demonstrated actual OS integration.

### W3. The most impressive stories may require unfinished pieces

The most exciting examples involve selecting a watch, reopening a job or previewing a policy decision. The current client and hub do not implement all of those together. A person who tries a polished sketch and finds a stub will not patiently distinguish the client repo from the hub repo.

Label examples **works in this build**, **prototype**, or **design sketch**. Build the public demo entirely from the first group. A boring workflow that produces a real result earns more confidence than a beautiful implicit promise about six future features.

### W4. A platform with no favorite application has a cold start

An app author asks how many users have Spore. A user asks how many of their apps already work. The wrong response is to recruit both populations at once and hope they manufacture each other's motivation.

**My answer:** ship one narrow, useful workflow that doesn't require an external ecosystem. It should still be worth keeping if no third party ever writes a node. Make the second and third actions natural extensions of that workflow. “Write a plugin for my platform” is a much weaker invitation than “here's the missing adapter that would make this work with your notebook too.”

### W5. Documentation is currently doing several jobs at once

An end user, node author, contributor and protocol designer need different starting points. The [development document](./DEVELOPMENT.md) is useful for a hub contributor; that doesn't mean it should be the first next step for somebody who wants to try an action. The spec is a poor substitute for a recipe, and a recipe is a poor substitute for a compatibility contract.

Give the landing page three doors: **try a workflow**, **connect an app**, **work on the hub**. Each door should explain one tested success without sending the reader on a tour of the organization.

### W6. Compatibility anxiety can prevent the first contribution

Alpha honesty is good. But “everything can change at any time” makes volunteering to own an integration a costly promise. The [spec review](./Spore-v0d3-Spec-vs-Implementation.md) identifies some mismatches that affect actual authors, from capability names and declared inputs to application invocation.

I'd publish one tiny compatibility island: a plain request and response, one manifest shape, one supported client starter and a tested pairing with a hub build. Explicitly reserve the right to change experimental features. An author can choose to depend on a small stable subset without demanding that all of Spore stop evolving.

## 5. Opportunities — places to meet users who already have a problem

| Opportunity | Why now or why this audience | Small credible invitation | Evidence against it |
|---|---|---|---|
| O1. Developers with personal command collections | They have already invested time making repeat actions easy. | Bring one real task. Show it from a second UI without rewriting its implementation. | Their shell function is faster and they never use another UI. |
| O2. Markdown and local-notes users who code | A saved handoff is useful without a proprietary storage layer. | Generate a preview from a repo, save a plain note, open it in the user's existing editor. | They only want richer features inside one notes application. |
| O3. Small desktop application maintainers | Repeatedly supporting integrations is tedious. | Turn one app operation into a callable action and see it immediately in two consumers. | A CLI or an existing D-Bus service already reaches everyone who matters. |
| O4. Local automation and accessibility enthusiasts | Different physical interfaces can invoke the same action. | Trigger the same workflow from keyboard and a large visible control; design with real participants. | Participants need reliable accessible UI features that don't yet exist. Do not market an untested accessibility claim. |
| O5. AI users who want repeatable actions | AI is useful for discovering workflows, less necessary for repeating a known operation. | Turn one accepted proposal into an ordinary user-invoked action usable without chat. | The host already saves and repeats the workflow with less setup. |
| O6. Maintainers of existing tools | They have users but limited appetite for a new runtime dependency. | Offer an optional adapter maintained outside their project and ask for feedback on just its data semantics. | Ongoing adapter maintenance costs more than the value it creates. |

**A potential opening I like:** publish an example where the AI is removed halfway through the demo. It helps establish the task and drafts the first note. Then you close the chat, go offline, and repeat the operation from the launcher. The audience sees the distinction between an intelligent suggestion and an action they own. Don't pretend existing tools cannot do this; show what sharing the action changes.

## 6. Threats — the alternatives deserve their strongest argument

### T1. The incumbent is “nothing”

The average inconvenience is often cheaper than adopting a platform. A developer who spends 20 seconds copying a branch name once a week is not a compelling target. Look for recurring context loss, brittle handoffs or expensive uncertainty about whether an operation happened. Ask for the last time the problem occurred rather than whether the concept sounds nice.

### T2. A model can write the glue once

The strongest AI alternative is not paying for a model on every invocation. It's asking an agent to create a local script once, reviewing it and binding it to a hotkey. That version is fast, local, comprehensible to its owner and requires no Spore service. For a fixed workflow with one caller I would frequently prefer it.

**Where the comparison gets interesting:** add a new UI, change a provider, handle a declined action and explain an unexpected result. Compare what has to be rewritten. Win on the second and third integration, not a prettier first diagram.

### T3. Existing ecosystems have the integrations

MCP hosts, automation suites, D-Bus, PowerShell, editor plugins, platform shortcuts and launchers solve overlapping pieces. Their quality varies, but their existing users and installed tools are real advantages. No reasonable evaluation should assume these ecosystems are incapable of state, streaming, permissions or UI.

**My recommendation:** interoperate at one useful boundary rather than positioning Spore as a replacement for all of them. If someone already maintains a task file, keep it. If their favorite notebook already exposes an API, use it. If a host can consume a narrow adapter, prove value there. Every mandatory rewrite is an invitation to decline.

### T4. The reputation cost of privileged desktop software

People who routinely try a new library may still refuse a new daemon, system identity, observer and logger. This is rational. Visible source helps a reviewer; it doesn't make the ordinary user able to audit everything. A clear installation inventory, local data description, scope statement and removal procedure reduce uncertainty. See [security design notes](./Spore-Security-Design-Review.md).

### T5. Maintainer fatigue and the integration graveyard

Each supported OS, client binding, store channel and external API adds another thing somebody must keep working. A catalog full of stale nodes can make a healthy hub feel abandoned. A volunteer may like writing the first version and have no interest in becoming its lifelong maintainer.

Keep a small tested collection, label who maintains each adapter and state the last verified compatibility pair. Make a graceful retirement path normal. I'd rather have three reliable recipes and a transparent experiment shelf than 40 cards whose status the user must discover by failure.

### T6. A community may form around one tool, not the platform

If people love the handoff tool and ignore the protocol, that is information, not failure. The right project might be a useful application with an extensible local architecture. Resist trying to convert every user into an infrastructure enthusiast. The platform can grow underneath a product that people care about.

## 7. Turn the SWOT into actual choices

### The third path I missed: recruit a co-experimenter

The two adoption paths in section 8 ask someone to adopt a utility or a developer platform. Neither is the right invitation yet. Ask for a small disagreement instead:

> I've got two local apps producing updates about a meetup. I wrote a timeline. Here's a page describing what the apps offer and six sample changes. Can you make something useful with them that isn't my timeline? You don't have to install anything permanently or maintain a node afterwards. I'd like to know where you had to guess.

That person might be an app author, a designer sketching a different output on paper, or someone who has actually run a meetup. **They answer different questions.** A designer can expose missing information. An operator can tell you if the combination is useful. An independent author can expose incompatible readings of the contract. Don't ask one enthusiastic developer to stand in for all three.

| Collision | What I'd do differently now | What would change my mind |
|---|---|---|
| Human-readable calls vs one author's unwritten conventions | Give the other author the example before showing them your UI. Ask what happens when the same item arrives twice. | If they need to copy your reducer to get the answer, the behavior isn't specified yet. |
| Local control vs established APIs | Give a file-based version the **same** record format, field selection and correction rules. Charge both versions for real setup. | If the only win comes from the common format, publish the format. Don't credit the hub for it. |
| Few users vs the need for multiple independent implementations | Pick one occasion, two inputs, two unlike outputs. Let one author supply just one corner. | If both outputs really need intimate knowledge of each source, narrow the domain or abandon the common interface. |
| Future sharing vs present trust | Treat an additional local view as a different reader even on your own screen. Give it a smaller, read-only result before rendering. | If it needs the owner's full history to show “two minutes left,” don't expand the audience. |

**What I would not do:** wait until the local protocol is “finished” before considering other people. Write the future recipient's expected experience now, including an invitation declined and a device returning after access ended. Use those scenarios to catch local assumptions. Don't build the remote service to run that thought experiment.

### When the question becomes adoption

These are still the combinations I'd act on once someone wants to keep the workflow. Each ends in a reason to stop investing.

| Combination | Concrete bet | What would make me abandon or change it |
|---|---|---|
| S2 reusable actions + O1 command collections | Wrap a task people already use. Show the same action through a shell and a second UI. | Nobody cares about the second entry point, and the original invocation is easier. |
| S3 local artifacts + O2 notes | Save a work handoff as Markdown in a directory the user chooses. No mandatory account, migration or hosted model. | Users care only about capabilities specific to one notes app. Make a focused plugin instead. |
| S1 visible handoffs + T2 generated glue | Explain the effective call and distinguish refusal from unknown outcome. | The explanation contains no information beyond what the existing task runner already prints. |
| S4 real libraries + O3 application authors | Publish one maintained sample provider and a compatibility fixture, not seven new bindings. | The first independent maintainers all need a different runtime. Learn which one before choosing an SDK. |
| W2 install commitment + T4 trust | Offer a non-install demonstration, explicit component inventory and removal instructions, then an optional supported installation. | Interested users understand the offer but still reject a background service. Explore a narrower user-session model instead of polishing the landing page forever. |
| W4 cold start + T5 maintenance | Ship one curated bundle whose parts work together; no general store dependency for the first exercise. | Keeping one bundle working consumes more time than you can sustainably give. Narrow the supported combinations. |
| W6 compatibility + O6 existing tools | Pick a tiny stable interface and keep participating apps independently useful without Spore. | Each provider needs a completely different contract. Support fewer domains instead of inventing a universal schema. |

### What I would postpone specifically for adoption

- **More languages before independent demand.** A binding is an ongoing obligation. Ask a potential author to describe an integration they would actually maintain if the binding existed.
- **A large general marketplace.** Until the catalog contains several maintained workflows, curation and compatibility matter more than browsing and rankings.
- **Multi-machine networking as the headline.** It expands the trust, support and onboarding questions before the single-machine value proposition is established.
- **A full GUI recreation of every hub subsystem.** Start with a result, an action picker and one excellent explanation of failure. The ability to inspect everything is not the same as knowing what to do first.
- **A manifesto about replacing a competitor.** An optional collaborator has an easier installation story than an ideological replacement.

I would **not** postpone accurate permissions, a clear data policy, recovery or a working uninstaller. Those affect the initial decision to try the project. They are not enterprise features.

## 8. Two plausible projects hiding inside one repository

### Path A: a local utility that happens to be programmable

**Promise:** “Leave a handoff for tomorrow without changing your Git workflow.” The ordinary person never needs to know the daemon's name. Their artifact is a useful note. Later, they discover they can change how it is produced and where it goes.

**First ten people:** choose people who regularly switch between multiple repositories and keep personal development notes. Ask them to bring a real example from the previous week. Don't screen for people who already like new IPC systems; that selects for enthusiasm rather than need.

**What might happen:** the handoff is valuable, but users don't customize it. This is a success for a utility. It is not yet validation of a broad platform. Resist adding more configuration to force interest in the underlying architecture.

### Path B: infrastructure for authors of small desktop applications

**Promise:** “Expose one action from your existing app and get an immediately usable second interface.” The first consumer could be the shell. The second could be a tiny independent fixture invoking the same action. An author can see the return on their work before there are thousands of users.

**First ten people:** maintainers of small local tools with a meaningful operation already implemented. Ask what integration requests they keep getting. An app whose author has never wanted a second interface is a poor test subject.

**What might happen:** authors like the protocol but refuse to require their users to install the runtime. Then optional adapters, distribution and the “app still works without Spore” story become more important than another router feature.

### A fair comparison

Build one shared demonstration. Record two short introductions to it. Version A starts with resuming work from yesterday's note. Version B starts by adding a small summary provider and immediately calling it from two interfaces. Show each to a few appropriate people. Ask them to do the next step without you.

| Observe | Strong A signal | Strong B signal |
|---|---|---|
| First question | “Can it put this in my notebook?” | “Can I expose this action from my tool?” |
| First unaided action | Bring their own repo and save a note. | Modify the fixture and run it from a different caller. |
| Unprompted return | Use it on another day. | Bring another capability or report an interface issue. |
| Referral | Send an actual handoff recipe to a colleague. | Ask another maintainer to consume their node. |

If both introductions mostly produce “cool idea” and neither leads to action, change the example before changing the architecture. If the same person lights up at both, study the transition between user and author. That may be the most important part of onboarding.

## 9. How to get the first independent users without pretending to be a company

### Phase 1 — find a repeated annoyance

Start with a handful of conversations, not a general announcement. Ask about recent behavior, then show the smallest example. Good questions:

1. “Show me the last time you stopped midway through something and returned a day later.”
2. “How did you find out what to do next? What did you have to reopen?”
3. “Which parts of that process are already solved well enough?”
4. “When did you last write or install a small tool to fix this?”
5. “Which components would you refuse to install for this amount of benefit?”

Don't ask “would you use an extensible local-first automation platform?” A polite yes costs nothing. A person showing an ugly script they have maintained for three years is much better evidence.

### Phase 2 — the quiet install

Give a volunteer the exact link a stranger would receive. Tell them the project is alpha, what kind of test environment is appropriate, and that stopping is completely acceptable. Don't require them to use private repositories or real credentials. Use a disposable sample project or fixture first.

Watch with permission. Stay quiet unless they ask for help or you need to prevent an inappropriate change. Record the first sentence they say when confused. If you have to explain an undocumented component, record it as an onboarding failure rather than a success rescued by the author.

```text
Participant's own goal:
What they thought Spore was before starting:
Platform / supported setup:
First action they tried:
First place they hesitated:
First point where author help was necessary:
Time to a useful result, excluding interruptions:
Could they tell where the result was saved?
Could they explain what remains running?
Could they find how to remove it?
What did they say they'd use instead?
What, if anything, did they ask to customize?
```

**Illustrative gate, not a rigorous study:** after five suitable trials, I'd want at least four people able to explain what they're installing, three able to complete one useful action without live coaching, and two who return another day for their own task. A result of two out of five isn't a population estimate. It's a reason to ask those two what was unusually valuable and the other three where the bargain failed.

### Phase 3 — a small public invitation

Pick one community where the workflow itself is on topic, respect its rules and disclose that you made it. A project-specific developer discussion, a local Linux group or an existing open-source project's integration discussion may produce better feedback than a general launch. Ask for one task, not generic stars.

**Possible post, only after the demo really works:**

> I kept losing my place when switching between Git projects. I made a local tool that saves a short Markdown handoff with a repository summary and the one thing I meant to try next. You keep the note and your existing editor. The interesting part is that the Git summary and notebook are separate actions; either can be replaced.
>
> This is an alpha and it uses a local background service. Here's a short no-install walkthrough, what's installed and how to remove it. I'm looking for a few people who already keep project notes to tell me whether this saves a real step or just replaces a script with more machinery.

**Why this framing:** it describes the outcome, mentions the cost, gives a way to decline installation and invites a criticism the project can learn from. It does not require a reader to agree that a new platform should exist.

### Phase 4 — help one person help the next

The first community milestone I'd celebrate is a user accurately answering a second user's question while you're offline. That means the project has an explanation someone else can hold in their head.

Record recurring answers as small public recipes: symptom, what to check, what the result means and what to do next. Give people a way to share a minimal, non-private example. Accept a documentation correction as a real contribution. Don't require a newcomer to become an ongoing maintainer just because they fixed a typo in a manifest.

## 10. A contribution ladder for a volunteer project

| Time someone can offer | Useful contribution | What the project must supply |
|---|---|---|
| 5 minutes | Tell you what they thought the demo did or where they stopped. | A clear question and a place to answer without a large diagnostic dump. |
| 15 minutes | Correct a recipe or add a platform note. | A single authoritative document and a way to preview changes. |
| 30–60 minutes | Add one ordinary transcript with expected outcomes. | Fixture format, example and exact local test command. |
| An evening | Adapt one existing tool to the tiny contract. | A starter, test peer, named compatibility target and no need for a public release. |
| Several evenings | Maintain an optional adapter. | Clear ownership, release expectations, review response and a way to hand it over or archive it. |

**Open-source credibility detail:** the [hub README](../README.md) names Apache-2.0, while source files such as the [manifest implementation](../spored/internal/manifest/manifest.go) carry AGPL-3.0-only SPDX headers. I wouldn't infer the legal conclusion from those two observations. I would reconcile which terms apply, per component and distributed artifact, before asking unrelated maintainers to adopt a library. Ambiguous licensing information creates a perfectly reasonable reason for a cautious person to postpone integration.

## 11. What to measure without building a tracking system

For a local-first open-source project, a small voluntary diary and issue reports may teach more than analytics. Don't collect command histories or private workflows to prove adoption.

| Signal | Meaning | Easy misleading substitute |
|---|---|---|
| A stranger describes the project accurately after one minute. | Positioning is understandable. | They repeat the tagline verbatim. |
| An unaided volunteer produces a result they keep. | The onboarding path works for somebody. | A successful binary download. |
| The volunteer returns on a different day without prompting. | There is a recurring use. | They opened it twice during a demo. |
| Someone changes a producer or a destination. | Composability has concrete value. | Number of theoretical possible connections. |
| Someone gives a useful answer to another user. | Knowledge is escaping the maintainer's head. | Number of chat members. |
| An independent adapter keeps working across one update. | Compatibility and maintenance are becoming credible. | Total repos created once. |
| Someone uninstalls cleanly and tells you why. | A trustworthy exit and useful feedback. | Counting an abandoned service as an active user. |

### Interpreting disappointing results

- **People understand it but won't install:** investigate the cost, trust model and packaging before writing more features.
- **People install but don't finish:** walk the setup path. Record the first dependency or error that required local knowledge.
- **People finish but don't return:** suspect the problem is not important or frequent enough. A better install wizard won't create a recurring need.
- **People return but never compose:** you may have a successful application and an unproven platform. Support the application and quietly test one second use.
- **Contributors appear and disappear:** ask about compatibility, review response, maintenance obligations and setup burden before assuming they lost interest in the idea.
- **People use it but never star the repo:** congratulations, you may have made a useful tool.

## 12. Four trials before a public rollout

Run these in order, not on a calendar. Stop when you have new information. You don't owe the project four more features just because you set aside four evenings.

| Trial | Principal question | Deliverable | Stop or continue |
|---|---|---|---|
| 1. Paper | Can we agree without looking at the code? | Six changes in a mock session. Two people independently draw the private history and current public display after each. | Fix disagreements about meaning before changing transport. A paper pass proves no implementation. |
| 2. Local | Does the separation survive closing the original UI? | Two sources, ordinary snapshot calls through the real hub, two views. Start late, correct one item, remove a source. | If a view needs yesterday's UI to be running, move ownership to the appropriate source or session app. |
| 3. Independent | Does a new view require a coordinated release? | A different author uses the small public contract. Record questions, edits to existing participants, adapter work and every extra permission requested. | Allow configuration and explicit grants; count source, hub or coordinator **code** edits. Explain each one before expanding the API. |
| 4. Counterexample | Did we validate a protocol, a format or an app? | Repeat the change with a plain data file or native interface. Then try a second domain with different timing or privacy needs. | Keep only the promises that survive both. If the second domain has different semantics, it may deserve its own contract. |

For an independent author, give them whatever SDK they prefer that's already supported. The Go and C paths share native machinery here; two languages alone don't prove two independent wire implementations. A genuinely independent interpretation of the **application contract** is still valuable. Say which you tested.

Afterwards, use the quiet-install and return-visit tests in sections 9–11. Keep a recognizable demo and removal instructions. Change only one thing between trials if you can; otherwise a better installer can look like a better protocol.

## 13. My actual recommendation

I'd trade the first five installs for **one surprising second view that survives a change to the first source**. Then I'd go looking for those five installs. The order matters: an editor plugin might win the adoption contest while answering almost none of the questions you set out to explore.

**The strongest argument against my revision:** “validate the protocol” can become an unlimited license to invent infrastructure. Put an end date on the first attempt. After two focused sessions, show a concrete interaction or a written disagreement worth settling. If all you've produced is more hub machinery, cut the example in half. If all you need is a one-off report, let the Git helper or a file win.

**My dividing line:** keep the local core deliberately small and test it hard. Treat the shared timeline vocabulary as optional until a second domain needs it. Treat an additional device, an always-on service and a second person as three different commitments. A good local result justifies investigating the next one; it doesn't certify any of them.

### Notes for the next experiment

```text
The one behavior two authors must agree on:
What the second view must never receive:
The change I'll request after both sides work:
Which old components had to change and why:
What the same file format without Spore could do:
The first user I can describe without using the word “everyone”:
The thing they did last week that I want to improve:
Their current best alternative, including an AI-generated script:
The thing they get to keep even if they uninstall:
The first moment they might refuse installation, and why:
What I could demonstrate without a new API:
Which project I'd stop maintaining to keep the demo reliable:
Which observation would convince me the idea isn't landing:
What would count as success for me even if it stays a small project:
```

Further reading in this folder: [ten experiments and the AI/MCP counterarguments](./Spore-Protocol-Design-and-Potential.md#15-ten-experiments-that-might-justify-spore), [security and the cost of trust](./Spore-Security-Design-Review.md), [Guard flight walkthrough](./Spore-Guard-Flight-1.md).
