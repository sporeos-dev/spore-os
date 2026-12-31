# Spore OS | Protocol design and potential

**30 December 2026 · Opinion, sketches and experiments.** For the written contract, discrepancies and test evidence, use [v0d3 spec versus implementation](./Spore-v0d3-Spec-vs-Implementation.md). Sections 1–13 here are the corresponding opinions. Section 14 proposes edits. Sections 15–19 preserve the first flight's experiments, business comparisons, criticisms and interview guide.

**My revised answer after reading your three-layer description:** don't skip the timeline. Skip making it the mandatory home of every application. Make it the first view you're willing to throw away. If the sources keep working, another author can offer a very different view, and the operator can choose what goes where, you've demonstrated something more interesting than a well-designed feed.

- [[#Does the approach fit your goals]] — where I think you're right, where I'd change course, and what would convince me otherwise.
- [[#20. The timeline as a protocol experiment]] — run a meetup from two apps, then throw away the original display.
- [[#21. What the three layers change]] — the star, the mesh, a satellite, two hubs and finally two people.
- [[#22. New things to make when the user owns the connections]] — six inventions and a reason to abandon each.
- [[#23. Six more businesses seen from the middle]] — which part of an established product could become an optional peer?
- [[#24. What I would build next]] — a short sequence with stopping rules.

**The idea in one sentence:** Spore lets people decide which applications work together, which parts of the result each participant receives, and which connections survive when an application is replaced.

## Does the approach fit your goals

**I'd keep the architecture and change the order in which you try to prove it.** You're building from the inside out: a local hub, a language, clients, core services, eventually other machines and people. That's a sensible order for *implementing* it. I'd work backwards for *designing* it. Take one experience with two people who disagree about what to share, reduce it to two local applications, and see which facts the local model must be able to express. You can learn that without writing a network transport.

Your most distinctive goal, as I understand it, is that **the user gets to be the integrator without having to become the maintainer of a bespoke integration**. That's a much harder standard than “an application can call another application.” Here's how I think the current bets fare against it.

| Goal | How your approach helps | Where it works against you | My call |
|---|---|---|---|
| Validate the protocol locally first | A single machine makes identity, routing, refusal and disappearance observable without network noise. | A shared clock, filesystem, login and author can make a bad distributed assumption appear correct. | **Keep.** Simulate disagreement, stale observations and absent participants locally. Don't call that proof of federation. |
| Make applications peers instead of plugins | Processes can have their own release cycles, storage and UI. The hub gives them a rendezvous point. | Whoever controls names, defaults, mandatory UI and admission can become the new host. Open source alone doesn't prevent that. | **Keep the star.** Require an independent input and output to work without a change to first-party code. |
| Put configuration in the user's hands | A human-readable action can be explained, saved and invoked in more than one place. | Typed commands give programmers choices. A non-programmer still has to discover compatibility, select a provider and understand what will change. | **Invest here before more verbs.** Show one current connection, why it was chosen, and how to change or undo it. |
| Give composition a Unix-like feel | Small operations and predictable completion make experimentation cheap. | A process you start, a subscription you detach from and a remote request with an uncertain outcome don't behave like one finite pipe. | **Keep the language small, not the distinctions.** Preserve short syntax for easy cases; expose the differences when they affect recovery. |
| Make OS facilities safely reusable | A narrow timer or presentation action is easier to reason about than giving every participant a broad OS interface. | Wrapping a powerful service in IPC doesn't narrow what the service can do, or confine other processes. | **Start with narrow operations.** Judge the design by what still works when a permission is refused. |
| Make an app usable on a second device without a second daemon | A thin satellite can render state published by the local owner. | The hub now owns availability. If it sleeps, a satellite cannot conjure a current answer. | **Good trade for displays.** Reconsider for alarms, offline editing or anything that must keep running independently. |
| Make a local experience social almost for free | A second view over well-defined, shareable state can reuse the source without rewriting it. | A second person brings preferences, rights, unwanted invitations, competing edits and a right to leave. | **Aim for low incremental work for the app author.** Don't promise low responsibility for the platform. |

### The part I think you're underbuilding

Your backlog is rich in ways to **send** a message. Your vision is about who gets to **choose and revise the connection**. Those are different features. Imagine installing a second sound provider. When you run tomorrow's timer, which one will ring? If the answer is “whatever resolves,” “the user must learn a longer name,” or “change it in a different app each time,” the router may be correct and the core user promise still unfulfilled.

I'd make this the first piece of desktop UI, even if the UI is four lines of text:

```text
When the Thursday timer ends
  current destination: desk light, this room only
  sends:               finished, not meeting title or notes
  if unavailable:      show an alert here; do not choose another room
  [Try with sample] [Change for tonight] [Change default] [Disconnect]
```

That little panel makes three things separable: **the offer** (what an app can do), **the binding** (what the person wants connected here) and **the decision** (whether this specific exchange may happen now). The manifest is a plausible home for the first. I would start the second in a normal, replaceable application with an exportable settings file. The third belongs to the relevant policy owners. A preference should survive a restart; a one-time permission should not silently become a preference.

Here's the awkward bit: if the panel is the only implementation that knows how to join the two applications, it is the new host. Close it and invoke the arrangement from the CLI. Replace it and load the same settings. Distinguish the user interface from whatever service actually keeps the timer alive. That test exposes whether you've made configuration portable or merely moved it to a prettier place.

### The part I think you might be overbuilding

I wouldn't use “as sophisticated as AWS” as the acceptance criterion for the first permission model. Take the useful ambition: several independent owners can each constrain an operation, and someone can explain the outcome. Leave behind the expectation that a person operating a laptop should administer a cloud estate. If I need a policy editor to answer “can this light show that my timer ended?”, the design has failed your simplicity goal.

Likewise, one language binding with an honest sample that another author can extend is worth more evidence than seven bindings to the same untested assumptions. A second implementation is especially valuable when it **disagrees**. If two SDKs share the same parser, they tell you something about integration and less about whether an independent reader could implement the wire from the document.

### A fair challenge to the whole approach

Suppose I built the same two apps with a shared document format, ordinary native APIs and a tiny preferences panel. I might get the user-controlled connections without inventing an IPC language. **That is the comparison I'd be nervous about, and therefore the one I'd run.** Give that version the same good data model. Now add a new caller, retire a provider, decline one operation and change the default for one room. Count who has to release software, who has to edit settings, and who explains a failure.

- If the file and panel solve it just as well, the valuable invention may be a portable configuration convention. Publish it. Spore can be a good implementation without being required everywhere.
- If the independent app author wins but the operator is lost, keep the protocol work and put the next effort into selection and recovery.
- If the operator loves the arrangement but each new app requires your intervention, you have a promising modular application. You have not yet demonstrated a peer ecosystem.
- If a new participant can join without a coordinated release **and** the user can redirect it without calling you, I'd spend more time on the protocol even with a tiny audience.

**My own priority order for this phase:** user control over the connection, independent participation, predictable local behavior, then breadth of integrations. Security and honest limits are conditions throughout, not a fifth item to add later. If you instead decide your primary aim is a personal creative environment, I would happily reverse some of that: build the strange interaction you want to use tomorrow and let conventions emerge later. Just don't use success at one goal as evidence for the other.

## How to read the original verdicts

The first reading below asked what might attract users. Keep its rankings as answers to that question. For **protocol validation**, I would now prioritize a second independently written view over a polished utility, and a reversible change of route over a demonstration with many integrations.

> **My conclusion:** keep the small message language. Spend the next spec pass defining which participant is responsible for each promise. Spore already has a coherent request path, including several features the short reference barely mentions. The largest disagreements are about identity, completion, failure, and the difference between a declaration and a running feature.

## The opinionated reading

**My bet: Spore is most interesting when the person who wrote the caller has never heard of the person who wrote the next application.** If you write both nodes, keep them installed together and update them in lockstep, a Go function, a subprocess or a small script often wins. The hub earns its keep when one side can be independently replaced, discovered, authorized or observed. I'd judge every new feature by whether it makes that stranger-to-stranger handoff easier.

These are deliberately contestable judgments. The links under the chapter titles go to the evidence in the companion file. The blank lines are for your disagreements.

| My call | Why I feel strongly |
|---|---|
| **Best idea: a pipe between applications that returns an ordinary result.** | The next application needn't parse a progress bar. One operation can serve a person watching and another program waiting. |
| **Most underrated: `READY` is distinct from connected.** | A real desktop application has startup work. A platform that gets this right feels reliable before users even know the rule exists. |
| **Most dangerous convenience: implicit field matching.** | A change intended to improve one node's documentation can alter somebody else's pipeline. Make the effective operation inspectable before extending composition. |
| **Most overpromised: a manifest as a contract.** | A declaration the runtime silently loses is worse than missing documentation: it gives a careful author confidence they haven't earned. |
| **Most worth finishing: Watch.** | A selected, cancellable relationship is useful across editors, long builds and device UIs. Pub/sub alone does not naturally own that relationship. |
| **Best small experiment: Guard. Worst large experiment: general remote middleware everywhere.** | One veto point is understandable. A web of callbacks on requests, responses, broadcasts and each other makes it hard to predict what a command will do. |
| **First feature I'd cut from a deadline: general Mutate.** | Make transformations ordinary named calls until you can show a case that truly requires transparency. |
| **Product I'd build before another language binding: an explanation of the next handoff.** | Show the resolved node, inherited fields, permission subject and what is still unknown. It's the fastest way to demonstrate what Spore does that a text pipe doesn't. |

**The strongest case against my bet:** D-Bus already offers application services, methods, signals and activation. Unix tools already compose. PowerShell already pipes objects. Launchers and desktop automation tools already turn actions into workflows. Spore does not win by demonstrating any one of those things. It might win if a person can use the *same installed action* from a shell, another app and a local automation, understand the resulting handoff, and replace a participant without becoming an integration engineer.

**My test for a real advantage:** build the same small workflow in the incumbent tool. Then change one provider, one caller and one permission decision. Compare the repair work, not just how pretty the first demo looks. If the Spore version needs an adapter at every boundary, I'd take that as evidence against the core idea.

**My notes:** The feature I'd defend even if the rest disappeared is _____. The feature I love but cannot yet justify is _____. The integration that would change my mind is _____.

Jump straight to [[#15. Ten experiments that might justify Spore]] for the product brainstorm.

- [[#16. Ten businesses viewed as creative experiments]] — Zapier and nine other products, one specific job at a time.
- [[#17. What would actually be difficult without Spore]] — inventions worth trying, and the best case for building them another way.
- [[#18. What I think you might be missing]] — the criticism I'd most want someone to make if this were my project.
- [[#19. How to tell whether someone actually wants Spore]] — a ten-minute first conversation, signs to listen for and what to do with the answers.

## 1. Which implementation counts

[Compare with the evidence for section 1](./Spore-v0d3-Spec-vs-Implementation.md#1-which-implementation-counts).

### Verdict 1 — Sell the handoff, not the operating system

**Strong:** the same action can be discovered by a person, invoked by an application, and composed with another action. A node author who exposes `notes.capture` once could make it available to a shell, a launcher and a Git workflow. That is a more concrete product promise than “the PC is one unit.”

**Weak:** the object metaphor makes the hard parts disappear in your head. Calling a function doesn't normally ask another person a question, launch a process, lose its connection in the middle, or accidentally refer to a different provider after installation. Spore does all of those. I'd use the object metaphor for the opening paragraph and retire it before the first technical example.

**The uncomfortable alternative:** if the destination is always a known executable, explain why the author shouldn't ship a CLI and use a shell function. “They get a manifest” isn't enough. “The same operation becomes available to other apps without those apps spawning and parsing my executable” is a better answer. Test it with an app that has no terminal.

**My note:** The first integration I'd show a non-programmer is _____. The part of that demo I couldn't reproduce with a shortcut in five minutes is _____.

**First spec addition:** define *wire spelling*, *fully qualified capability*, *owner*, *original requester*, *actor*, and *responder*. Six short definitions will remove more ambiguity than six new grammar productions.

## 2. Requests and final replies

[Compare with the evidence for section 2](./Spore-v0d3-Spec-vs-Implementation.md#2-requests-and-final-replies).

### Verdict 2 — Keep the grammar small and make the client API more generous

**Strong:** one logical reply is a constraint I'd defend against almost every extension. It lets a caller decide when it can move on, and it lets a test say something stronger than “a success-looking line appeared.” The global handle also makes a conversation easy to recognize in a trace.

**Weak:** making every ordinary application author manage global correlation is a poor trade. The first hour of writing a node should be spent implementing its capability, not inventing a unique ID scheme, synchronizing a pending map and remembering which callback can block. I would treat manual handle management like manual memory management in a high-level language: expose it for unusual jobs, don't make it the introductory lesson.

**My SDK vote:** provide a per-call completion API before adding more transport syntax. I would prefer one *terminal outcome* with distinct success, remote rejection, cancellation and local failure branches. Let a language expose that as separate callbacks or a result type. Don't require authors to inspect a pair of nullable response pointers in every routine, but don't split success and failure into independently registered global lists either. The hard problem is making exactly one branch own cleanup.

```text
Sketch, not an existing API:

clock.get_time(timezone: UTC)
    .onSuccess(display)
    .onRejected(showProviderMessage)
    .onCancelled(closeWithoutComplaint)
    .onTransportFailure(showConnectionProblem)
```

**Where I'd disagree with myself:** a tiny C client may reasonably prefer one callback and a tagged result. A blocking call in Go can be the cleanest thing at the top level. The invariant belongs to the protocol; the ergonomics should be idiomatic per language. Don't make Swift or Dart inherit the shape of the C interface simply because C is the common implementation.

**My note:** Write the shortest plausible node that makes two dependent requests. How many lines describe user work? How many describe handles, callbacks and lifetimes? _____

**Decision:** is trailing handle placement canonical output, or the only valid input? I would encourage trailing handles in generated ordinary requests, document the other accepted positions explicitly, and distinguish the stricter watch frame shapes. Otherwise a conforming producer and a strict new consumer could disagree on messages already generated by the hub.

**D02 recommendation:** define the stable *code* as `HandleInUse` whenever a live handle blocks a new operation. Keep the component as context. Add ordinary and synchronized expectations beside `TestPipeRejectsInUseHandle`. Until clients migrate, describe both legacy outcomes. Changing the spelling is observable, even if the router control flow stays identical.

## 3. Arguments streams and pipes

[Compare with the evidence for section 3](./Spore-v0d3-Spec-vs-Implementation.md#3-arguments-streams-and-pipes).

### Verdict 3 — This is the feature I'd build the project around, with one serious reservation

**Arguments:** I like the readable wire for something a person will type. I dislike the amount of agreement required among the parser, raw scanner, top-level reserved-field scanner, stream header parser, pipe splitter and output encoder. Each makes sense locally. Together they define the language that users actually experience. I'd rather maintain fifty beautiful disputed examples than add a second quoting mode. If a single quoted filename changes meaning between a normal request and a pipe, users won't care which parser was technically correct.

**Streams:** separating the progress display from the completed value is excellent. I'd keep it even if the rest of the protocol changed tomorrow. My objection is to treating “show it now” and “keep a copy forever until completion” as the same requirement. A compiler log and a generated Markdown document can look identical on screen. The useful final result of the former may be a count, an exit status and a log reference. The useful final result of the latter is the literal text. Make that distinction at the capability design level before inventing more frame types.

**Pipes:** implicit matching is delightful until two independently named things happen to agree on a key. Imagine a first node returning `path` for its *input directory*, and a second node interpreting `path` as its *output destination*. Both manifests can say `type: string`. Both parsers are right. The workflow is wrong. A transport agreement isn't a semantic agreement.

**What I'd build:** first a preview showing the source of each effective input. Then one explicit field mapping mechanism if the evidence warrants it. I would not start with an expression language. A useful preview could look like this:

```text
write will run on com.example.notes
  title      from previous.title
  body       from previous.summary  [explicit selection proposed]
  notebook   from caller
  path       not forwarded
  note_id    unknown until the provider answers
```

This is an interface sketch, not supported wire grammar. It should be possible to display unknowns without running earlier stages. An “explain” button that creates a file in order to find out where the file would go is worse than no button.

**The best argument for doing nothing:** a concise convention can be more useful than a complete type system. `path` really does work across a lot of file-oriented commands. I'd collect ten real pipelines, then see whether people repeatedly need renaming, selection or conversion. Add the smallest operator that fixes the most observed failures.

**My note:** The most valuable natural field match in my ecosystem is _____. The most misleading one is _____. What should happen if an update creates a new match in an old working pipeline? _____

| Situation | Current behavior or evidence | Spec improvement |
|---|---|---|
| Several fields interleave | Each has its own body and completion bit. | Say order matters within each field; close order needn't match declaration order. |
| Empty field | Can complete with an empty string. | Distinguish empty from absent. |
| Working chunk | Visible live but omitted from the assembled body. | Clarify whether a literal chunk beginning `//` needs an escape or different chunking. |
| Successful final status while a field is open | Invalid completion, hub-generated failure in focused tests. | Specify the terminal result and cleanup. |
| Ordinary provider error with unfinished fields | Unfinished fields omitted; completed fields may survive. | Include an error transcript, not just success. |
| Already invalid frame sequence followed by provider error | Existing error can survive without streamed fields. | Define whether partial output is authoritative. |
| Bad opening | A focused test expects the request handle not to be consumed. | Distinguish a rejected frame from a terminal failure. |
| Downstream pipe | Awaits completed response before forwarding fields. | Say this is not a byte-stream pipe. |

## 4. Broadcast and subscriptions

[Compare with the evidence for section 4](./Spore-v0d3-Spec-vs-Implementation.md#4-broadcast-and-subscriptions).

### Verdict 4 — Keep it deliberately disposable

**Strong:** fire-and-forget is one of the clearest choices in the project. Don't apologize for it by adding retries, durable history and acknowledgements one special case at a time. A subscriber can be absent without turning every publisher into a failure-handling system.

**Weak:** many tempting products need *current state*, not an event. A tray icon subscribing to “music changed” just after the song starts might show nothing for four minutes. The code can work exactly as specified and the product can still feel broken. That's an API design problem, not proof that the broadcast bus needs to remember everything.

**How I'd tackle it:** pair `player.current` with `player.changed`. Start listening, read a snapshot, and reconcile any overlap using a provider-owned revision if ordering matters. A snapshot followed by subscription can miss a change in the gap. Subscribing first and ignoring ordering can let an older event overwrite a newer snapshot. Decide how much correctness the particular UI needs.

**Litmus test:** if losing one notification is unacceptable, don't build the operation on a notification alone. Require authoritative state or an explicit acknowledgement. If nobody is listening, a valid tick should be boring, not alarming.

**My note:** List three events. Mark each as “fine to miss,” “must reconcile,” or “must confirm.” Which of them are actually requests? _____

**Proposed wording:** “The hub delivers a publication only when its sender owns the resolved topic. On rejection the hub does not deliver the message and may emit a diagnostic witness event. Publication never produces a response.” If delivery confirmation matters, introduce an ordinary request whose result has defined meaning. Do not make only some publications silently become request/response.

## 5. Watch

[Compare with the evidence for section 5](./Spore-v0d3-Spec-vs-Implementation.md#5-watch).

### Verdict 5 — Worth building, provided you can explain why unsubscribe isn't enough

**Strong:** a watch can make the provider responsible for a selection and its natural end. “Tell me about this directory until I leave the project” has an owner, cost and lifetime. Creating a global topic for every selection or broadcasting all changes to every caller to filter locally is an awkward alternative.

**Weak:** one long-lived token can start to mean subscription identity, pending request, job identity and permission lease simultaneously. Those are not the same resource. In particular, **a build should not die because a progress window closed** unless the caller explicitly requested that relationship.

I would write this example into the spec before the alarm:

```text
build.start returns job=47
window A attaches to job 47
window B attaches to job 47
window A detaches
the build continues; B sees the final event
later, window C reads the result of job 47
```

`47` belongs to the producer. A and B have independent watch handles. Explicitly cancelling the job would be a separate operation. In the directory case, by contrast, the provider may release the underlying OS watcher when the last subscriber leaves. This contrast tells a new author what `end` does more clearly than abstract lifetime terminology.

**If I'd cut scope:** no transparent reconnection in version one. Let clients ask for fresh state and attach again. Pretending a connection break didn't happen requires a position, a replay policy and a definition of what was missed. None is free.

**My note:** Name a watch where detaching the last observer should stop the underlying work, and another where it absolutely must not. _____

## 6. Guard and Mutate

[Compare with the evidence for section 6](./Spore-v0d3-Spec-vs-Implementation.md#6-guard-and-mutate).

### Verdict 6 — Do the Guard exercise; make Mutate fight for its existence

**Strong:** a guard can express a rule a standing grant can't. The same editor may be allowed to invoke a note reader today and tomorrow while the active project changes underneath it. A decision about one effective delivery belongs somewhere visible and testable.

**Weak:** “attach anywhere” sounds like a feature to the person designing the router and like a debugging nightmare to the person whose perfectly normal command stopped working. A request denied because a completely different application is asleep is a remarkable new failure mode. Don't make that possible without a visible, intentional dependency.

**My test for Guard:** can the person who installed a binding answer “what rule applied, who owns it, and what can I do about it?” without reading the daemon's source? A public error may need to stay deliberately generic. An authorized developer view still needs to distinguish a local veto, a missing checker and a timeout. Otherwise users will remove policy just to get their work done.

**My test for Mutate:** compare these two stories. A temperature conversion can be written as a named step; I would prefer that. A user wanting a consistent transformation applied to every export regardless of the initiating app might genuinely need a transparent hook. In the latter case, show the existence of the rule and the changed field names even if values must remain private. If the rule is mandatory, a failed transformation can't silently revert to the unmodified operation.

**My unpopular preference:** do not build a common “middleware” abstraction for Guard, Mutate, Hint and Witness yet. A hint timing out can be harmless. A required guard timing out cannot be treated as approval. A witness falling behind should not block work. A transformation changes what needs to be checked. The superficial similarity is a callback; the important behavior is almost entirely different.

**My note:** The first rule I actually want on my own workstation is _____. Could a named pipeline step, a narrower capability or an ordinary grant do it instead? _____

**Recommended first stable contract:** ordinary authorization before disclosure to a check; a guard can narrow, not grant; evaluate the effective inputs after stage forwarding and canonical resolution; no target publication on veto; one terminal result on the original operation. A veto on a result cannot undo the provider's side effect. A veto on a completed aggregate cannot retract live chunks already delivered.

The useful distinction is **what a transformer is authorized to change**. Rewriting `temperature=68 unit=F` into `temperature=20 unit=C` preserves a particular meaning. Replacing the target, principal, reply handle or status is a change to routing authority or completion semantics. Don't let a generic “return a new message” contract blur those categories.

| Design question | Narrow first answer |
|---|---|
| Input | Explicitly selected application fields, not the complete wire line. |
| Output | A validated change to named data fields. Missing, unchanged and delete are different outcomes. |
| Identity and correlation | Hub-owned; never selected by the transformer. |
| Order | Fixed ordered list, no implicit re-entry on a transformed message. |
| Failure | Define whether a transform is required. A failed required transform cannot be reported as a successful operation. |
| Relationship to Guard | The checked effective operation must match the delivered one. If the effective destination changes, resolve and authorize afresh under a deliberately designed contract. |

#### Where the two proposals meet

Imagine `notes.save` with an inferred destination selected by a transformation. Checking the original, unspecified destination and then delivering to a different one is not the same contract as checking the final destination. But a transformation service may itself require permission to see the original content. There are two decisions: permission to **disclose input to the helper**, and permission to **deliver the resulting operation**. Calling `Allowance.Can` blindly twice is not a solution because it can prompt or spend a one-use permit.

This is a reason to begin with local pure transformations and exact-capability guards. Keep remote attachment authority, deadlines and policy revision rules separate from frame spelling. The [Guard walkthrough](./Spore-Guard-Flight-1.md) contains a separate state-machine exercise and tests.

## 7. The seven roles

[Compare with the evidence for section 7](./Spore-v0d3-Spec-vs-Implementation.md#7-the-seven-roles).

### Verdict 7 — Keep the word “role” only if it helps the next node author

**Strong:** a role gives a tiny app a way to participate without implementing a general desktop framework. `stream` and `witness` are good opt-ins. `raw` is an excellent concession to how people actually type. Hint is the place where a new user might suddenly understand why the hub exists.

**Weak:** these seven things are not one kind of object. I/O advertises services. Stream opts into a view. Raw changes parsing. Hint participates in discovery. Witness observes other people's activity. Health and Test describe hopes for future infrastructure. A manifest author shouldn't have to infer the obligations of a role from its name.

| Role | My vote | Product question I'd use to challenge it |
|---|---|---|
| I/O | Keep, but give prompts their own contract. | Can I tell which UI will ask me, and what closing it means? |
| Stream | Keep. | Can a node with no live UI still obtain the entire useful result? |
| Raw | Keep as an explicit boundary, not a second general language. | Can a person tell whether the next pipe belongs to Spore or the application? |
| Hint | Invest. | Can I get from “what can this do?” to one correct invocation without a browser? |
| Test | Prefer portable scenarios over a mandatory runtime role. | Why should a passive provider implement a test protocol to be tested by someone else? |
| Health | Separate connectivity, readiness and usefulness. | Can it report “connected, offline account, local features still usable”? |
| Witness | Keep as a specialist tool, not a prerequisite for basic explanations. | Can I explain one failed operation without opening a firehose of unrelated traffic? |

**My biggest UI bet:** Shell and Witness belong in one application but not one undifferentiated timeline. A command should have a small expandable “what happened?” view. Show the route, important handoffs and outcome first. Keep the raw event stream one deliberate action away. A normal user shouldn't need to learn the word *witness* to understand why a command didn't do anything.

**My note:** Pick one role and write “If I declare this, I must _____. In return the hub will _____.” Which roles resist a one-sentence answer? _____

**Dynamic-docs decision:** add discoverability controls only after defining which surfaces they affect: general enumeration, prefix suggestions, direct `? fully.qualified.command`, generated docs and test inventories. “Hidden from discovery” should not imply “cannot be invoked.” An access decision belongs to policy, not documentation formatting.

## 8. Manifest and schema

[Compare with the evidence for section 8](./Spore-v0d3-Spec-vs-Implementation.md#8-manifest-and-schema).

### Verdict 8 — The manifest is the best candidate for Spore's long-term advantage

**Strong:** a genuinely accurate declaration can power at least four products: documentation, a command palette, composition and compatibility checking. Most node authors will tolerate filling out metadata once if they can immediately see it produce a better experience. Very few want to maintain four separate versions of a capability description.

**Weak:** if a valid declaration disappears at load, a required field is only sometimes required, or an example can't actually run, the credibility of *every* generated UI suffers. I'd ship fewer supported manifest features and make each one demonstrably useful. A beautifully strict editor schema whose advice the runtime does not follow is expensive theater.

**My opinion on `usage` versus stories:** a usage line answers “how do I call this?” A story answers “why would I install this node, which other apps participate, and what visible outcome should I expect?” Don't put the story into a giant command description. Keep short examples beside capabilities. Give the node a small optional set of scenarios with prerequisites, steps, expected results and side effects. Let a later test runner adopt only scenarios explicitly marked safe for automation.

**My opinion on `config` versus `state`:** a user-chosen notebook is configuration; the last synchronized revision is state. A default timezone from the manifest is a default, not evidence the user chose it. A credential belongs in an appropriate credential facility, not in a generic saved values map. Don't automatically persist every handshake override: a one-session choice can become a surprising permanent preference. Ask who owns a value and when it should expire before deciding how to serialize it.

**Decision I'd make before adding Python, Flutter or JS:** build a tiny corpus of manifests and the effective model each must produce. Let every new client show the same help and the same input semantics from those fixtures. A second language is a powerful spec test; a seventh language mostly multiplies the cost of the first ambiguity.

**My note:** The five fields I want an author to get right on day one are _____. The field I'd remove because nothing useful consumes it is _____.

#### A concrete editing pass on the example

Choose whether the local name is `get_time` or `clock.get_time`, then show both the canonical name and one accepted short call. A simpler, **illustrative authoring example**:

```yaml
id: com.example.clock
name: Clock
schema: SPORE/v0d3
description: Reports the local time.
app: ./clock
trust: standard
launch: lazy
namespace: hyphae
api:
  - name: get_time
    description: Reports the current time.
    usage: ['clock.get_time timezone=UTC']
    risk: benign
    inputs:
      - name: timezone
        type: string
        description: Timezone to report.
    outputs:
      - name: time
        type: string
        description: Current timestamp.
```

Canonical name: `com.example.clock.get_time`. The usage example is a human-facing shorthand; a complete wire request also needs a handle. The example does not imply that the `benign` label grants access automatically. Avoid presenting interpreter-plus-arguments syntax until installer, launcher, platform handling and the meaning of the executable path agree.

Recommended sequence: first decide effective defaults and retained fields; then align model and examples; then decide which additional keys should elicit warnings or errors. Keep backward-compatible parsing policy separate from the requirements imposed on newly authored manifests.

## 9. Installation handshake and spawning

[Compare with the evidence for section 9](./Spore-v0d3-Spec-vs-Implementation.md#9-installation-handshake-and-spawning).

### Verdict 9 — The lifecycle is stronger than the user experience it currently suggests

**Strong:** the distinction between installed, connected and ready is real engineering value. It allows a cold application to perform setup calls before handling the work that launched it. Keep that even if you simplify the prose to one diagram.

**Weak:** a generic spinner or “node failed” message throws the distinction away. A person waiting on a command needs to know whether the system is launching something, asking them to respond somewhere else, waiting for setup, or actually running their work. A different obscure module name for each failure is not a substitute for that story.

**The feature I'd build instead of more aggressive autostart:** for a slow first call show a small progression — “Starting Calendar → Waiting for Calendar to finish setup → Asking for today's events.” Keep fast calls visually quiet. This would expose real bottlenecks and make a timeout actionable without turning every call into a dashboard.

**For the future store:** “reinstall” and “upgrade” are not interchangeable verbs. The user expects an unsuccessful upgrade to leave yesterday's working app available, preserve configuration and explain any new access request. I would treat a boring recovery story as a launch requirement before building automatic updates. A manual update with an intelligible diff beats a polished silent update with an unclear failure state.

**My note:** If my most-used node takes 15 seconds to start, what should the caller see after 1 second, 5 seconds and 15 seconds? _____

## 10. Reserved names and real grammar boundaries

[Compare with the evidence for section 10](./Spore-v0d3-Spec-vs-Implementation.md#10-reserved-names-and-real-grammar-boundaries).

### Verdict 10 — Freeze the vocabulary until the exceptions fit on one page

**Strong:** punctuation makes a transcript readable. A developer can follow three calls and a stream without expanding a nested envelope. I'd protect that. A protocol that invites experimentation in a text box can earn a very different audience from a framework that starts with a project generator.

**Weak:** every new special prefix spends a little of that clarity. `timeout` is a perfectly reasonable application input until the application appears in a pipe. `|` belongs to the user, the hub or a raw provider depending on context. A user doesn't experience those as separate parsers. They experience one language that sometimes takes a word away from them.

**My preferred editorial exercise:** print twenty example lines on a sheet, including awkward filenames, literal characters and a half-typed hint. Give them to someone who has never read the source. Ask them to circle what the application receives. Wherever their answer differs from the actual output, improve the rule, the error or the example. Do not tell them to “just use the client library.” The protocol's case for being human-readable depends on this.

**My note:** The piece of syntax I would most miss is _____. The one I remember only because I implemented it is _____.

## 11. Errors and their audience

[Compare with the evidence for section 11](./Spore-v0d3-Spec-vs-Implementation.md#11-errors-and-their-audience).

### Verdict 11 — Optimize for the next action, not the implementation's vocabulary

**Strong:** `code`, `what` and the identity of the respondent are enough raw material to build excellent error UX. The separation between a remote refusal and a local transport failure in the Go client is worth preserving across bindings.

**Weak:** knowing the failing module was Mycelium, Persistence or NodePool is often less useful to the caller than knowing whether anything ran. `write` timing out before launch, while waiting for permission, and after the provider started work are three different recovery situations. Retrying all three automatically is the wrong abstraction.

My ideal **human rendering**, not a new wire format:

```text
Could not finish “save project note”.
✓ Read the repository summary.
✗ Notes did not confirm whether the note was saved.
  Check the notebook before retrying.
  Details: stage 2 · timeout · provider result unknown
```

Compare with a veto: “The note was not sent to Notes. Workspace policy declined this destination.” Those two answers lead to different next actions. Even if the public explanation must be vague, preserve the distinction between *known not dispatched* and *outcome unknown* wherever the system can establish it.

**I'd avoid:** an ever-growing global taxonomy for every third-party API error. Stabilize a small set of routing outcomes and let nodes own domain vocabulary. Test that an unfamiliar code is still displayed faithfully.

**My note:** Take the last three Spore errors that annoyed me. Which fact would have cut my debugging time in half? _____

**Recommendation:** publish a stable code vocabulary, example modules and an unknown-code compatibility rule. New endpoint modules should not require every client to update an exhaustive enum. If `Code.Module` is a stable wire format, say whether module names are extensible and whether clients must preserve the original string.

## 12. Trust risk and permissions

[Compare with the evidence for section 12](./Spore-v0d3-Spec-vs-Implementation.md#12-trust-risk-and-permissions).

### Verdict 12 — Trust is the wrong word for at least three of the things you want

**Strong:** you already separate an application asking to be installed from the user granting all of its wishes. Keep that. The most convincing trust UI might simply be an app that remains useful after the user says no to something.

**Weak:** a ladder from “untrusted” through “regular” to “trusted” makes a tempting global answer to a local question. I may trust a publisher to ship a real music player, trust it to read my music library, and absolutely not want it interacting with my work notes. Those statements are perfectly compatible. A single badge is a poor substitute for a scoped decision.

**My revision to declared vs earned trust:** separate *who says what this is*, *what evidence was checked*, *what the user chose*, and *what this operation is allowed to do*. Keep a compact UI summary if necessary, but don't throw away the facts behind it. I would call a verified artifact “verified,” not “earned trust.” Verification is an observation; preference is a choice.

**The strongest argument against a fully customizable policy matrix:** most people will never configure it, and the people who do will need a way to explain its result months later. Ship a conservative default, intelligible exceptions and a “why this decision?” view before a grid editor. Otherwise the policy becomes a second programming language with almost no debugging tools.

**My note:** Write three things a favorite trusted application still should not be allowed to do. Which of those restrictions can the hub actually enforce, and which belong to the OS? _____

Your declared-versus-earned trust idea is therefore worth a separate design pass. I would not rename the current values in the conformance patch. First specify the existing branches, then design a migration that can explain how each currently installed record will be interpreted.

## 13. Conformance notebook

[Compare with the evidence for section 13](./Spore-v0d3-Spec-vs-Implementation.md#13-conformance-notebook).

### Verdict 13 — Spend the next testing hour on a handoff, not another isolated happy path

**Strong:** the repository has small readable fixtures that let you explore nontrivial behavior offline. The pipe endpoint in particular is worth keeping as a teaching tool. **Weak:** a green fake peer can teach you that two components agree when really each component agrees only with its own author. The watch split is the clearest example.

I'd select **one** transcript shared by a real Go client, the real hub and a fixture provider before broadening the corpus. It should include a short name, a quoted value, two streamed fields, a downstream stage and a refusal. Then simplify it into smaller failing cases if it breaks. A cross-layer fixture should clarify which boundary failed, not replace all unit tests with one giant end-to-end test.

**My note:** The claim I'd least trust based on a single package's green tests is _____.

## 14. Editing and implementation order

### Verdict 14 — Separate correcting the book from changing the machine

**Strong:** v0d3 openly identifies unfinished designs. That gives you room to improve without pretending users already depend on every sketch. **Weak:** if normative behavior, implementation details and speculative examples all look alike, a contributor can “fix” the wrong side of a disagreement.

I'd give each section one of three explicit labels: **contract**, **current implementation note**, or **proposal**. A timeout constant usually belongs to the second; the meaning of an expired wait belongs to the first; a new kind of subscription belongs to the third until two sides interoperate. This keeps even a very short spec honest.

**My note:** If I had to freeze v0d3 tomorrow, I would promise _____ and explicitly decline to promise _____.

**My proposed resolutions** — [D01–D14 in the evidence note](./Spore-v0d3-Spec-vs-Implementation.md#discrepancy-index) describe what differs today.

| ID | Proposed resolution |
|---|---|
| D01 | **Resolve the spec now.** Preserve the tested identity rule. Don't give a delegated call additional power just to satisfy a sentence. |
| D02 | Pick one public code for an occupied live handle. Keep ambiguous names and duplicate pipe fields separate. |
| D03 | Keep fire-and-forget; specify a witness diagnostic, not a phantom reply. |
| D04 | Separate an endpoint obligation from delivery guarantees, local deadlines and cancellation. |
| D05 | Mark support by component. Don't advertise end-to-end watches yet. |
| D06 | Document a path now. A structured invocation is a separate design change. |
| D07 | Specify a single effective-default function and test it at the loading boundary. |
| D08 | Document the API and persistence semantics, not an obsolete filename. |
| D09 | Decide the intended developer editing contract; align both documents and lifecycle tests. |
| D10 | Distinguish supported roles from reserved experiments. |
| D11 | State observability limitations before promising playback or audit behavior. |
| D12 | Give them separate names and separate acceptance criteria. |
| D13 | Reconcile examples against the actual response boundary; distinguish stable codes from diagnostic components. |
| D14 | Keep Guard and Mutate provisional. Specify effective input, binding authority and result semantics before formal syntax. |

### 14.1 Patch A — correct statements without changing the wire

- [ ] `OVERVIEW.md`: show which APIs and roles are usable in the reviewed hub, prototypes, or reserved. Preserve the main local-first description.
- [ ] `GRAMMAR.md`: fix protected-operation identity to match the existing focused tests; add a small direct vs delegated table and clarify abbreviations.
- [ ] `REQUEST.md` and `ROLES.md`: repair the missing confirmations link. Separate prompt selection from stream progress. Describe what `READY` and an I/O reply do not mean.
- [ ] `BROADCAST.md` and `ERRORS.md`: remove the implied publisher reply; show subscription as a request and publication as a one-way operation.
- [ ] `ERRORS.md`: include the active, observable codes and modules; distinguish error channels and canonical hub capture.
- [ ] `SECURITY.md`: describe state-backed grant persistence and optional install grants. Mark unfinished topic-scoped behavior accurately.
- [ ] `MANIFEST.md` and schema: correct the executable example, use a non-duplicated local capability name, clarify type advice vs effective pipe input names, and remove the stale Hint comment.

This batch should not need a new transport version if it describes deployed behavior accurately. Errata should say when they correct previous contrary prose. Don't silently redefine old behavior that another client might have followed.

### 14.2 Patch B — decisions where code and prose cannot both stay as they are

| Question | My default | Compatibility cost |
|---|---|---|
| Handle occupancy | Use `HandleInUse` on all route types; continue recognizing earlier `Collision` during transition. | Error matching in older clients. |
| Trust omitted | Normalize deliberately at load and present the effective value consistently. | Persisted or tooling views that distinguish missing from explicit. |
| Developer mode | Choose and document separate manifest and executable change rules. | Rebuild/reinstall workflow and cache invalidation expectations. |
| Manifest strictness | Align retained fields before introducing strict rejection. | Older manifests may contain unused keys. |
| Topic first publication | Treat no listeners as normal on a declared topic. | Changes witness diagnostics, not receipt semantics. |
| Direct operation abandonment | Define cleanup and client-visible terminal behavior before expanding long-lived operations. | Observable timeout/retry semantics. |
| Caller waiting for a check | Separate helper deadlines and target timeouts. | Changes the perceived duration of a call; requires ownership and cancellation design. |

### 14.3 Patch C — features that genuinely need new contracts

1. **Guard:** first the local request-veto behavior, then trusted attachment and remote completion rules. The first experiment is useful without settling every other hook.
2. **Watch:** decide reservation lifetime, failure and disconnection behavior. Use the working client tests as a compatibility constraint rather than starting from an empty file.
3. **Mutate:** decide who may see which fields and what a transformation can change. Stabilize the final effective input before declaring it guarded.
4. **Test and health:** specify a minimum scenario and a bounded self-check independently. Don't force every node's user stories into individual command usage lines.
5. **Long-running process I/O:** design backpressure, cancellation, retained vs working output and input semantics as a separate contract. Today's pipe is dataflow between completed operations.

### 14.4 Four proposed paragraphs for a smaller spec

**Identity.** “An ordinary request is authorized for its original requester. A delegated call carries the actor and original requester separately. The actor receives the final response; eligible live response frames are directed to the original requester. Acting on a node's behalf does not make that node the hub.”

**Completion.** “The provider finishes an accepted call with one terminal success or failure response. Live frames do not finish the call. A local wait failure is distinct from a response and does not establish whether the provider completed the operation.”

**Composition.** “Each pipe stage is a separate authorized request. Only declared matching input names are inherited from the preceding completed result. Failure, cancellation or a conflicting explicit input stops later stages. Earlier effects are not rolled back.”

**Observers.** “A publication is delivered to current eligible subscribers without a response to the publisher. Witness copies are diagnostic and best-effort. Neither an observed incoming message nor a witness copy is proof that its destination executed the operation.”

### 14.5 The simplification I would keep coming back to

For every new feature, write down **who owns the operation, who is allowed to see it, what event completes it, and what remains if a participant disappears**. The current spec is at its best when those answers are explicit, as in the distinction between connection and readiness. It becomes hard to implement independently where a diagram looks complete but the observable contract ends one message too early.

## 15. Ten experiments that might justify Spore

These are hypotheses, not claims that another product can't do the job. I care about **what changes when the user changes their mind**. Proposed capability names below are sketches, not commands available in this checkout. “Today” means the underlying mechanism exists, not that the product nodes have been built.

**How to read the demos:** pretend you've installed the proposed nodes. Indented displays are what you might see on screen. Where there are arrows, each line shows one participant handing something to another. I leave off generated handles and transport metadata unless the identity of the operation is the point. Several steps require a small coordinating node; the existing pipe operator does not magically implement branching, storage, scheduling, or a GUI.

**If the ideas feel similar:** 1, 4 and 10 could use the same little notes app but solve different problems. In 1 you want to *remember what to do next*. In 4 you want to *save from anywhere*. In 10 you want two applications to *agree which project you're in*. Similarly, 2 explains what **would** happen, 8 what **did** happen, and 9 why a workflow **cannot currently** happen. They are different views over some of the same information.

| # | Experiment | Strong alternative | Why I'd even try Spore | Biggest missing piece |
|---|---|---|---|---|
| 1 | Git handoff at the end of a work session | `git`, `fzf`, shell functions | A repo selection and structured result can feed several unrelated applications. | A small shared repository reference |
| 2 | A command palette that explains the next action | Raycast, Alfred, PowerToys Run | Use the actual router's resolution and manifest inputs, not a parallel catalog of launcher plugins. | Side-effect-free route explanation |
| 3 | A build you can leave and come back to | `tmux`, IDE task panels, CI | Separate the job's lifetime, progress viewers and final structured result. | Job owner with retained state; Watch |
| 4 | A notes inbox with reversible tool choice | Obsidian plugins, Shortcuts | Sources can target one capture contract; the notebook application is the replaceable part. | A narrow note schema and explicit sink choice |
| 5 | Interactive aliases usable from a GUI | Shell aliases, justfiles, task runners | One resolver can describe work to both an interactive preview and a headless caller. | Explicit invocation model, not shell strings |
| 6 | Local AI with an intelligible action preview | MCP clients, agent frameworks | Human, model and app could propose the same operation through one visible decision path. | Guard, disclosure rules and stable approval semantics |
| 7 | A focus session that coordinates local apps | Shortcuts, AutoHotkey, desktop scripts | Multiple UIs can observe one selected session and receive its natural end. | Session owner, Watch, recovery rules |
| 8 | A desktop workflow flight recorder | `journalctl`, application logs, tracing tools | Relate user intent, effective calls and visible effects across independent nodes. | Causal IDs, loss indicators and data minimization |
| 9 | A whole-workflow doctor | `systemctl`, package checks, smoke-test scripts | Explain the particular handoff that fails even when every process is healthy. | Safe probes, explicit expectations and provenance |
| 10 | A project workspace that survives changing editors | IDE workspace files, `direnv`, shell startup scripts | Project identity and actions can belong to the desktop instead of one editor. | Stable project context and adapters |

**Forced ranking:** I'd dogfood **1** first, demonstrate **2** to a stranger, and use **3** to decide whether Watch deserves a full implementation. I'd resist starting with **6**: a clever model demo can hide a disappointing ordinary application platform.

#### The objection worth taking seriously: couldn't I just ask an AI?

Give the alternative a fair shot. Don't compare a perfectly integrated Spore desktop with an empty chat window. For each experiment, I'm imagining three ways to get the job done:

- **Direct AI:** you give a model the relevant material, or use an agent with the host's existing editor, terminal and file tools. Plain chat can reason about what you provide; it doesn't see your laptop by magic. An agent might also write a small deterministic program **once**. Count that as an AI-assisted solution with no inference cost on subsequent runs.
- **An MCP-equipped host:** Model Context Protocol lets a host use capabilities offered by servers. A host might expose Git, files, notes and other tools to a model, or use them programmatically. The server can be a perfectly conventional stateful application. MCP isn't itself the model, the business logic, a particular approval UI, or a promise that every host supports every feature. The scenarios below assume suitable servers and host support, not a verified list of installed integrations.
- **Spore, possibly with either of the above:** some desktop operations could share the local router, identities, manifests and delivery rules. Where the scenario requires a feature Spore doesn't yet have, charge Spore for building it. An MCP server could also expose a narrow set of Spore actions. The person shouldn't need an AI session just to repeat yesterday's known action.

**The uncomfortable benchmark is “generate the integration once.”** A working script bound to a hotkey is fast, offline, inspectable and cheap. A local MCP server can own long-lived state. A desktop runner can show a perfectly good confirmation. None of these qualities is exclusive to Spore. The real competition is over how many times someone has to build, maintain and trust the same integration across different applications.

| Experiment | What I'd try first with my own time | What would change my vote |
|---|---|---|
| 1 Git handoff | AI plus existing Git tools | Resuming from another app, offline, repeatedly |
| 2 Explain palette | Deterministic route preview, AI for finding the right action | If users only need help finding commands, a chat assistant may suffice |
| 3 Detached build | Existing job runner with an API | Multiple unrelated desktop observers need the same lifecycle |
| 4 Capture inbox | OS share action or existing notes integration | Many producers and interchangeable sinks |
| 5 Aliases | AI-written script or task runner | GUI and CLI need the same structured, inspectable action |
| 6 Assistant | Existing MCP host | The exact same approval and execution path is needed outside that host |
| 7 Focus session | OS automation | Several live apps need to join and leave the same session independently |
| 8 Flight recorder | Deterministic evidence, optional AI narrative | If every action already runs through one well-instrumented host, use its trace |
| 9 Workflow doctor | Agent for first diagnosis; fixture for recurrence | A stable answer must be available to users who didn't build the integration |
| 10 Project context | Editor workspace and existing integrations | Two windows in different applications must retain different contexts concurrently |

### 1. “Where was I?” — a Git handoff for your future self

**Walk through it as the person closing this laptop.** You have 90 seconds before the cabin crew asks you to put it away. You're halfway through Guard. You type `pause` in the Spore shell. A small card appears:

```text
Pause work · spore-os · branch v0.3
  2 changed files: mycelium.go, guard.go
  1 new test file: ai_guard_test.go
  Last result: not recorded

What should future-you do FIRST?
> Figure out why the second pipe stage didn't see the path.
  [Save to project notebook]   [Copy]   [Cancel]
```

You hit Save. You have not made a commit. You have not stashed anything. Tomorrow you type `resume` and see:

```text
You left yourself: “Figure out why the second pipe stage didn't see the path.”
Branch still v0.3 · 1 additional file changed since this note
[Open pipe.go]  [Open previous note]  [Show current diff]
```

**What exactly did Spore do?** A tiny `handoff` node asks the Git node for a summary of the selected working directory. It combines the result with your answer using an ordinary prompt. It hands `title`, `body` and a project reference to the notebook node. Resume reads the saved record and asks Git for *today's* summary. The text you typed is the most important field: Git can tell you which line changed; it cannot tell you the question you were about to answer.

**Minimum version on a rainy afternoon:** hardcode one repository and one local Markdown folder. Start with two boring capabilities, `work.summary` and `inbox.capture`, agreeing on `title` and `body`. `work.summary | inbox.capture` is the useful two-node version. Add the prompt and comparison **after** the note is valuable. Skip parsing terminal scrollback, collecting file contents and summarizing every commit.

**The moment:** you close your laptop on Friday with three unrelated pieces of work half finished. On Monday you want the repository, branch, last meaningful change, files you were thinking about and one sentence in your own words. You do not want a generated essay about your diff.

**First experiment:** have a Git node produce a short structured work summary. A separate dialog asks “what were you about to do?” A notes node stores the result. On return, a picker opens the repository and shows the previous note beside the current state. Start with a read-only repository summary; no automatic staging, stashing, pushing or branch changes.

**Where Spore might win:** Git is obviously better at Git. A shell function is better for a one-person fixed setup. Spore's interesting move is to make the same summary available to a tray menu, an editor action, a note collector and a later assistant without those tools each adopting a Git parser. Branch identity, display text and a local repository reference survive the handoff separately.

**Test the claim:** replace the Markdown destination with a second note sink, then invoke it from a different UI. If you had to change the Git node, the contract isn't reusable yet. If no second consumer ever appears, keep the shell function.

#### AI vs MCP vs Spore — who remembers the intention?

**The AI case is strong.** Ask a coding assistant, “From this session, write a six-line handoff. Separate things we verified from ideas we only discussed. End with the next failing test.” If the conversation contains your reasoning, the assistant has evidence that neither Git nor a router has. A clean summary of the wrong question is less useful than an accurate sentence about where you got stuck. I'd let AI draft that sentence.

**With MCP**, an assistant with repository and notes tools could inspect a worktree summary, find yesterday's note, ask one clarifying question and offer to update the right page. For a solo developer already living in that host, I wouldn't build a competing integration merely to reduce the number of clicks from three to two.

**Where I'd still try Spore:** on Friday the AI session disappears; on Monday a different editor must tell the difference between the branch recorded then and the branch actually open now. Persist the repository reference, branch, observed revision, time and human-approved next step as ordinary fields. Generate prose from them if useful. A small script can also do this. Spore earns a role only if `resume` is independently useful to the editor, launcher and notebook.

**Deciding experiment:** give both versions the same uncommitted changes, but two different explanations of why the changes exist. Which preserves the human intention? Now reopen without the original chat and change the branch. Which distinguishes remembered context from current facts? I'd expect AI to win the first task and a durable record to win the second. They solve different halves.

**My variation:** _____

### 2. “Why will that happen?” — the command palette as an explanation tool

**Walk through it.** You remember there was a way to save a repo summary, but not whether the notes app expects `text`, `body` or `content`. You type the following into a launcher and hit Tab instead of Enter:

```text
? work.summary | inbox.capture

1   Git / work.summary             data it says it can return
    title: string                  body: string       branch: string
                      ↓              ↓
2   Notes / inbox.capture          data it will accept
    title: from stage 1            body: from stage 1
    notebook: REQUIRED, no source yet
    branch: not used

    [Choose notebook...]    [Show example]    [Copy full command]
    No applications have been asked to perform the operation.
```

You choose `Projects`. The palette fills in `notebook=Projects`. It **has not read the Git repository**, so it can promise only that an input is declared, not that this specific invocation will return a value. If two sinks answer to `inbox.capture`, it asks which you mean and shows the fully qualified name it chose.

**What makes this different from autocomplete?** Autocomplete guesses the next word. This explains a *relationship* between the words already present. It can say “the previous node supplies `body`, but this provider requires `content`” before producing a single note. A developer could use the exact same view to discover that an update broke a working pipeline.

**Minimum build:** take two in-memory manifests, intersect the first command's output names with the second's input names, subtract explicit inputs, and print a text table. Don't invoke dynamic hint providers in the no-execution prototype. Existing `?` is a starting point, not an implementation of this preview. The command map currently emphasizes input names; the prototype also needs access to the declared outputs.

**The moment:** you type `save` and three installed applications could plausibly own it. Instead of guessing a winner or opening a manual, the palette shows candidates, the canonical target, which fields a previous stage can supply and which prompt may appear.

**First experiment:** no GUI. Give `?` a prototype view for one two-stage operation. Label fields as explicit, inherited if available, missing, or runtime-dependent. Show “authorization not evaluated” rather than asking for permission as part of help. Try it on a short name before and after installing another provider.

**Where Spore might win:** Alfred, Raycast and PowerToys Run are excellent launchers. The Spore hub is also the component that will eventually resolve the operation. If the preview uses the same resolution and input rules as execution, the launcher doesn't have to reimplement each plugin's private action model. One explanation could serve a GUI, CLI and accessible text interface.

**How it loses:** if preview and execution use separate matching implementations, the prettier interface teaches users the wrong thing. Don't preview returned values you cannot know without actually calling a provider. I'd measure whether five unfamiliar tasks can be completed without looking up any node-specific documentation.

#### AI vs MCP vs Spore — interpreting a wish versus explaining a decision

**Direct AI:** “I want to put a short description of my current work in my notes” is a much friendlier starting point than knowing either capability name. The model can ask whether “notes” means a new page, a daily append or a clipboard draft. Exact routing alone can't resolve ambiguity in the person's intent.

**With MCP**, a host can inspect tool descriptions and input schemas and suggest a valid call. A well-designed server could expose its own deterministic `preview` operation, too. If that one server is already authoritative for the action, there is no special reason to introduce Spore as another resolver.

**Spore's narrow advantage** would be explaining the exact routing rules it will apply across separately installed providers. The model might suggest “use the notes app”; only an up-to-date resolver can tell you that two providers now match, which previous fields qualify and which facts remain unknown. I'd put AI *above* that resolver as a translator. I would not let it invent the preview.

**Deciding experiment:** teach the assistant a working workflow, then add a second notes provider without mentioning it in chat. Ask the same question again. A good solution, whatever its transport, notices the changed inventory, explains the ambiguity and performs no write. If the MCP host already does that, Spore has to win on reuse elsewhere.

**My variation:** _____

### 3. “Take the build with me” — detached work with interchangeable viewers

**Walk through it.** You start a release build on the laptop. A shell displays `Compiling 11/84`. You accidentally close that shell. A minute later you open the desktop panel:

```text
Running on this computer
  #47  spore-os · release build   59/84   [Follow] [Cancel build]

After completion:
  #47  Failed · 1 diagnostic
       mycelium.go:338 — expected a boolean result
       [Open location] [Read build output] [Run again]
```

**Who owns what?** The build service owns job `47`, the process and the saved result. The first shell owns only one view. The desktop panel owns another. The editor knows how to open `path` at `line`; it doesn't need to recognize the build tool's terminal output. Moving the view does not move the process or migrate it to another computer.

```text
shell  -> builds.start project=spore-os          -> job=47
shell  -> watch attach builds.progress job=47   -> view A
shell closes                                   -> discard view A only
panel  -> builds.current job=47                 -> current snapshot
panel  -> watch attach builds.progress job=47   -> view B
panel  <- watch end for B                       -> final state available
panel  -> builds.result job=47                  -> path, line, message
panel  -> editor.open path=... line=338
```

For correctness, close the snapshot/attach gap with a fresh snapshot after attachment or an initial versioned event. If the job finishes in the gap, the panel should still be able to load the result. Don't infer success from the mere disappearance of a watch.

**Minimum build without Watch:** use one long-lived fixture node that counts to ten and implements `start`, `current` and `result`. Let a second CLI query it twice. If that doesn't feel useful, adding a gorgeous progress animation won't rescue it. Watch later eliminates polling and makes immediate updates practical.

**The moment:** you start a long build in the terminal. You close it, check a tray icon ten minutes later and open the first failing file in your editor when the job ends.

**First experiment:** a local fake build produces ten progress events and one structured diagnostic. The producer owns the job. Attach a viewer, detach it, attach another viewer and get a current snapshot before following future changes. The final result can be requested later. A separate explicit operation cancels the job.

**Where Spore might win:** `tmux` keeps the terminal alive extremely well. CI preserves runs and logs. The Spore bet is that a user can move from a textual observer to a desktop observer to an editor **without screen scraping**, while the build tool only needs to understand its own job contract. The error's `path`, `line` and `message` are more portable than terminal cursor state.

**How it loses:** if all the useful information is still one giant string, or losing a viewer kills the job, use `tmux`. If you need shared durable scheduling, retries and remote workers, use a job system. Spore can front that system without becoming it.

#### AI vs MCP vs Spore — who owns the build after the conversation ends?

**Direct AI:** an agent can start an existing background job, capture an identifier, inspect its output and explain a compiler error better than a generic progress panel. It can write a reusable wrapper that stores the status on disk. A chat window needn't stay alive for that wrapper to work.

**With MCP**, a build server can expose `start`, `status`, `result` and `cancel` backed by an existing job runner. Progress notifications, subscriptions or task features may be available depending on the server, host and negotiated capabilities. Even plain status queries can be sufficient. The build belongs to the runner, not to MCP or the model.

**The Spore case** is a status panel that follows the same job as the assistant, an editor that opens the first diagnostic, and a user who never opens the assistant at all. That requires real Watch support, a common job reference and snapshot recovery. Today the proposed Spore solution has more to build than a working CI integration.

**Deciding experiment:** close the initiating chat at 30%, open a different viewer at 70%, finish with no viewers and request the result tomorrow. If an existing job server already meets those four requirements, reuse it. Spend Spore effort on local presentation and cross-app handoff, not a second scheduler. Use AI on the final diagnostic, where interpretation is valuable.

**My variation:** _____

### 4. “Put this somewhere sensible” — a notebook-independent capture inbox

**Walk through it.** Select a paragraph in an article and hit a hotkey. You get a panel with the selected text and a small destination switcher. Thirty seconds later, use the same panel on the output of a build:

```text
Capture
  Title       Why the watch handle must survive OK
  Source      Editor selection
  Notebook    Spore / Design
  Preview     Acknowledgement and lifetime are separate...
              [Save] [Change destination] [Cancel]
```

The browser adapter knows how to obtain a selection. The build adapter knows how to identify a failure. Both return the same *small note-shaped object*. The destination knows how to escape a Markdown title, select a filename and write the result. Neither producer knows the notebook application's filesystem layout.

```text
selection.capture  -> title="Watch" body="..." source_ref="editor"
build.last_problem -> title="Build #47" body="..." source_ref="job:47"

Either can feed:
  draft.preview    -> shows a card, creates no file
  inbox.capture    -> returns note_ref="note:217"
```

**What you should actually build first:** make the producer return a canned two-line body with a quote and a literal pipe. Make the sink render a draft and write only on confirmation. Now replace the producer with a Git summary without touching the sink. This tests multiline values, quoting and field forwarding at the same time. No Obsidian API, account, cloud sync or AI is required to prove it.

**The moment:** you want to save a selected paragraph, a local build failure, a Git handoff and a meeting thought to the same project. None of those source applications needs to understand your vault's folder conventions.

**First experiment:** agree on `title`, `body`, optional `source_ref` and `project_ref`. A simple local sink previews the resulting Markdown and stores it. A second sink merely displays a draft without saving. Have an editor selection and a Git summary both feed the same two destinations.

**Where Spore might win:** an Obsidian plugin has richer knowledge of Obsidian; keep it for notebook-specific behavior. A separate capture capability is useful if sources and destinations evolve independently. With two sources and two sinks, the purpose of the shared contract is to avoid designing four uniquely shaped integrations. A permission to create one note also need not imply a need to read the entire notebook.

**How it loses:** the instant the shared contract starts expressing every detail of backlinks, nested tags, templates and rendering engines, the abstraction is recreating a particular notebook. Keep a small common part and let specialized features stay specialized.

#### AI vs MCP vs Spore — capture is not the same as curation

**Direct AI:** paste three messy fragments and ask for a short note with a sensible title, related concepts and a follow-up question. Excellent. Now select a quotation where the spacing and wording matter. Asking the model to reproduce the quotation is extra work and an unnecessary chance to change it. I would make “save exactly” and “help me rewrite” visibly different actions.

**With MCP**, a notes server can do more than a generic sink: search existing pages, understand backlinks and append to a daily note. That context may be the whole reason to use a particular notebook. If your real desire is “a smarter Obsidian,” the specialized integration is likely the right product.

**Spore's argument** is a small universal capture action available from apps that don't otherwise participate in the assistant ecosystem. The selected text can travel directly to a local sink; AI enrichment can be a separate optional preview. This is a design choice, not an inherent privacy advantage: a local MCP server could implement the same separation, and a Spore witness policy also matters.

**Deciding experiment:** save the same excerpt in three modes — exact quotation, summarized idea and personal annotation. Change the destination for the next capture. If users value the notebook-specific features more than destination choice, don't force all three into a generic schema.

**My variation:** _____

### 5. “Show me what my alias means” — one resolver, several ways to act

**Walk through it.** You have an alias named `gs`. In a terminal `gs` obviously refers to the terminal's current repo. In a launcher opened with a keyboard shortcut, the user's intended working directory may not be the launcher's directory at all. You pick `spore-os` and type `gs`:

```text
Alias: gs                 Project: spore-os
Program: git              Arguments: status, --short
Directory: /work/spore-os
Effect: show repository status
                     [Preview] [Run here] [Choose another project]
```

The alias node is a **dictionary with context**, not a process runner. It might resolve `gs` differently in two projects. A preview provider displays the result. A separate supported runner performs an explicitly authorized action and returns its result. You could also let a documentation node render an alias cheat sheet using the same resolver.

```text
alias.resolve alias=gs cwd="/work/spore-os" | action.preview
alias.resolve alias=gs cwd="/work/spore-os" | action.run
```

The names show the proposed split. In the first prototype, make the only supported action a known `repository.status` operation rather than accepting arbitrary executable text. Let its provider know how to implement it. Do not use the raw alias address for a hub pipeline: a raw provider receives the literal pipe as data. That detail alone makes this a useful dogfooding experiment.

**The real decision:** are you trying to make shell aliases available everywhere, or make recurring *actions* available everywhere with aliases as one way to invoke them? The second idea gives a GUI enough information to behave intelligently. The first is easier if the only client you'll ever want is a shell.

**The moment:** an alias works beautifully in your interactive shell but is hard to reuse from a launcher, editor or another process. You'd also like to know which project and directory it would affect before doing anything.

**First experiment:** let a resolver return a display label, working directory and structured action. Feed the same result first to a preview, later to a separately authorized execution provider. Use one benign repository-status operation with a directory containing spaces. The UI should not have to parse a shell string to tell the user what was selected.

**Where Spore might win:** `just`, shell functions and task runners are excellent within their communities. Spore could make resolution a service callable from several interfaces and let a user choose whether to preview, run or document the result. That is more compelling than moving an alias table into another process.

**How it loses:** if `resolve` merely produces a string that must be reinterpreted by one specific shell, you have added hops without making the action portable. Keep environment-dependent logic explicit. I'd personally test this before writing any new shell integration for another OS.

#### AI vs MCP vs Spore — the strongest case for just writing a script

**Direct AI:** “Here are twelve aliases I use. Turn the useful ones into a task file with descriptions, working-directory handling and a preview.” Review the resulting file once. Every later invocation is local, fast and deterministic. This beats spending inference on translating `gs` every morning, and for one developer it might also beat maintaining a dedicated Spore node.

**With MCP**, exposing a small collection of typed project actions such as `repository_status` lets an agent call those actions without knowing your shell conventions. A generic task runner can remain the source of truth. If that's all the consumers you have, the MCP adapter and task file may be enough.

**Spore wins only if** the same *resolved action* is valuable outside that arrangement: completion in the shell, a menu item in a GUI, a keyboard shortcut and an assistant proposal all need the same project, arguments and explanation. The strongest version would wrap the existing task runner, not require you to migrate every alias to a proprietary vocabulary.

**Deciding experiment:** change one task's default project and add a second caller. Count the places you edit. If the generated task file remains the only edit in both versions, keep it and ask what extra problem the hub is actually solving.

**My variation:** _____

### 6. “Propose; don't do” — a local assistant sharing ordinary desktop actions

**Walk through it.** You type “Make a project note about the Guard changes so I remember what to test next.” The first response isn't a claim that the note was created. It's an editable card:

```text
Draft action: create one note
Destination:  Project notebook / Spore
Source:       the summary you selected (not the full repository)
Title:        Guard follow-up
Body:         Verify the second pipe stage uses the inherited path.
              [Edit] [Create note] [Discard]
```

You change the destination to `Flight notes`, then press Create. The UI submits **the edited request**, not the original suggestion. The ordinary note node returns `note_ref=217`. The model doesn't choose whether delivery is permitted or whether the write succeeded.

**What the nodes exchange:** a summarizer returns text. A proposal component returns one supported action plus its suggested fields. A trusted UI displays the actual destination and final values. The notebook node performs a normal operation in the appropriate caller context. Any authorization of the earlier proposal must not be reused as proof that a different edited action was approved.

**What to build before downloading a model:** make one fixture return “save this note” and another “I don't know.” Verify that discarding creates nothing, editing changes the saved note, and a refused write is not described as successful. Then substitute a local model for just the proposal fixture. If you can't tell what changed when the model was added, the separation probably worked.

**The moment:** a local model proposes turning your current work summary into a project note. You see the destination, the selected source fields and the resulting draft. You can correct the destination in the same interface you use without the model.

**First experiment:** forget inference. Start with a deterministic suggestion written by a fixture. Present it through the same preview as experiment 2. Let the person choose whether to perform one constrained note creation using the normal application route. Only add Ollama once the non-AI version already feels useful.

**Where Spore might win:** MCP and agent tool frameworks already provide excellent ways to expose tools to a model. Spore's angle is the reverse direction: the desktop already has actions useful without AI, and the assistant can become **one more caller**. A bridge could coexist with MCP. It doesn't need to replace the model's tool protocol.

**How it loses:** if every capability needs a second AI-specific implementation or the assistant is given a special path around ordinary controls, there is no meaningful shared-platform advantage. Approval must refer to the effective operation the person saw. Treat the model's suggestion as input, not authority.

#### AI vs MCP vs Spore — is the extra layer pulling its weight?

**Direct AI:** if what you really need is a paragraph summarizing Guard, ask for the paragraph and paste it into the notebook. The human chooses the destination, edits the text and sees the result. This is an excellent baseline: no integration to maintain and no automatic access to the notebook. Don't dismiss it as “manual” until you have watched how often the person wants to change the draft.

**With MCP**, an existing host can present tool calls, let the user review the proposal and invoke a notebook server. If that's the only host the person uses, I'd probably choose it. An extra hub between the two can add installation, failure modes and another policy conversation while providing no new user value.

**The argument for Spore** starts with the second caller. Tomorrow I want a non-AI hotkey to submit the same draft. Next week I want a different assistant to use it. If both the hotkey and the assistant call the same limited desktop action, I can maintain the final decision and destination once. An MCP adapter can be one client of that operation. It shouldn't expose every installed action just because it exists.

**Deciding experiment:** after the first successful AI-assisted note, remove the model from the next five saves. What is still useful? If nothing remains, you've probably built an assistant feature. That's fine, but it isn't compelling evidence for a general desktop runtime.

**My variation:** _____

### 7. “I'm focusing until 10:30” — a temporary relationship among applications

**Walk through it.** You choose “25 minutes: understand `Allowance.Can`.” The menu bar starts counting down. Your task list temporarily pins that objective. Music volume moves from 70 to 40. Halfway through, you turn the volume down to 15 yourself. When the timer ends, the objective unpins and the music stays at 15.

**Why that last detail matters:** the naive automation writes 70 back at the end because that was the starting value. The better session records which change it owns and leaves a later user choice alone. The thing worth designing isn't a clock. It's the agreement between several independently controlled applications about how long their participation lasts.

```text
focus.start objective="Understand Allowance.Can" minutes=25 -> session=F7
panel observes F7     -> renders time remaining from its end time
task app observes F7  -> pins a temporary item belonging to F7
music app opts in     -> remembers its own temporary change
focus ends            -> each participant reconciles only its own state
```

**Minimum build:** one timer owner and two observers that only print messages. Close one halfway through; start it again. It must discover whether F7 is still active. Repeat with an early cancellation. Then add one genuine but easily reversible change, such as the temporary task. Don't begin with three different operating systems' notification settings.

**The moment:** begin a focus period from a hotkey. The task list displays one objective, a timer shows progress, and a music controller can adapt. You end it early from a different UI. Nothing should forcibly restore a setting you deliberately changed halfway through.

**First experiment:** a timer node owns a session with an end time. A second component displays the current objective. A third follows the end event. Use a 30-second exercise, including one early stop and one natural expiry. On reconnect, ask for the current session rather than assuming every tick was delivered.

**Where Spore might win:** Shortcuts and AutoHotkey are often better for a fixed sequence of actions. A session with an identifiable owner and multiple independent observers is more like a small local service. The timer doesn't know which visualization or task application exists. New observers shouldn't require edits to the timer.

**How it loses:** if you need atomic restoration across uncooperative third-party applications, a few events won't give you that. A sensible first rule is to undo only a change you can still attribute to the session. If ownership can't be established, make restoration a suggestion.

#### AI vs MCP vs Spore — a model is a good planner and a strange clock

**Direct AI:** ask it to turn a vague goal into a sensible routine, or generate a native desktop shortcut once. The OS scheduler can run it tomorrow. I'd happily let the assistant choose a plausible plan for “I have 40 minutes before boarding.” I wouldn't spend a model invocation every minute asking whether 40 minutes have passed.

**With MCP**, a dedicated focus server can own sessions, timers and current state. The host can ask other tools to update the task list and music. It can work after the chat closes if the service actually owns the session. A chain of one-time tool calls alone doesn't settle who restores state or how manual changes should be respected.

**Spore is interesting** if independent desktop apps can each opt into following the session. The task app understands tasks; the music app understands volume. The focus timer doesn't contain a growing switch statement for every application on the machine. That advantage depends on participants actually implementing compatible behavior. If you personally write all the adapters for a fixed setup, the OS shortcut likely wins.

**Deciding experiment:** start with chat, close it, change a setting manually, cancel from another interface and start a new participant halfway through. Whichever solution handles those transitions with the least special-case glue is the better architecture. The natural-language entry point is almost irrelevant to that result.

**My variation:** _____

### 8. “What just happened?” — a flight recorder for one user action

**Walk through it.** The command `work.summary | inbox.capture | editor.open` didn't open the editor. Click the small triangle beside the failed command. Instead of a wall of messages, you get:

```text
Save handoff and open it                         14:08:17
  1. Git summary                    completed       84 ms
  2. Notebook: create draft         no answer   12,000 ms
  3. Editor: open draft             not started

  Did it save? Unknown. Check the notebook before saving again.
  [Show recorded events]  [Open notebook]  [Copy diagnostic summary]
```

**What's underneath:** the router knows a pipe has one outer operation and several generated stage handles. Give a diagnostic viewer the association, not just a timestamp. Store *what phase began, whether delivery was established, how it ended and when*. Render the tree later. A stream with a thousand chunks can appear as “progress observed” instead of a thousand rows.

**First prototype:** draw the tree from four prerecorded fixture events. Now remove the fourth event. The viewer must say “no completion recorded,” not “failed.” Add a second simultaneous pipeline with nearly identical timestamps and see whether the viewer keeps them separate. This is how you discover which correlation facts the router must expose before rewriting the logger.

**The moment:** a task button opens an unexpected app and then reports a timeout. You want a short causal explanation, not seven pages of logs ordered by timestamp.

**First experiment:** record a synthetic three-stage workflow with one controlled failure. Display the original intent, discovered providers, stage outcomes, elapsed time and any missing evidence. Keep payloads out of the default display. Mark unknown relationships explicitly. Record the difference between “provider returned an error” and “no answer observed.”

**Where Spore might win:** `journalctl` and traditional tracing systems can collect much richer operational information. Spore knows the user's original command, the selected capabilities and the fact that several calls formed one pipe. If the router preserves those relationships, it can explain an operation in user vocabulary without requiring every node author to build tracing from scratch.

**How it loses:** the current best-effort witness stream cannot reconstruct every causal link. You need an intentional association between the outer request and generated operations, a way to indicate gaps, and narrowly scoped retention. Replaying a *view* is useful. Re-executing historical side effects by default is not.

#### AI vs MCP vs Spore — eloquent explanations and actual evidence

**Direct AI:** give an assistant a small, deliberately selected set of non-private logs. It can translate unfamiliar module names, spot a recurring pattern and propose a useful next question. If you debug an integration once every few months, this may be enough. A model can also write a local log viewer so that you don't have to send every future log through inference.

**With MCP**, a diagnostics server can provide narrowly selected recorded facts for one operation, and the host may already maintain a detailed trace of its own tool calls. If the whole workflow ran inside that host, that trace may be the most authoritative record. Starting a second logging infrastructure just to summarize it would be wasteful.

**Where the hub might add unique evidence:** a person starts in the shell, one application performs another call and a GUI receives the result. No single assistant host necessarily saw the whole interaction. A router that records its own causal decisions can provide facts for a model to narrate later. The model should never supply a missing terminal outcome from its sense of what probably happened.

**Deciding experiment:** take a recorded example and deliberately withhold its final observation from the viewer. Ask both systems whether the note was saved. “I cannot tell” is the correct answer. Then restore the missing evidence. Compare how quickly each changes from uncertainty to an explainable conclusion.

**My variation:** _____

### 9. “Can this workflow work here?” — a doctor for compositions

**Walk through it.** The same handoff command works on your desktop but fails on the laptop. You select “Check setup.” The interesting output is the line *between* the applications:

```text
Git summary                 installed, connected
Notebook                    installed, connected
Editor                      installed, not running, lazy launch supported

Git → Notebook              incompatible fields
  Git returns: title, body
  Notebook expects: title, content
  No declared source for required input “content”.

Notebook → Editor           declared fields match
Actual write permission     not evaluated
Nothing was written.
```

**How it differs from idea 2:** the palette helps construct one call interactively. The doctor takes an already saved workflow with explicit expectations, checks the machine's current inventory, and explains what changed. It might run after a node update or when importing a workspace onto a new laptop. The same field-matching code could power both views.

**First build:** make two versions of a tiny destination manifest, one requiring `body`, the other `content`. Pick one contract the saved workflow expects. Print the first broken dependency and its owner. Let the user run an optional harmless end-to-end fixture separately. A successful preview must never imply that the real operation already succeeded.

**The moment:** you install a project on another laptop. Git works, the notes application works, and the shell works. The handoff workflow still doesn't. You want to know whether you're missing a provider, a compatible input name, a grant, a working directory or a usable destination.

**First experiment:** take experiment 1 and deliberately use three ordinary fixture states: no notes provider installed, provider available but no matching input, and a successful preview. Return a specific diagnosis for each. A dry run must say “not evaluated” for anything it cannot know without performing real work.

**Where Spore might win:** `systemctl` can report process state, package managers know installation state and test scripts can check specific integrations. The hub has an unusual combination of the current capability registry, composition rules and connection identities. A reusable doctor could explain a relationship between independently developed applications instead of just listing healthy processes.

**How it loses:** a green static check that users mistake for a successful real write can be misleading. Distinguish declared compatibility, observed availability, permission to try and successful completion. If the doctor needs custom knowledge for every workflow, keep it as an explicit scenario runner.

#### AI vs MCP vs Spore — solve once, then stop rediscovering it

**Direct AI:** a coding agent is probably the best first responder to an unfamiliar integration problem. It can read the manifests, project docs and a sanitized example, notice a rename and suggest a compatible adjustment. That's stronger than a checker that only recognizes five predefined cases. Ask it to produce a repeatable compatibility test once the diagnosis is known.

**With MCP**, the assistant could inspect available tool schemas and query the status of cooperating services. That is particularly attractive when the broken workflow spans remote systems, not just local nodes. A remote provider's own health endpoint knows things a local router cannot infer from the manifest.

**The Spore case:** a deterministic check against the actual installed route and the project's declared requirements can run before every upgrade, on a plane, or for somebody who doesn't want to share a diagnostic conversation. The user shouldn't pay to rediscover the same missing field on every launch. A good result is a small evidence bundle that a human or model can interpret if the deterministic checks don't settle it.

**Deciding experiment:** seed three ordinary incompatibilities in test fixtures, then add a fourth entirely new one. I'd expect deterministic checks to win on repeatability for the first three and a good assistant to help with the fourth. Capture the fourth as a fixture. That is a better collaboration than asking either to own all diagnosis.

**My variation:** _____

### 10. “Open this project, not this IDE” — a workspace identity for the desktop

**Walk through it.** You have `spore-os` open on the left and `spore-client-libs` on the right. In the left window you press “new project note.” In the right you press “show Git changes.” The two actions go to different repositories even though they were launched from one desktop panel. Later you switch editors. The notebook mapping doesn't change.

```text
Project        Code location             Notebook         Preferred action
P1 Hub         /work/spore-os             Spore / Hub       test hub
P2 Clients     /work/spore-client-libs    Spore / Clients   test Go wrapper

left window  -> notes.new project_ref=P1
right window -> git.summary project_ref=P2
```

The project service manages a small directory of references. An editor adapter associates a reference with a window. A notebook adapter maps that reference to a destination. A Git adapter asks for the corresponding local repository. The `project_ref` is a name, not permission to access all project resources. Each application still owns what it does with that name.

**The experiment that proves the point:** change only the location of P1's repository and then only its editor preference. A useful implementation changes one mapping each time. It doesn't rewrite every note, alias and build script. Start with two static project records, a picker and a plain text view of the resolved action. Don't build cross-machine synchronization until two windows on one machine reliably disagree about which project is active.

**The moment:** you move between editors or machines. You still want “this project” to mean the same repository, note collection, build target and preferred working directory. Some days you want the editor; other days you just want a shell and a timer.

**First experiment:** make a project picker return an opaque `project_ref` and a display name. Let a Git component and a notes component resolve that reference in their own domains. Replace the editor adapter while leaving the notes and repository integration unchanged. Keep two workspaces open at once.

**Where Spore might win:** IDE workspaces are richer inside the IDE, and `direnv` is excellent for shell environment changes. Neither needs to be replaced. The experiment is whether multiple independently launched local applications can agree on a selected project without depending on a particular editor's state or the working directory of the process that happened to launch them.

**How it loses:** a global mutable “current project” is an easy way to put a note in the wrong place when two windows are open. Bind an explicit reference to the operation or interaction. If that becomes more cumbersome than an explicit path in every real example, use paths.

#### AI vs MCP vs Spore — predicting context versus carrying context

**Direct AI:** inside one editor, the active workspace, open file and conversation probably already tell the assistant enough. It can write the small settings file mapping a repository to your notes directory. If you live in one IDE, I would avoid a new desktop-wide project service.

**With MCP**, a host that supports roots can communicate relevant workspace boundaries to servers; a project-aware server can maintain mappings and return resources. This is a strong alternative for the applications already participating in that host. Don't assume all clients share the same roots, or that declaring a root itself creates an operating-system permission boundary.

**Where Spore might win:** a tray menu, a text editor, a terminal and a notes app have different lifetimes. Carrying an explicit project reference from the initiating interface can avoid asking a model to guess which window you meant from recent conversation. A shared project service is valuable if it eliminates independently maintained mappings. It is overkill if all applications already agree on a folder path.

**Deciding experiment:** have two workspaces with similarly named files. Alternate creating notes from each while keeping the assistant's conversation fixed on just one. Does each action reach the workspace explicitly selected by the initiating interface? If an IDE plus a tiny mapping file passes, Spore hasn't earned a place here yet.

#### What if AI gets dramatically better next year?

Suppose intent recognition, code generation and tool selection become nearly free and almost always correct. The value of memorizing Spore commands, maintaining boilerplate wrappers and hand-writing integration glue falls. I wouldn't build the project's identity around saving that labor alone.

What remains is **who owns the state when nobody is chatting, which operation really ran, who agreed to it, and whether a second unrelated application can act on the result**. A good MCP host, workflow engine or OS service can answer those questions too. Spore needs to make those answers unusually simple for a local desktop. If it cannot, I would narrow it to the parts people demonstrably prefer rather than defend the whole platform.

The reverse thought experiment is equally valuable: disconnect from the network, close every model host and keep only the software already installed. Which actions would you still want tomorrow? Those are strong candidates for deterministic capabilities. Ask an assistant to help discover or compose them, not to be present every time they run.

**My variation:** _____

### The cheapest way to prove or disprove the platform

Build **one small square** instead of ten products. Two producers: a Git summary and a manually typed thought. Two consumers: a local Markdown inbox and a preview dialog. Agree on `title` and `body`. Leave every corner independently replaceable.

| | Preview | Save a note |
|---|---|---|
| Git summary | Review the handoff | Keep a project record |
| Manual thought | Review a draft | Capture a thought |

Now add a third producer without changing either consumer. Add a second way of invoking the same operation without editing the producers. Refuse one save and confirm that preview remains useful. Change one input name and see whether the explanation tool tells you what broke. Finally, write the equivalent in the smallest shell script you can.

**Keep score:** how many integration-specific adapters did each version need? Which changes required touching an unrelated app? Which explained a refusal better? How much time passed before the first useful result? If Spore loses the first demo but wins the third change, that may be a compelling case for an ecosystem. If it loses both, simplify before building more nodes.

## 16. Ten businesses viewed as creative experiments

**I agree about Zapier, but I'd start at the opposite end of the workflow.** Zapier is particularly useful when work must continue without you or your laptop. The interesting Spore experiment is the part that benefits from *your laptop being there*: your open project, an application with no convenient cloud API, a directory of large files, a physical device and a person who can make a judgment.

Imagine each company offers you its product for free for life. **What would you still want to build differently?** That removes price and the temptation to compete feature by feature. If the only reason to do an experiment disappears when the price goes to zero, I'd probably build something else.

Links in this section are first-party descriptions of the reference products. You don't need them to follow the examples offline. The judgments are mine, not claims that a vendor lacks some particular integration. “Replace” means someone can stop using the product **for the specified job**. The screens, actions and domain-specific nodes are designs, not what's installed today.

| Experiment | The job I'd take on | What I'd deliberately leave alone | My verdict |
|---|---|---|---|
| 1. Zapier | Turn an incoming brief into a ready-to-use local project | Always-on workflows and a managed connector catalog | Best test of the overall idea |
| 2. Noodlesoft / Hazel | Turn a folder of incoming assets into a review queue | A mature file-rule editor and every filesystem edge case | Best early use for Watch |
| 3. TextExpander | Produce an accurate, context-sensitive block of text | System-wide typing integration and team snippet management | Smallest weekend experiment |
| 4. Elgato / Stream Deck | Build controls that reflect the state of several tools | Hardware, tactile design and the plugin ecosystem | Best live demonstration |
| 5. Toggl Track | Reconstruct a freelancer's draft workday from explicit markers | Payroll, team reporting and authoritative billing | Useful if it stays respectful of privacy |
| 6. Calendly | Offer sensible meeting times in an ordinary message | Public self-service booking and reservation | Best lesson in where local-first stops |
| 7. Loom | Package a short, contextual problem report | Video hosting, playback infrastructure and shared review | Worth it for a particular kind of bug report |
| 8. Descript | Turn transcript selections into a rough audio edit | A professional editing environment | Best creative test beyond developer tooling |
| 9. Dext | Prepare receipts for a human bookkeeper | Tax judgment and posting to the books | Good test of provenance and human review |
| 10. Retool | Give one workstation a purpose-built operations console | General app building and organizational administration | My long-shot favorite |

**Lab rules:** ordinary calls, finite pipes, manifests, broadcasts and streamed replies are available. Put branching, saved work and business decisions in a small application that owns them. Start with a button, saved input and a fake second service. None of the first versions requires working hub Watch, general Guard, Mutate, a GUI toolkit binding or a new cloud integration.

### 1. Zapier — the job that starts online and finishes at your desk

[Zapier Workflows](https://zapier.com/workflows) makes a telling promise: the automation can keep running after you close your laptop. I wouldn't try to beat that. I'd ask what repetitive work is still waiting for you when you open it.

**Picture a freelance sound designer.** A new commission arrives through a web form. The customer supplies a deadline, sample rate and references. An online workflow records the submission and acknowledges receipt. Excellent. Now you have to choose a drive, locate the right session template, organize several gigabytes of samples, open your editor and write back about missing assets. That's a second automation, and it knows much more about your studio than about the web form.

Select the downloaded brief and choose **Set up commission**:

```text
184 — Museum soundscape                  48 kHz · stereo · due Friday
Workspace    /Projects/184-Museum        enough room on studio drive
Template     Field recording / stereo    two alternatives
References   3 available                 1 still downloading
Reply        draft only

[Prepare what's ready]   [Wait for files]   [Change template]
```

1. A brief reader normalizes the form export. Another could read a brief you typed yourself. Neither knows which editor you use.
2. A planner asks the local storage and template providers about options. It explains the choices **before** creating anything.
3. After confirmation a small coordinator records the run, asks the workspace provider to prepare the folder and asks an editor adapter to create the session. Each returns a reference to what actually exists.
4. A correspondence node drafts a reply from the result. Missing references are named. You review it. The web form never needs access to your local drive.
5. Tomorrow a different panel can show “184: workspace ready, session pending.” It asks the coordinator, which saved that information. It doesn't reconstruct the job from Witness.

**The real test is the second click.** Suppose folder creation succeeded but the editor was closed. Do you have “Run all again” or “Open existing workspace · resume at editor”? Now suppose the editor created the session but its reply was lost. That's a different state. Look up the session by commission and revision, or ask the person to reconcile it. Don't blindly create another. A request handle identifies one exchange, not the business item across restarts.

| Question | What Spore contributes in this checkout | What the proposed application still owes you |
|---|---|---|
| How does it start? | A call or a notification to current subscribers | An intake source, a way to find missed briefs, scheduling if needed |
| How do fields move? | A finite pipe can forward matching fields and stop on error | Mappings, decisions, branching and meaningful validation |
| What happens after a crash? | A new request can be made | Saved step results, stable item IDs, rules for safe retries and uncertain outcomes |
| Who fixes a changed online service? | A replaceable adapter can isolate the change | A real maintainer, service-specific account handling and compatibility work |
| Did the customer agree? | Routing permissions concern the participating software | A human-facing review of exactly what will be sent and to whom |

**Why I'd try Spore:** the editor, local scanner and correspondence tool become useful outside this workflow. A manual commission can enter halfway through without faking a form submission. Large files can stay where they're edited. **Why I'd keep Zapier:** someone else runs the online half, maintains connectors and gives you a place to investigate yesterday's failures. Moving that responsibility to a laptop isn't an automatic improvement.

**Strongest rival:** ask AI to generate a script once. If there's one form, one editor and one operator, I'd probably use the script. If what you really want is a visual graph of API calls, compare against an existing workflow engine such as n8n. An MCP host could also coordinate suitable tools. Give all versions the same interruption and corrected brief; don't award points just for drawing arrows.

**Offline build:** two sample briefs for 184, one with a changed deadline; a template directory; a fake editor with “created,” “unavailable” and “outcome unknown.” Start manually. Resume once. Add a second reader without changing the editorial decisions. If you need integration-specific logic all the way down, stop. **My vote: replace the last mile, keep the online intake, and resist building a general workflow engine until the second real workflow forces the issue.**

### 2. Noodlesoft / Hazel — a folder that knows when it needs a person

[Hazel](https://www.noodlesoft.com/) already watches and organizes files by rules. Moving PDFs out of Downloads is a weak excuse for a hub. Try a print shop: the PDF inspector knows the page size, the order system knows the requested size, and only the operator can decide what to do about a mismatch.

```text
412-poster.pdf      A3    ordered A3     ready for proof
413-flyer.pdf       A4    ordered A5     ask operator
cover-final.pdf     A4    no match       choose order
```

**Build:** scan six sample files against a fixture order table. Produce a report, never move the originals. Run twice, then add a seventh while the app is closed. A future Watch event should prompt a rescan, not certify that a copy finished or that a new order exists. Track the reviewed version, not just the filename.

**Verdict:** use Hazel or a script for straightforward folder rules. Try Spore when the *same* inspector also powers an editor's “check before export” and a print-station check. If a second caller still needs its own PDF logic, the proposed advantage evaporates.

### 3. TextExpander — a snippet that's true when you insert it

[TextExpander](https://textexpander.com/) is a better choice for familiar shortcuts and shared wording. I'd steal one job: **Insert tested environment** in a support reply. Imagine seeing “Linux / amd64 · local build · stream fixture passed 14:12 **before your last edit**. [Refresh] [Copy Markdown].”

A build provider supplies the current revision, a results provider supplies the tested revision and time, and a formatter makes a paragraph. AI could make it friendlier. Neither prose nor a timestamp alone establishes that the current code passed.

**Build:** change a fake revision after a successful result. Render both an issue form and a one-line response. Start with an explicit copy action, not system-wide keyboard integration. **Verdict:** if three applications reuse the facts, this is attractive. For three constant lines of text, use the snippet manager.

### 4. Elgato / Stream Deck — a button that tells the truth

A community radio volunteer presses **Start interview**. Recorder running, rundown marked, timer unavailable. The control now offers **Start timer only**. Someone stops recording in the native app; the button updates. Disconnect the recorder and it says *unknown*, not *stopped*.

**Build:** three simulated applications, a desktop panel and a separate CLI that can stop the recorder. Refresh state explicitly before adding live updates. The test is whether the second controller sees reality without replaying the first one's commands.

**Verdict:** [Stream Deck](https://www.elgato.com/us/en/s/explore-stream-deck) already offers excellent physical controls and integrations. I'd build a plugin, not hardware. Spore earns a place if the same adapters drive the desk panel, a keyboard and the deck without three copies of the recovery logic. Otherwise use the existing plugin. This is the demo I'd show a stranger first.

### 5. Toggl Track — a draft time sheet, not a surveillance log

At 5 p.m. a freelancer sees “09:10–10:00 project A · 10:00–10:35 client call · **10:35–11:15 unassigned**.” They split a row, ignore a calendar hold and export confirmed entries. The blank interval is a feature. An open editor doesn't prove work and a meeting invitation doesn't prove attendance.

**Build:** a journal accepts only deliberate markers from selected tools, not a general Witness feed. Feed it twelve invented markers, including an overlap and a missing end. Let the person inspect why each interval was proposed. Compare corrections and review time with a simple timer.

**Verdict:** independent apps contributing explicit markers might beat manual reconstruction. If it feels intrusive or slower, stop. Keep [Toggl Track](https://toggl.com/track/) for shared reporting and team workflows; reviewed entries could feed a tracker rather than compete with it.

### 6. Calendly — help me offer times without becoming a booking service

You're writing to a collaborator in Brussels from Montréal. Select **Suggest three times**. A calendar reader returns busy intervals, a preference tool excludes mornings after travel, and a formatter previews three dated options in both local time zones. The recipient gets normal text. **Nothing is booked.**

**Build:** use two fixture calendars, including a week when daylight-saving transitions differ. Make one slot busy after drafting. Recheck before sending and again before confirming. A stale, offline suggestion should visibly say when the calendar was last read.

**Verdict:** I'd use this for occasional personal correspondence where I want to negotiate, especially if preferences come from several local tools. An existing calendar's suggested-times feature may suffice. For two strangers trying to claim the last slot while I sleep, [Calendly](https://calendly.com/scheduling) or another reachable booking authority wins. A better pipe cannot settle competing reservations.

### 7. Loom — a recording the recipient can investigate

A tester records a 20-second UI glitch. At second 12 they press **Mark this**. The result is a clip beside a short note, the selected app version and a link to the relevant *sample* document. The maintainer can jump to the moment and open the fixture instead of asking three follow-up questions.

**Build:** use a prerecorded clip, two manual timestamps and a fixture version provider. Preview the exact outgoing bundle and remove anything unnecessary before export. Make a plain folder with a readable index; the recipient shouldn't need Spore. Don't attach a desktop-wide activity history.

**Verdict:** [Loom](https://www.loom.com/) is compelling because recipients can watch and respond easily. A giant archive nobody opens loses. Compare a clip alone with the bundle: can a colleague reproduce the problem with fewer questions? If so, reuse the bundle with whichever recorder or sharing service they already like.

### 8. Descript — edit a conversation from a notebook

A podcaster highlights three quotes in a transcript and chooses **Make a 90-second rough cut**. Each quote carries a source recording and precise time range. An edit-list node preserves the selection order, a renderer makes a preview, and the notebook links back to the original passage. Editing the wording of a quote must not silently move the audio cut.

**Build:** use a prerecorded sample and hand-timed transcript. Export an edit list first. Swap the notebook for a plain text selector, then change the source recording and require revalidation. Listen for clipped syllables; valid timestamps don't guarantee a good edit.

**Verdict:** [Descript](https://www.descript.com/) already solves the hard editing problem. Stay there for polished production. Try Spore if research notes, a transcript viewer and a producer's shortlist should all feed the same rough cut. Otherwise a small media script wins. The interesting output is an editable decision list, not another finished audio file.

### 9. Dext — a receipt inbox that keeps its doubts

A traveler drops ten receipts into a folder. The review screen says “Seven ready for review · two possible copies · one ambiguous currency.” Selecting a total opens the original beside it. A corrected currency remains a human correction, not something silently replaced on the next extraction.

**Build:** use invented receipts and hand-prepared extraction results. Keep the original reference, proposed values, corrections and export status separate. Reimport a renamed copy and include two legitimate purchases of the same amount. A guess can flag a duplicate; it shouldn't discard either receipt. Export a draft CSV only.

**Verdict:** interchangeable capture sources and a local review queue could save time before bookkeeping. [Dext](https://dext.com/en) is far more attractive if reliable extraction, accounting integrations and collaboration are the actual job. Let a bookkeeper compare the draft with a plain folder. Count corrections and missing evidence, not merely how many fields were filled.

### 10. Retool — give one workstation an application nobody would buy

A volunteer repair café needs one screen: **Find ticket · photograph item · print label · record pickup**. The ticket list lives in one tool, the camera in another and the label printer has a local utility. Nobody wants to maintain three integrations in a custom web app for a desk used twice a month.

**Build:** a hand-designed panel with four actions, a fixture ticket list and a printer that writes a preview. Interrupt after the ticket is saved but before the label prints. The next volunteer should see **Reprint label for ticket 42**, not **Create ticket again**. Replace the printer without editing the ticket logic.

**Verdict:** [Retool](https://retool.com/) or a simple web app is a strong choice for shared data, app construction and managed deployment. A manifest cannot infer the operator's workflow or design a good screen. My bet is a narrower one: a tiny local panel becomes affordable because the devices and domain actions are already usable independently. If every panel requires brand-new adapters, that bet fails.

**Forced choice:** I'd build the Stream Deck simulation first, use the Zapier interruption test to expose missing guarantees, and spend my wild-card weekend on the repair café. I'd drop full Calendly-style booking first. Its most valuable property is precisely the one an occasionally offline workstation can't provide.

## 17. What would actually be difficult without Spore

**My answer is yes, with an important qualification.** Almost every individual demo here could be built more quickly without Spore. The interesting invention would be something *nobody had to build as a complete product*. A person installs one small piece for their own reason and discovers that it improves three applications whose authors never planned the feature. The hard part is making that work on someone else's desktop, including when the person who originally put the pieces together is gone.

### A. Install a new sense, not another application

Imagine someone publishes a little spoken-feedback provider for their own use. You install it. Suddenly a build tool, a laundry timer and an audio exporter can all tell you when a selected job needs a decision, without reading every progress update aloud. You change the output to a light on your desk during a recording. No application author ever implemented “studio light support.”

**What makes this hard:** a screen reader can already read accessible UI and OS notifications can announce completion. The unusual part is distinguishing *working*, *waiting for you*, *finished* and *no longer observable*, for just the jobs you chose, across applications with different lifetimes. That requires common meanings, not text scraping. It complements rather than replaces accessible native interfaces.

**Try it:** two fake jobs, one state snapshot per job and a text-only announcer. Add a second output that cares only about “waiting for you.” Later, use Watch for updates. If both outputs need to parse each application's prose, you've built two fragile adapters rather than a new sense.

### B. A bookmark for an unfinished decision

You're halfway through assembling an audio cut. Two clips could follow the introduction. Press **Leave this for tomorrow**. Close the editor. Tomorrow your notebook shows both candidates, the reason for the choice and a way to audition them in a different player. It doesn't reopen fifteen windows. It restores *the decision*.

**What makes this hard:** session restore normally belongs to an application; a reminder normally contains prose. Here a durable record names the source revision, the two ranges, the question and the allowed next actions. The project application owns that record. A player can preview it but cannot declare the edit approved. If the recording changes, show “source changed” instead of applying old offsets.

**Try it:** write the record as a plain file first. If all you ever want is a reminder, stop there. Spore becomes interesting when tomorrow's reviewer can choose a previously unknown player and return a structured choice to the project without either tool depending on the other's UI. A request handle is not the bookmark.

### C. A recipe that can explain what it means on *your* machine

I send you “prepare a field interview”: check available storage, make a project, start a recorder, take timestamped notes. You have a different recorder and no note app. Before doing anything, your desktop shows **storage supported · recording supported · timestamps available · notebook absent · save plain text instead?** You accept the substitution. My recipe never named your software.

**What makes this hard:** package managers can install identical dependencies; scripts can probe local commands; an AI agent can improvise a substitute. Here the goal is to preserve intent under *deliberately different* dependencies and explain exactly what is lost. Does the substitute timestamp against recording time or wall time? If that matters, it isn't interchangeable. A familiar command name is insufficient.

**Try it:** draw two imaginary desktops. Give each a different provider list and one provider that almost qualifies. Manually resolve the recipe and explain the rejection. Only then consider a small resolver using manifests and explicit behavioral examples. Don't equate discovery with authorization or run an action just to find out whether it fits.

### D. A feature contributed by the user, not by either vendor

A field researcher uses a recorder and a mapping app. A third person writes a tiny **mark observation** action. Pressing it associates the current audio position with a deliberately selected map point. Later, selecting the point auditions the surrounding ten seconds. Neither original application knows the other exists. A fourth person adds a photo viewer that understands the observation record.

**Why this one excites me most:** a map plugin can already launch a player. The harder achievement is a feature with no permanent host. Remove the mapper and the observations still make a useful audio index. Replace the recorder and the old field notes remain usable. The little linking application owns the associations; it owns neither the map nor the recordings.

**Try it offline:** a paper map with three point IDs, a sample audio file and a table of offsets are enough. Start from both directions. Then retire the original map UI. If the surviving index needs that UI to interpret its records, the feature never really escaped its host.

### The strongest objection to all four

D-Bus plus agreed interfaces, OS automation, ordinary files, an MCP server with several clients, or a sufficiently good plugin host could implement these ideas. **Spore doesn't get credit for the shared conventions until somebody writes them and somebody else adopts them.** Its plausible advantage is making the next small participant cheap enough that a person will build it for an audience of one.

I'd try D first. Give someone only the observation format, a sample and the ability to invoke playback. See whether they can add something you didn't specify, such as a chronological walk through a trip. Record every change required in the older tools. **An unexpected use with zero edits to the old participants would make me sit up.** If a plain file plus the OS's default player wins, keep the format and learn from that, too.

## 18. What I think you might be missing

**My strongest suspicion is that *you* are currently one of the components of Spore.** You know what both node authors meant, which command to try, what can safely be repeated and which part of the documentation is aspirational. You can fill in a missing convention without noticing you're doing it. The software can look interoperable when the interoperability is actually happening in your head.

I can't tell whether you're avoiding anything deliberately. I can point to a temptation in the backlog: most of the next hundred hours could be spent on interesting improvements whose success you can judge yourself. The experiment most likely to overturn your mental model takes an afternoon and another person. I'd be tempted to put that one off too.

### The five-minute example I would argue about

Take your own `alias.resolve alias=whatever | shell.run` idea. Imagine I implement the resolver and you implement the runner. We agree on the names of three fields and the example works. Then a user makes an alias for opening two files, one named `June notes.md`, in a sibling project.

| We both wrote | I might mean | You might mean |
|---|---|---|
| `command` | A program name to launch directly | A line to interpret as shell syntax |
| `args` | An ordered list preserving spaces and empty values | The rest of a command line to split again |
| `cwd` | Relative to where the alias was defined | Relative to the invoking window |
| `ok` | I successfully started the program | The program finished successfully |

Those are hypothetical contracts, not a report about a shipped runner. The point is that we can pass the same happy-path test and disagree on all four rows. The [pipe implementation](../spored/internal/mycelium/pipe.go) can select declared inputs by name. It cannot settle those disagreements for us. A better parser, more SDKs and a prettier manifest browser don't settle them either.

**What I'd do instead of writing a universal type system:** give that one handoff a one-page contract, two good examples, one example that must be refused and a little fixture a stranger can run. Start with direct program invocation, an argument vector and an explicit absolute working directory. State exactly what completion means. Make a separate choice later about interpreted shell text. Then find out which other handoffs actually need similar treatment.

### Four other bets I would challenge

1. **You may be overvaluing replaceability and undervaluing a really good default.** How often did you change notebook applications last year? How often did you capture a note? If an extra decision appears on every capture to make a once-a-year switch easier, it's a bad trade. Ship one opinionated route, make the result portable, and let the user change the route when they have a reason.
2. **You might be making the glue more powerful than the applications it connects.** When a command can be rewritten in transit, the application author, the person reading help and the person debugging the result can be looking at three different operations. I'd make an explicit transform beat a transparent one in a real example before investing heavily in Mutate. A narrow veto in Guard is a much easier promise to explain.
3. **The work everyone wants to use may be the work nobody wants to maintain.** It is fun to write the first Spotify adapter. Who volunteers for the fifth provider change, on three platforms, when the original author has moved on? Try handing a small node to a second maintainer. Time how long it takes them to understand what they must not break. That number matters more to an open ecosystem than the number of language starters.
4. **A platform can win a demo and lose a Tuesday.** The demo ends at the first `ok`. Tuesday starts with one stale result, an unavailable provider and a user who can't remember whether an operation finished yesterday. A visible receipt for a single meaningful action, with an honest “I don't know” when appropriate, might do more for confidence than a comprehensive live Witness view. Don't make the user the recovery mechanism for every integration.

### Ten more blind spots I'd put money on testing

**If you have two minutes, read 1, 2 and 10.** These are hypotheses about choices, not diagnoses of you or claims that the imagined failures have happened.

1. **You might be standardizing the wrong thing.** Imagine two developers agree on what a project handoff means, how to represent it and how to read it tomorrow. They exchange a Markdown file and get 90% of the benefit without a daemon. That would be a *success* for the idea and a problem for the architecture. **Test:** do the Git handoff with just a file. Name the first interaction that genuinely needs a live peer. Start the hub's job there.

2. **The person paying the integration cost may not get the benefit.** I maintain an editor. You want me to ship a node so somebody else's notebook can do something lovely. I inherit support requests from people who use neither my preferred notebook nor my OS. “It's great for the ecosystem” is a weak pitch. **Test:** uninstall every optional third-party node. What immediately gets better for *my* users when I add Spore support? If the answer is nothing, own the adapter downstream until there's demonstrated demand.

3. **Convenient composition can make yesterday's working command change meaning.** A producer already returns `title` and `path`. Tomorrow the consumer adds an optional `path` input, expecting people to specify it deliberately. A name-matching pipe can now pass a value the user never used to send. Neither author thinks they made a breaking change. **Test:** draw the effective arguments for an old saved workflow before and after that one optional addition. Decide when a saved workflow should follow new defaults and when it should preserve its original mapping.

4. **You could become the desktop's single point of annoyance.** If a failed notes plugin breaks notes, I blame the plugin. If my unrelated timer, launcher and Git helper all feel slow at once, I uninstall the thing they have in common. **Test:** while one fake provider takes ten seconds to reply, try an unrelated action in another application. Also try the original apps with Spore entirely off. Write down which functions should still work before optimizing anything.

5. **A user's unit of consent is often a task, not a capability.** “Prepare a report for me to read” and “send this report to the client” may share almost all their steps. A sequence of individually accurate technical prompts can still leave someone surprised by the outcome. **Test:** after reading the proposed UI, can a person tell you what will leave the machine, what will change and where they can still back out? Keep the underlying permission checks; measure comprehension separately.

6. **The happy path may be teaching you the wrong performance lesson.** You keep the hub and favorite nodes warm all day. A person who uses one action twice a week pays startup, discovery and readiness costs on almost every use. **Test:** time the first useful result after a fresh login, the second invocation, and the equivalent native shortcut. Include the time spent dismissing prompts. A fast router cannot redeem a slow routine.

7. **Cross-platform can mean three incompatible social contracts.** A Linux developer might expect a visible command and a working directory. A desktop user might expect the selected document and a native picker. A person on a shared workstation might expect everything to disappear at sign-out. Porting the transport won't settle any of that. **Test:** sketch “save this selection” on two platforms without showing a terminal. Standardize the result and cancellation semantics; let the interaction differ.

8. **You may be measuring creation instead of subtraction.** A new alias node, catalog and inspector feel productive. Did you actually retire a script, a repeated decision or a manual copy? Or do you now maintain both routes because the original is still the only one you trust on a deadline? **Test:** keep a two-column diary for a week: “what I stopped doing” and “what Spore made me do instead.” Count upkeep and interruptions, not just keystrokes saved.

9. **Who gets to decide what a common word means?** Two good notes providers appear. One treats `save` as append, the other as replace. If you personally arbitrate every disagreement, the project can be open source while its evolution still queues behind one person. **Test:** write the smallest expectations both could honestly meet, let the rest remain provider-specific, and ask a contributor to decide whether a third implementation qualifies using just those examples. Don't build a standards committee; try one disputed verb.

10. **Your strongest idea may be smaller than the name “Spore OS.”** Suppose strangers love an inspectable way to turn an existing app into a callable local tool, but don't want a new shell, store, identity system or desktop. Would you count that as winning? If not, you might overlook evidence of a useful product because it doesn't validate the whole vision. **Test:** finish this sentence before showing anyone a demo: “If people keep only _____, I will spend the next month making that excellent and postpone _____.” Keep the bigger vision; make it possible for evidence to change the order.

**One opposing blind spot:** you can overcorrect toward pragmatism. A script wins almost every isolated first task. If you demand that every experiment beat a script on day one, you'll never discover a genuinely new interaction between three independent tools. Reserve one deliberately strange prototype. Judge it on what a second person unexpectedly makes with it, not on setup time alone.

### The uncomfortable one for both of us

I've just helped generate twenty plausible stories from the same architecture. **Those are not twenty independent pieces of evidence.** Give me a different capable message bus and I could tell a surprising number of the same stories. Each time I say “a node could handle that,” mentally invoice the project for a real application, a maintainer and years of compatibility. A paragraph can hide a product's entire hard part.

There is also a perfectly legitimate answer of “I want to build a strange, delightful desktop for myself.” That goal needs no market validation. The danger is switching between *personal laboratory*, *useful everyday app* and *public standard* whenever one of them faces an uncomfortable test. Pick the one you're judging this month. Let the others wait.

### The experiment I'd run before expanding the roadmap

1. **On the plane:** write the one-page alias contract. Prepare three cases: a path with spaces, a missing working directory, and a program that launches but reports failure. Write down the expected visible result before writing the second node.
2. **After landing:** give somebody the contract and only one side of the exchange. Let them implement the other side or, if time is short, predict the exact results. Don't explain anything verbally. Each question they need to ask is a useful finding.
3. **Then take yourself out of operations too.** Give a third person a working pair, make one provider unavailable and see whether they can identify what happened and resume. Note every point where you want to take the keyboard.
4. **Interpret the result honestly.** If the two authors disagree, work on semantics and examples. If they agree but the user gets lost, work on default UX and recovery. If it works and nobody wants to repeat it, pick a better job. None of those results, by itself, calls for a new protocol verb.

**The question I'd circle in Obsidian:** If I disappeared for six months but left all the code, which part of Spore would still require someone to find *me* to understand how it was supposed to work? _____

## 19. How to tell whether someone actually wants Spore

**The moment I'd listen for is when they stop talking about your project and start showing you their work.** “Wow, that's powerful” is pleasant. “Hang on, let me show you the stupid thing I do every Friday” is when I'd close my laptop and look at theirs.

### The ten-minute version

1. **Before explaining Spore, ask about the last real occasion.** “When did you last have to carry something from one tool into another? Walk me through what you did.” If it went fine, let it be fine. You want to know whether there's a problem before you've suggested one.
2. **Give it one sentence.** “I'm building a way for tools on my computer to use each other's actions, so I don't have to wire up each pair separately.” Then show **one** working handoff with harmless sample data. Leave the architecture, roadmap and the other nineteen ideas out of it.
3. **Pause at the result.** Give them room to react before offering use cases. If they say “cool,” say “Thanks. Which part, if any, reminds you of something you already do?” Then listen. Record whether they made the connection themselves or needed your suggestion.
4. **Hand over the keyboard.** “What would you try next?” Let them choose a variation, or stop. If something is missing, ask how they handle it today before promising to build it. Say plainly what's a prototype.
5. **End with an easy out.** “Would you like to try this on a sample of your own, take a link, or leave it here?” If they try it, ask permission to check in after the next occasion the task comes up. No installation on the spot required.

### Things I'd perk up at, and how I'd respond

| What they say or do, unprompted | What it might mean | My next question |
|---|---|---|
| “Wait, I wrote a horrible script for this.” | They've already invested effort. The script might also be good enough. | “What happened the last time you had to change it?” |
| “No, the part I hate is getting the result **back** into the editor.” | They're correcting the demo against an actual workflow. You may have shown the wrong half. | “Could you show me that step?” |
| “Can I keep my current notebook?” | They're imagining a switch and naming its cost. | “What would have to keep working exactly as it does now?” |
| “If I add that once, could my tray app call it too?” | They independently spotted a reason to share an action. That's evidence for **Spore**, not just this demo. | “Where do you maintain those two versions today?” |
| “I'd use the output, but I wouldn't run a background service for it.” | Useful result, unacceptable delivery mechanism. Don't count it as either a sale or a total rejection. | “How would you prefer to get that result?” |
| “Can we try this odd case?” They open a sanitized example. | They're spending time to find out whether it fits. | “Before we run it, what would a correct result look like?” |
| “I know who needs this.” | Weak until they can name the task; stronger if they make an actual introduction. | “What did you see them struggling with?” |
| “I tried it again yesterday and went back to my script because…” | They gave it a real chance. You have a comparison, not a hypothetical objection. | “At which step did you switch back?” |

**Don't read personality as demand.** An enthusiastic friend can brainstorm integrations forever. A quiet skeptic may say very little, take the link and send a precise question three days later. A refusal to put unfamiliar software on a work machine tells you almost nothing about the usefulness of the workflow. Offer a sample on yours.

### Three different good ideas hiding in one reaction

Imagine you show the Git-to-notebook handoff from section 15. These are three different discoveries:

- **“Send me that Markdown template.”** They like the artifact. Give it to them. If that solves the problem, you learned something cheaply.
- **“Can I run that at the end of every shift?”** They want a repeatable application. A dedicated command might be enough.
- **“I already generate that summary. Can I feed mine into your preview and my teammate's notebook?”** They want independently written pieces to cooperate. **This is the response I'd be most excited about for Spore.** Ask them to try their producer, not to watch you build another one.

There's a useful reverse test: offer the simplest non-Spore version honestly. “If I gave you a script that did exactly this one thing, what would still be missing?” If they say “nothing,” believe them. If several people independently describe the same missing handoff, investigate that before the most impressive feature request.

### After they go home

Instead of “Did you like Spore?” ask **“Last time that task came up, what did you use?”** If it hasn't come up yet, you have no result. If it did, find out what they chose, where they got stuck and whether they needed you. A voluntary second use for their own work outweighs a successful guided install. Someone adapting it to a second tool without your help is stronger evidence for the platform.

**My first round:** talk separately to a few people who actually do the same kind of work, including someone perfectly happy with their current tools. Give them the same short demo. Don't tell the next person what the last one thought of. I'd take two independent descriptions of the same irritating step more seriously than ten unrelated suggestions for what Spore could someday become. That's a reason to run the next experiment, not proof of broad demand.

**Copy into Obsidian after each conversation:**

```text
Last real occasion / current workaround:
Their exact words before I suggested an application:
What they tried or showed me without prompting:
What they'd keep / what they'd stop doing:
Evidence for the result, the app, or the shared platform?
Where I had to intervene:
What would argue against my favorite interpretation?
Next natural opportunity / what they actually chose:
```

For a longer trial, see sections 9–12 of the [open-source adoption SWOT](./Spore-Open-Source-Adoption-SWOT.md).

## 20. The timeline as a protocol experiment

### The demonstration I'd actually want to see

You're running a small meetup. On your laptop, a rundown app knows which talk is next. A timer knows how long the current speaker has left. Neither knows the other exists. You're tired of having to keep both windows visible. Pick the two sources, name this arrangement “Thursday talks,” and open a timeline.

```text
ORGANIZER · Thursday talks                 STAGE · Thursday talks
18:02  Intro started                       Now: Introduction
18:03  Speaker requested a shorter slot    02:00 remaining
18:04  Intro shortened by 2 minutes         Next: Local tools
18:05  Timer adjusted                      [no controls]
       [Pause timer] [Change next talk]
```

Those are **not two layouts of the same payload**. The private comment belongs only on the organizer's side. The stage receives the current public titles and remaining time, not a copy of the history with a few rows hidden. At first, both displays are ordinary local processes using made-up data.

Now close the timeline. The stage keeps working. Reopen the timeline. Change the public display to a light that goes amber during the final minute. A keyboard can still operate the timer. Replacing the display did not mean moving the timer, transferring control, replaying an old button press or requiring the rundown author to support the light.

**That's the experiment.** The impressive moment isn't when the second screen lights up. It's when the application you thought was the center of the system disappears and nothing else has to restart.

### Three meanings of “timeline” that lead to different products

| If you mean… | What a person expects | Who has to remember something? |
|---|---|---|
| A live board | “Show me what's true now, even if I join late.” | Each source can answer a current-state request. |
| A journal | “What did we decide, and when did it change?” | An explicitly chosen journal retains specific events under a retention policy. |
| A rewindable application | “Take me back to the exact state before the change.” | Every participant needs a restoration contract. Showing an old value doesn't undo anything. |

I'd build the board plus a **small, intentional journal** of decisions. A clock ticking sixty times is one timer interval, not sixty meaningful events. Don't build rewind. Don't use Witness as the journal. It is a diagnostic view of instrumented traffic, potentially incomplete and much broader than a person's deliberate record. A picture of a private hour-by-hour history would also make a terrible default feed to give another person.

### The smallest useful separation

```text
keyboard or button ── request ──> timer           (owns time and pause)
operator's editor ─── request ──> rundown         (owns talks and corrections)

timer + rundown ── selected public state ──> stage view OR light
timer + rundown ── selected decisions ─────> organizer journal ──> timeline
```

These are **logical** paths, not extra peer-to-peer sockets. Calls still pass through one local hub. The operator chooses the bindings. The sources retain the facts. A trusted participant prepares any smaller result *before* crossing an audience boundary. A view owns presentation and its own preferences, not the underlying work. A control is another caller with its own permitted actions. An app can play more than one part, but combining the parts shouldn't be mandatory.

Use a tiny ordinary settings file for the experiment. For instance, the stage binding might read like this on paper:

```text
Thursday / stage
  title, next title  <- room A rundown / public summary
  remaining, paused  <- talk timer / current state
  renderer           = large text
  on missing timer   = show "time unavailable"
  actions            = none
  lifetime           = this session
```

This isn't manifest syntax, a new wire language or a grant. Changing `large text` to `light` is a routing preference. Making a private source available to the light is a separate decision. If a required provider disappears, show the broken connection and offer a choice; don't silently select the next provider matching a short name.

### Six changes to run on paper before touching the router

| Input | Organizer sees | Stage receives / displays |
|---|---|---|
| 1. Rundown item `a`, revision 1: “Intro”; timer `t`, revision 1: 4 minutes. | Start entry and current timer. | Intro, 4 minutes. |
| 2. Organizer adds a private reason for changing the slot. | One private note. | No note, no note text, no placeholder implying one was hidden. |
| 3. Timer `t`, revision 2: 2 minutes. Deliver the same update twice. | One adjustment, not two decisions. | 2 minutes, not a second subtraction. |
| 4. Rundown corrects `a` to “Welcome” at revision 2. An older copy of revision 1 arrives late. | Correction retained if this journal records edits. | Welcome. No regression to Intro. |
| 5. Close the timeline. Withdraw `a` at revision 3. Start a replacement stage display. | On return, history comes from the journal if retained. | Fresh public snapshot: no current talk; don't resurrect the withdrawn item. |
| 6. End the stage binding while the operator keeps the timer. | Timer remains available locally. | No new deliveries. A disconnected display may retain old pixels; require visible expiry for a real device. |

For these fixtures, a source owns an item key and a monotonically increasing revision within a session. A withdrawal is explicit. A missing source isn't proof that the item was withdrawn. Compare revisions only within the same source, session and item. Resetting a timer starts a new interval; a delayed update from yesterday must not become today's timer. These are **example application rules**. I wouldn't put any of those nouns in the core grammar yet.

**The hard case that isn't in the table:** a timer update and a rundown correction race. There is no universal “real” order just because the journal sorted two timestamps. If the timer must be attached to a particular talk, say which talk and which interval. Otherwise label the display as two independent readings. A beautiful chronological feed can suggest causation that neither source claimed.

### Prove what the protocol contributed

1. **Baseline:** give both views the same small, preselected public snapshot in a file. Let them refresh manually. Give the private journal a separate input. This may already solve the problem.
2. **One hub:** replace the file reads with ordinary requests to two fixture providers. Request current state on open. Make a late arrival and a refusal visible. No Watch dependency. Count the configuration and extra processes, not just lines of client code.
3. **Live updates:** if timely changes materially improve the experience, use a change notification as a reason to refresh. Reconcile after a missed notification, reconnect or detected gap. If durable history matters, a snapshot can't recover decisions that came and went; keep a source journal with an explicit history contract or display a gap.
4. **Only then test Watch:** a selected timer for one room, two independent observers, one detaching while the other continues. Watch would express interest and lifetime. It would not supply initial truth, a journal or remote consent by itself. The [hub Watch handler](../spored/internal/mycelium/watching.go) in this checkout is a stub.
5. **Invite another author:** give them only the public contract and fixtures. Ask for a different output. Configuration changes are expected. Record every code edit in a pre-existing participant, every extra right requested and every assumption they had to ask you about. Count the central coordinator as a participant too.

**The cheap preliminary experiment is already suggested by this workspace.** The [smoke runner manifest](../../spore-smoke/smoke/smoke.manifest.spore.yaml) and [report manifest](../../spore-smoke/report/report.manifest.spore.yaml) describe separate responsibilities. The report generator accepts a Base64-encoded YAML body and returns an HTML path. Could a second renderer make a terse “which test needs attention?” view from one synthetic, documented result without knowing how to run tests? The manifests are v0d2 and `smoke.run` declares no outputs. Don't assume a v0d3 pipe already connects them. This is a cheap test of data portability, not proof of interactive rebinding.

**Stop condition:** if the file-based version does everything the operator values, keep the file and move to a case with independent control, live selection or participant turnover. If every renderer has to know the private schema of both apps, fix the handoff. If every new renderer needs a change to one central application, you've built a plugin host again.

## 21. What the three layers change

### A star carrying a mesh of choices

The physical topology and the user's mental model answer different questions. “Where do messages go?” To the local hub. “Who can I put together?” Potentially any willing participants with compatible contracts and permission. A central arbiter and peer applications aren't contradictory. They become contradictory if the arbiter insists that every application must use its UI, database, project model or store.

**My definition of a peer:** it can offer something useful without owning the whole experience. It can also say no. The editor doesn't need to run inside the meeting app. The meeting app doesn't get to commandeer the editor. The user can replace the presentation without replacing the data owner. That is a stronger and more testable claim than “everything can talk to everything.”

| Situation | Who makes decisions? | What changes in the meetup? | What shouldn't change? |
|---|---|---|---|
| **1. Local application mesh** | One local hub mediates participating nodes; the source owns domain state. | Two apps and two views on the laptop. | Each action has an identifiable caller and a defined result. |
| **1, upper edge. Satellite** | Still one administering hub. A phone or status light is an endpoint, not another arbiter. | The phone shows the stage summary. It can sleep, disconnect or be replaced without running `spored`. | Losing the phone doesn't end the session or grant control to its replacement. |
| **2. Network mesh** | Two hubs under one administration each govern their local resources. | A venue server runs the display while the laptop owns the program. Both can do useful local work apart. | A request selects the intended room and source. Shared ownership doesn't make every capability global. |
| **3. Social** | Two independent parties can make different decisions. | A guest chooses their own display and can decline or leave; the organizer chooses what to offer. | Seeing a talk title doesn't confer permission to change the program, inspect other talks or invite more people. |

**A network packet isn't the transition to layer 2. An independent hub is. A second person's decision isn't just a longer network route.** A borrowed screen may raise a layer-3 *audience* question even if the underlying transport is still a satellite connection. Conversely, two of your own servers in different countries can remain a layer-2 administration problem. Cloud hosting is a deployment choice: a relay, an always-on owner of state and a third party retaining history make different promises.

### Where I'd push back hardest

**“Bringing in another person almost for free” is an excellent goal for the person writing the timer, and a dangerous expectation for the system as a whole.** If the timer already exposes an intentionally shareable state, a guest display should require no timer rewrite. But somebody still owns invitation, acceptance, audience, expiry, withdrawal, offline copies and disagreement. Make those obligations reusable. Don't make them invisible.

**A peer ecosystem can accidentally crown a new winner.** If my otherwise ordinary view must be blessed by a single store, copy private Shell conventions, receive the full Witness feed, or persuade one maintainer to add a case to a giant router, Spore has moved the wall. Test a third-party view that uses a documented subset, runs outside your UI and can disappear cleanly. Let a curated store be one convenient distribution channel, not the definition of interoperability.

**The strongest rival isn't a walled garden.** D-Bus, ordinary APIs, shared file formats, open home-automation systems and OS services already support useful cooperation between independent authors. A plugin host also solves hard problems for its authors: discovery, consistent UX, shared state, updates and support. Spore has to recover enough of that convenience without demanding a common host. Measure whether a new participant needs less special knowledge, not whether you can draw more arrows.

### What belongs in which document?

| Belongs in… | Example | What I'd resist |
|---|---|---|
| Core protocol | Request identity, result, refusal, observation lifetime, disappearance of a participant. | A universal timeline item or the notion of a meeting. |
| Small optional application contract | What a timer snapshot means, stable item references, correction and withdrawal semantics. | Requiring unrelated apps to adopt a common database model. |
| User-owned configuration | Which timer, which room, which projection, which display, what to do when absent. | Treating a saved choice as a permanent authorization. |
| Local policy and OS controls | Which caller can ask, what can leave, what a process can do outside the router. | Treating possession of a reference as permission to use it. |
| Future inter-hub agreement | What is offered, under whose authority, for which audience, for how long, with what result on interruption. | Copying the local registry and treating a remote participant as a local system node. |

### Why “OS” makes more sense to me now

I initially treated the name primarily as an onboarding cost. I now see a coherent technical ambition: a set of small, permission-aware interfaces to OS capabilities that people can compose as readily as terminal tools. I'd keep that ambition and still say explicitly that users aren't replacing their kernel or desktop.

| First useful interface | Why it belongs in the experiment | Where I would stop |
|---|---|---|
| Time | Start a named timer, read current state, explicitly pause it. | Don't promise a recovered alarm just because a watch was active. |
| Sound | Play one chosen cue on the selected output when time runs out. | Don't make audio capture or global mixer control prerequisites. |
| Windowing | Present one selected view; allow the person to choose the destination. | Don't require control over every other application's windows. |
| Files | Pick a document, preview a derived result, save a chosen artifact. | Don't assume a path names the same object on a second machine. |

I would start with **time plus a silent visual cue**. Sound and windowing can become independent experiments later. Unix-like composition is the inspiration, not a reason to conflate a byte stream, a completed field, an ongoing observation and a durable record.

## 22. New things to make when the user owns the connections

These are deliberately small. Each lets you change **one relationship** that an application usually decides for you. Build the local version first. A future version involving other devices or people is a thought experiment, not a prerequisite.

### 1. Borrow a button, not a desktop

A speaker uses their own preferred input device to advance a slide. The organizer keeps the screen, file and presentation software. For the duration of the talk the speaker is offered only **next** and **previous**. At the end they can no longer change the deck. The presentation app never needed to implement guest accounts.

**Local version:** two input processes, one dummy slide counter, one display. Withdraw one input while the other continues. **What it teaches:** a control can change hands without transferring the view or the underlying resource. **Skip it if** an ordinary clicker solves the actual need. The interesting case is where participants need different inputs or genuinely different authority.

### 2. A household board made of answers, not accounts

Two people want to know “can we both leave by six?” One uses a calendar, the other a task list. Each contributes just “ready,” “not yet” or “unknown.” A hall light, a phone tile and a dinner-planning tool can consume that answer. Neither person needs the other's appointments or tasks. One person can withdraw without deleting the other's setup.

**Local version:** two fixture sources with conflicting answers. Remove one and show “unknown,” not “yes.” **What it teaches:** an absence can be a meaningful state. A summary can still reveal patterns, so let each contributor see precisely what they disclose. **Skip it if** a shared calendar is already comfortable for everyone.

### 3. One document, different senses

A language teacher marks a passage once. One student chooses line-by-line text, another audio, a third a vocabulary exercise. The teacher changes the passage; the student keeps their own presentation preferences. An exercise identifies the version it was based on rather than grading against revised text.

**Local version:** a paragraph, two renderers and one correction. **What it teaches:** the recipient owns rendition while the source owns the text. **Skip it if** a static accessible document meets the need. Don't claim accessible design without involving the people using the actual outputs.

### 4. A queue whose customers choose how to wait

A repair café gives someone ticket 42. They want a light or vibration when the item is ready, not an account, push notifications from the shop forever, or a view of the whole queue. At pickup that relationship ends. The technician keeps the repair history.

**Local version:** two tickets, a technician view and one single-ticket reader. Close and reopen the reader; it must find the current answer without replaying every repair step. **What it teaches:** selected observation, expiry and recovery. **Skip it if** the display has to read the whole queue and filter locally. The number 42 is a label, not permission.

### 5. A second opinion that doesn't own your work

A video editor sends an approved list of chapter titles and durations to a reviewer. The reviewer marks one chapter “too long” in their preferred tool. The editor can accept, reject or postpone that suggestion. The reviewer never has to open the source footage and their annotation doesn't directly edit the project.

**Local version:** exchange a revision-tagged outline and an annotation. Reorder the chapters before the reply. **What it teaches:** a proposal is neither a command nor a mutation. **Skip it if** ordinary document comments suffice. Try it when the author and reviewer genuinely want different tools.

### 6. Move the interruption, not the work

You are recording audio. A long-running job needs a choice. Instead of a desktop alert or audible ping, a desk light asks for attention. Open a small decision panel when ready. If you already answered at the keyboard, the panel says “resolved,” and doesn't offer the action again.

**Local version:** one pending decision, two ways to display it, one owner accepting the answer. **What it teaches:** presentation and decision ownership differ. Start with an ordinary application choice, not a system permission prompt. **Skip it if** a notification is all you need. A real decision that can go stale is the point.

**My picks:** 6 is the most revealing local experiment after the timeline. 1 best separates input from authority. 2 is the best social thought experiment because “I don't want to share that anymore” is an ordinary, successful outcome.

## 23. Six more businesses seen from the middle

The first ten comparisons asked which job you might replace. Now ask **which relationship the product currently arranges for you, and whether anyone wants the freedom to rearrange it**. The links are vendor descriptions, not proof of missing features. These are experiments, not claims of market demand.

| Reference | What the host usefully provides | What I'd try separating | Why the existing product might win |
|---|---|---|---|
| [Microsoft / VS Code commands](https://code.visualstudio.com/api/extension-guides/command) | An extension can call registered commands and use the editor's context. | Keep selection in the editor. Send a chosen outline to an independent rehearsal timer and notes view. Change editors without changing the timer. | If the operation is meaningful only inside the active editor, its extension API is the right home. |
| [Slack app surfaces](https://docs.slack.dev/surfaces/) | A shared place where team members already receive and interact with app output. | Let a release owner offer a decision request to a desktop panel or Slack. The release tool owns whether it is still pending. | A team often **wants** one visible conversation and common history. Extra destinations can fragment accountability. |
| [Renewed Vision / ProPresenter](https://www.renewedvision.com/propresenter) | Integrated live production and presentation tools. | Independently select the rundown, speaker timer, operator controls and stage output. Start with timing only. | Live operators value rehearsed reliability and a clear support owner. A modular rig that needs an integrator at every event is worse. |
| [Nabu Casa / Home Assistant](https://www.home-assistant.io/integrations/) | A mature, open ecosystem for integrating devices and services. | Let a desktop workflow offer a small state to an existing home setup. Change the local source without changing the room automation. | This is a counterexample to “only walled gardens.” If Home Assistant already handles both ends well, use it. Don't write another device catalog. |
| [Plex Media Server](https://www.plex.tv/your-media/) | Library organization and playback across clients. | Separate a group listening queue, a room display and a guest's ability to suggest the next item. Leave media delivery to the player. | Streaming, indexing, formats and playback are most of the work. A queue is only valuable if it cooperates with the existing player. |
| [Dropbox file requests](https://help.dropbox.com/share/create-file-request) | A recipient can collect files in a chosen folder from people who needn't have an account. | Make “submit one item” a reusable input to a local review queue, not permission to browse it. Start with dummy submissions. | A link that works for a stranger immediately sets a high bar. If they must install a hub to send me one thing, I'd keep the link. |

**The more interesting alternative business experiment:** a small event technician sells setup and dependable operation of a room, not ownership of every application used in it. The organizer keeps a readable configuration and can hire somebody else next year. Another person can specialize in one excellent stage display. The open-source test is whether either can leave without taking the whole event's working setup with them. The obvious downside is support: someone must own the assembled result even when each supplier says its component works.

**What changed from the Zapier answer:** I'd still keep hosted intake where it helps. But a reliable job chain tests automation, while a different person taking over one input, selecting a different output and leaving again tests your peer model. The latter now gets my first weekend.

## 24. What I would build next

| Time box | Work | Evidence to keep | What not to start |
|---|---|---|---|
| 30 minutes | Draw the six changes in section 20. Give a second person the inputs without your expected answers. | First point of disagreement, including a legitimate alternative interpretation. | A general event schema. |
| First focused session | Build the local file comparison and two ordinary read-only calls with synthetic data. Show a private journal and a separate public snapshot. | A late start, a correction, and a view receiving only the intended fields. | A cloud account, a stream of every hub message or a universal GUI. |
| Second focused session | Bind the public result to an unrelated output. Close the configuration UI. Remove one source and restore it. | What survived, what had to be edited, what the user could fix without a developer. | A new grammar for configuration. |
| First independent handoff | Give another author the contract and examples. Let them choose the second output or input. | A real disagreement or a new working combination. Both count as progress. | Counting a guided demo as independent proof. |
| Next, only if needed | Add selected live observation or a narrow veto to address one observed missing guarantee. Repeat with the pending-decision example. | Evidence the same **protocol** rule serves different apps. | Implementing Watch, Guard, Mutate and networking as one milestone. |

**Order of confidence:** a diagram is a hypothesis; a working pair is an implementation; an independent peer is evidence of interoperability; an unchanged old peer surviving a new use is evidence of extensibility. None of those by itself establishes user demand, security or distributed reliability.

**Before moving up a layer:** write down who owns state, who may see it, who may change it and what happens when they leave. Then change only one thing: add a satellite, add a second authority under the same operator, or add an independent person. The [security note](./Spore-Security-Design-Review.md#7-permissions-across-the-three-layers) lays out the different questions. The [SWOT](./Spore-Open-Source-Adoption-SWOT.md) distinguishes protocol evidence from adoption evidence.

If I had to cut the whole plan to one acceptance test, it would be this: **a person you didn't coach replaces a view you wrote, without editing the sources, inheriting the old view's authority or losing the work.** If that's easy, the timeline can be a terrible product and still have been a very good idea.
