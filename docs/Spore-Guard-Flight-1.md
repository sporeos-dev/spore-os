# Spore OS | Guard | Entebbe to Brussels

Companion: [v0d3 spec vs implementation](./Spore-v0d3-Spec-vs-Implementation.md).

> **The demo:** the same caller, with the same grant, can read `today.md` but not `private.md`. The rejected call never reaches the provider. The caller can immediately reuse the rejected handle. Then make the same rule hold when the input comes from an earlier pipe stage.

This is a hands-on walkthrough, not a patch already applied. The Go examples are there if you get stuck. The names and attachment policy below are proposals, not new protocol requirements.

**Offline verification of the expanded guide:** I combined the Go snippets below, including the optional labs, applied the router edits in a temporary Go overlay, and ran the full `internal/permission` and `internal/mycelium` test packages with downloads disabled. Both passed, including all nine new guard tests. The policy provider and shell are in-memory fixtures, not separate processes. The working tree was not changed.

## Start here, even if you have 15 minutes

- [ ] Open `spored/internal/mycelium/mycelium.go`. Find **both** `m.allowance.Can(` calls.
- [ ] Open `spored/internal/mycelium/ai_pipe_test.go`. Find `setupPipeTest`. This is your whole fake Spore installation.
- [ ] Read the 20-line `../spore-os-protocol/versions/v0d3/GUARD.md` from the repo root.
- [ ] Write this at the top of your scratchpad: **Resolve first. Permission first. Guards may only say no. Dispatch once.**
- [ ] Go to **1. Make one request fail**. Don't begin with a manifest schema.

| Focus left | Target | Stop when |
|---|---|---|
| 45 min | One failing test and a traced request | You can explain why `read` is really `source.read` and who receives a denial. |
| 3 h | One local guard, shared by both request paths | One allowed request reaches the provider; one denied request doesn't; the same handle works again. |
| 5 h | Confidence in the router | A pipe carrying a forbidden path stops at the right stage, delegation works, and a base denial doesn't call the guard. |
| 7 h | Prove the node-shaped design in a test | A separate policy request gets its own reply and the decision drives delivery. No production network wait or new grammar. |

**If you get one thing right, make it the pipe test.** A policy that checks only what the user typed misses arguments created by the previous stage. If tired, skip the provider experiment and leave that test green.

### How to use the longer version

Read **0 → 1 → 2 → 3** in order. Then **4** if you're still awake. Everything else is a reference manual. Don't read the whole note before touching the code. The deep dives are alternatives to spending an hour staring at a red test, not another seven hours of homework.

| If you're thinking… | Jump to this heading in Obsidian |
|---|---|
| “I know what I want but I can't see where it goes.” | [[#A. Follow one message all the way through]] |
| “There's a lot of Go here. What do I actually type first?” | [[#B. Build the helper in four passes]] |
| “I don't trust a green test. How do I prove the provider got nothing?” | [[#C. Watch both ends of the wire without sockets]] |
| “The user just said yes. Why did the request still fail?” | [[#D. Follow a real confirmation and a veto]] |
| “Does this still hold when output was streamed?” | [[#E. Feed a guard from a stream]] |
| “Which node actually gets to enforce a guard? What if there are several?” | [[#F. Design the attachment before the grammar]] |
| “My test node works. Can I ship a remote check?” | [[#G. Design the remote wait on paper]] |
| “I just want to finish something before landing.” | [[#H. Turn the results into a small spec change]] |
| “Nothing works and I can't look it up.” | [[#When you're stuck]] |

**Minimal restart card** — leave it in your scratchpad every time food or sleep interrupts:

```text
Last green test:
I am on the route: direct / synchronized / pipe stage ___
If I send ___, the next observable event should be ___.
Instead I saw ___.
Next smallest edit (one sentence):
```

When you resume, rerun the last green test before trying to reconstruct the entire design. The numbers in this note are focus budgets, not clock times.

## 0. Get a green baseline (10 minutes)

All commands below start in the **Go module**, not the Git root. No daemon, store, service install, Internet, real filesystem operations, or user prompts needed.

```bash
cd /home/mh/dev/spore-os/spored
git --no-pager status --short
GOPROXY=off GOTOOLCHAIN=local go test -count=1 ./internal/permission ./internal/mycelium
```

That exact offline test passed before the flight. `-count=1` reruns tests; it doesn't redownload anything. For the rest of this terminal you can `export GOPROXY=off GOTOOLCHAIN=local`. A new terminal resets those settings.

**Protect the watch work.** At preboarding `internal/mycelium/mycelium.go` already had watch edits and `internal/mycelium/watching.go` was untracked. Keep both. Don't restore the router from Git or use `git clean`. If separating a commit, stage individual guard hunks only; check the staged diff. Nothing here needs to alter watch.

```bash
rg -n 'allowance\.Can|mapHandle|awaitRequest|OnSynchronizedRequest' internal/mycelium/mycelium.go
rg -n 'setupPipeTest|pipeResult|pipeCall' internal/mycelium/ai_pipe_test.go
go test -count=1 ./internal/mycelium -run 'Test(PipeChecksEachStage|SynchronizedRequestChecksOriginalCaller|DelegatedRequestAuthorizesRequester)$' -v
```

If the build breaks, **don't clear any caches in the air**. Jump to *When you're stuck*. If `rg` isn't installed, use editor search or `grep -nE`.

### What is half done

The existing permission layer is the expensive half. Keep it. In the working tree I checked, the v0d3 guard document describes a possible interaction, but I didn't find a named guard registry or runner in the active router. If you have a separate local implementation, use the tests below as acceptance tests for that implementation rather than building another one.

| Existing code, relative to `spored/` | What to take from it |
|---|---|
| `internal/permission/allowance.go` → `Can` (around line 91) | Manifest risk, admin confirmation, persistent grants, system callers, permission requests, one-use tokens. This is not a pure lookup. |
| `internal/mycelium/mycelium.go` → `OnMessage` (around 329) | Direct route. Failure uses `event.Dispatch().Response.Notify(...)`. Success eventually sends a request. |
| Same file → `OnSynchronizedRequest` (around 442) | Same permission gate, **different delivery of the result**: `ctx.Respond(...)`. This includes pipe stages. |
| `internal/mycelium/commandMap.go` → `retrieveNodeAndFqName` | `read` becomes `source.read`. Match the resolved name. Don't resolve the user's spelling again. |
| `internal/mycelium/util.go` → `deconstructOrigin` | `actor:caller` yields original cast, requester `caller`, actor `actor`, in that order. |
| `internal/mycelium/pipe.go` → `runPipe` | Forwards selected fields, creates a stage handle, then submits a synchronized request per stage. |
| `internal/mycelium/handleMap.go` | Each live handle has an origin and expected responder. Avoid creating a target handle on denied delivery. |
| `internal/event/message/response_event.go` → `ResponseError` | Produces a hub error with the requested handle, command and destination; quotes `what` for you. |
| `internal/cparser/cparser.go` → `ParseAndValidate` | Parsed, unquoted `Args` and separate `Flags`. Parse for inspection without serializing the result back over the original. |

Use function names when lines drift. Stick with `internal/mycelium/` for this work, not a similarly named permission check in `internal/bus/`.

### Choose the boring contract for today

```text
caller:     read path="private.md" ~h1
hub:        resolves source.read on source; caller has permission
guard:      no
caller:     ~h1:read error code=NotPermitted.Mycelium what="not allowed"
source:     [nothing]

caller:     read path="today.md" ~h1
hub:        same route, same permission, same now-free handle
guard:      yes
source:     [one request]
caller:     [one ordinary provider reply on h1]
```

This is the **router-level** view. Don't require transport-added `capture=` in these unit tests. The spec's `NotPermitted.Policy` example illustrates an idea; today reuse the router's `NotPermitted.Mycelium` denial. A distinct code can be a deliberate protocol change later.

| Situation | Proposed result |
|---|---|
| Unknown/ambiguous command or reserved `cast=` | Keep existing rejection. Don't consult a guard. |
| Ordinary permission says no | Stop. Never give a guard an opportunity to grant or inspect the operation. |
| Permission says yes, no matching binding | Exactly today's route. No extra parse. |
| Permission says yes, several guards match | Run in declared slice order. All must allow. Stop at first denial. |
| Binding present but empty/nil, or guarded input cannot be parsed | Fail closed. Don't quietly turn a configuration error into no policy. |
| A grant or system identity got the request past `Can` | Still run applicable guards. The fixture relies on this. |
| Token admitted the request, then a guard denied | Token stays spent. Never call `Can` twice or undo consumption. |

The last choice follows `../../spore-os-protocol/versions/v0d3/SECURITY.md` from the module: permits are consumed on authorization, even when the operation fails. An existing grant that made a token unnecessary doesn't consume it. Don't move guards inside `Can`: `request.permission` can cause `Can` to call itself with a token and would make it easy to run a guard twice.

### Two different meanings of permission

Imagine granting your editor permission to call `filesystem.read` once during installation. Tomorrow the editor opens a different note. You don't want to grant the whole capability again just to express “this project is outside the editor's current workspace.”

1. **Ordinary permission** answers whether this identity may use this capability, including any required confirmation. The hub owns that decision.
2. **A guard** imposes an additional condition on this particular delivery. It can narrow an existing permission without editing the grant.
3. **The provider** still validates the operation. It can return “file not found” or reject the path. A successful check isn't a promise the operation will succeed.

Think of the effective permission as a conjunction, **but not a commutative implementation**. In boolean algebra `A && B` and `B && A` agree. In Spore, `A` might ask a person for confirmation or spend a permit. `B` might disclose a filename to another node. Running `B` first changes who learns what. Running `A` twice changes what the user sees. This is the central design choice for the flight.

One consequence you may dislike: a person can answer yes and then get a policy denial. That is intentional in this first design. If you want to avoid unnecessary prompts later, specify a separate pure, local preflight check with a much narrower information contract. Don't reorder the whole permission sequence to save one prompt.

## 1. Make one request fail (15–50 minutes)

Start with an **in-process Go predicate attached to one fully qualified request**. This isolates the real question: exactly where does a veto stop delivery? It isn't a finished system for installing policy nodes.

Work in `internal/mycelium/`. Proposed files:

- `guard.go`: private request facts, predicate type and one helper.
- `mycelium.go`: one field and two call-site substitutions. Preserve the existing denial branches and returns.
- `ai_guard_test.go`: put the supplied test snippets here, `package mycelium`, so they can use the existing private fixtures. No changes to existing tests.

### Test first

`setupPipeTest` does four useful things: resets the event dispatcher, creates a hub with test state, gives `caller` system trust, and connects `source.read`, `target.write`, `target.finish` to a fake endpoint. It works for **non-pipe** requests too. Don't call `t.Parallel()` with this fixture. Its reply function is invoked only if the target is actually called.

```go
package mycelium

import (
    "fmt"
    "strings"
    "testing"

    message_event "spored/internal/event/message"
)

func guardOK(c message_event.IRequestContext) string {
    return fmt.Sprintf("~%s:%s ok", c.Handle(), c.Command())
}

func todayOnly(in guardInput) bool {
    path, ok := in.Arg("path")
    return ok && path == "today.md"
}

func TestGuardDirect(t *testing.T) {
    m, ep := setupPipeTest(t, guardOK)
    m.guards = map[string][]requestGuard{"source.read": {todayOnly}}

    m.OnMessage(message_event.Raw(`read path="private.md" ~h1`, "caller"))
    denied := pipeResult(t, ep)
    if denied.Handle() != "h1" || denied.Destination() != "caller" ||
        !strings.Contains(denied.Message(), "NotPermitted.Mycelium") {
        t.Fatalf("wrong denial: %s to %s", denied.Message(), denied.Destination())
    }
    select {
    case call := <-ep.calls:
        t.Fatalf("denied request reached %s", call.Command())
    default:
    }

    m.OnMessage(message_event.Raw(`source.read path="today.md" ~h1`, "caller"))
    allowed := pipeResult(t, ep)
    if allowed.Handle() != "h1" || !strings.Contains(allowed.Message(), " ok") {
        t.Fatalf("allowed reply: %s", allowed.Message())
    }
    if call := pipeCall(t, ep); call.Command() != "source.read" || call.Origin() != "caller" {
        t.Fatalf("wrong delivery: %s from %s", call.Command(), call.Origin())
    }
}
```

```bash
go test -count=1 ./internal/mycelium -run '^TestGuardDirect$' -v
```

First red is expected: missing types/field. Add the types and field from section 2, but leave the router calls alone. Run again. **The useful red** is obtaining a normal `ok` for `private.md`. Now you know the test can detect a router that forgot to run the policy.

The error message I'd hope to see at this point looks roughly like:

```text
wrong denial: ~h1:source.read ok to caller
```

That's much more informative than a timeout. It proves your endpoint is subscribed, `caller` can call `source.read`, the abbreviation resolved, and the ordinary response reached the test. Keep those four pieces unchanged until the only difference is the new gate.

**If using VS Code's save-time import cleanup**, paste a complete function with its imports before saving. During the red step the two type declarations can live alone in `guard.go` without the import block. Go doesn't allow unused imports, even in temporarily unfinished code.

The path is an opaque fixture value. This proves message delivery policy, not filesystem confinement. Don't start solving relative paths, symlinks or OS permissions.

## 2. Put one gate in two places (50–120 minutes)

Draw this on paper before writing code:

```text
resolve identity + raw/IO shaping + reserved fields + command lookup
                                  |
                        existing Allowance.Can
                              no  |  yes
                       stop <-----+----> guards for this exact FQ name
                                             | no: existing denial
                                             | yes
                                       map target handle
                                       remove request.permission
                                       dispatch / await as before
```

The guard must be before `mapHandle`. No target handle, waiter or cleanup is needed on a veto. For pipes an **outer** pipe handle already exists; `runPipe` owns it. Don't delete it from your guard.

Add this field to `Mycelium` next to `allowance`:

```go
guards map[string][]requestGuard
```

Nil map reads work. Build any bindings before handling traffic and then treat the map and slices as immutable. The tests assign bindings on an idle fixture before sending anything. Don't insert a fake `today.md` restriction into `New()` or expose live registration. There will deliberately be **no default production bindings**.

Try writing the helper yourself first. If the syntax is getting in your way, this is one possible `guard.go`:

```go
package mycelium

import (
    "spored/internal/cparser"
    "spored/internal/utilities/error"
    "spored/internal/witness"
)

type guardInput struct {
    Requester  string
    Capability string
    Arg        func(string) (string, bool)
}

type requestGuard func(guardInput) bool

func (m *Mycelium) canDeliver(requester, capability, handle, raw string) bool {
    if !m.allowance.Can(requester, capability, raw) {
        return false
    }
    checks, bound := m.guards[capability]
    if !bound {
        return true
    }
    if len(checks) == 0 {
        witness.Error(error.NotPermitted, error.Mycelium, "empty guard binding")
        return false
    }
    pm, ok := cparser.ParseAndValidate(raw)
    if !ok {
        return false
    }
    if pm.Type != cparser.TypeRequest || pm.Handle != handle {
        witness.Error(error.Malformed, error.Mycelium, "invalid guarded request")
        return false
    }
    delete(pm.Args, "permission.token")
    in := guardInput{
        Requester: requester, Capability: capability,
        Arg: func(name string) (string, bool) {
            v, found := pm.Args[name]
            return v, found
        },
    }
    for _, check := range checks {
        if check == nil {
            witness.Error(error.NotPermitted, error.Mycelium, "missing guard")
            return false
        }
        if !check(in) {
            return false
        }
    }
    return true
}
```

### Why these choices

- **The router supplies identity.** `Requester` is `caller` even for a delegated request. A `node=` argument is not an identity. `Capability` is the resolved name, not `pm.Command`, which could be `read`.
- **One inspection, no mutation.** `ParseAndValidate` makes a new Go map; deletion hides the token in this view only. The accessor prevents one check changing the next check's input. No `Stringify`, `strings.Fields`, or rebuilding wire text. Flags are not args; this first interface deliberately omits flags.
- **Trusted, local functions only.** A predicate must be cheap, deterministic and nonblocking. It gets no handle control, dispatch callback, or live `Allowance` object. This API isn't isolation from hostile Go code. For a separate node, project just the inputs it needs rather than exposing this whole view.
- **No magic allow-on-error.** No binding is different from a broken binding. A guard whose own input is missing decides explicitly; `todayOnly` denies. Guard details and user arguments don't belong in the public error.

### The two substitutions

In `OnMessage`, replace only the condition:

```diff
- if !m.allowance.Can(requester, fqName, raw) {
+ if !m.canDeliver(requester, fqName, handle, raw) {
```

In `OnSynchronizedRequest`:

```diff
- if !m.allowance.Can(requester, fqCmd, raw) {
+ if !m.canDeliver(requester, fqCmd, handle, raw) {
```

**Replace, don't append.** A second call to `Can` can consume a one-use token twice or prompt twice. Keep `command` for the existing error shape, `actor` for the failure destination and `origin` for the original cast. Don't merge the two dispatch paths to remove five duplicate lines.

While typing, notice that a helper could return a response object instead of `bool`. For now, resist the temptation. Only the call site knows whether to notify a response subscriber or set a synchronous context's result. The helper owns **one decision**, not the reply, handle, timeout or endpoint. That separation is what keeps this a small change.

There is a deliberate limitation: `false` collapses a negative decision, invalid input and a broken binding into one public refusal. That's fine for preserving the current caller contract. If you need diagnostics, capture a private category at the decision point rather than letting a third-party policy node dictate `what=`. Don't make logs the only way the caller learns it failed.

```bash
gofmt -w internal/mycelium/guard.go internal/mycelium/ai_guard_test.go
go test -count=1 ./internal/mycelium -run '^TestGuard' -v
go test -count=1 ./internal/permission ./internal/mycelium
```

## 3. Prove the ordering (120–180 minutes)

Do the first two checks even if the cabin lights go off. The endpoint fixture's system trust is why the direct test exercises a veto **after** ordinary permission succeeds. Now take that trust away.

- [ ] **Base denial:** add the test below. Verify denial, zero guard calls and zero provider calls.
- [ ] **No binding:** with only `source.read` guarded, `write ~w` still reaches `target.write`. Existing tests also exercise the nil-map path.
- [ ] **First denial wins:** attach three functions to `source.read`. Record `A` (true), `B` (false), `C` (true). Expect `AB`, not `ABC`, no delivery. Use a slice for execution order, not map iteration.
- [ ] **Optional:** missing `path` fails `todayOnly`; the literal `path="today.md"` passes. A quoted value like `path="other | today.md"` stays a single argument and is denied.

Add these imports to the **same** test file:

```go
manifest_event "spored/internal/event/manifest"
sync_event "spored/internal/event/sync"
"spored/internal/manifest"
```

```go
func TestGuardAfterPermission(t *testing.T) {
    m, ep := setupPipeTest(t, guardOK)
    m.allowance.OnManifestWithdrawal(manifest_event.New(&manifest.Manifest{
        ID: "caller", Trust: manifest.System,
    }))
    seen := 0
    m.guards = map[string][]requestGuard{"source.read": {
        func(in guardInput) bool { seen++; return true },
    }}
    req := sync_event.Request(`read path="today.md" ~h2`, "SPORE.pipe:caller")
    m.OnSynchronizedRequest(req)
    res := req.Response()
    if res == nil || !strings.Contains(res.Message(), "NotPermitted.Mycelium") ||
        res.Destination() != "SPORE.pipe" || seen != 0 {
        t.Fatalf("response=%v guard calls=%d", res, seen)
    }
    select {
    case call := <-ep.calls:
        t.Fatalf("base denial reached %s", call.Command())
    default:
    }
}
```

**This test alone doesn't prove the synchronized route runs guards.** It passes even if you forgot the second substitution. The next test does prove that.

### Three-hour landing point

- [ ] I can show a red-to-green direct request test.
- [ ] The same handle worked after a veto.
- [ ] Existing permissions remain authoritative. I didn't change grants or prompt behavior.
- [ ] Both call sites use the shared helper. No change to requests with no matching binding.
- [ ] My scratch note says: “Local, static, request-only. No production policy enabled. Next: guarded pipe stage.”

Stop here if needed. That is a useful piece of work, even if the node story stays on paper.

## 4. The best test on the plane (hour 3–4)

Make a pipe that **never mentions the sensitive argument in the caller's text**.

```text
caller -> hub      read ~outer | write | finish
hub -> source      read ~stage1                         cast=SPORE.pipe:caller
source -> hub      ~stage1:source.read path="private.md" ok
hub prepares       write path="private.md" ~stage2      cast=SPORE.pipe:caller
guard sees         requester=caller capability=target.write path=private.md
guard -> hub       no
hub -> caller      ~outer:write error code=NotPermitted.Mycelium ...
target             neither write nor finish ran
```

The stage handles here are schematic. The real ones are generated and should never be hardcoded in the test. `target.write` declares `path` as an input in `setupPipeTest`, so `pipeForward` will carry it. The fact that stage one already ran is important: **a veto stops delivery; it is not rollback**.

Append to `ai_guard_test.go`, no new imports:

```go
func TestGuardSeesInheritedPath(t *testing.T) {
    m, ep := setupPipeTest(t, func(c message_event.IRequestContext) string {
        if c.Command() == "source.read" {
            return fmt.Sprintf(`~%s:source.read path="private.md" ok`, c.Handle())
        }
        return guardOK(c)
    })
    var seen []string
    m.guards = map[string][]requestGuard{"target.write": {
        func(in guardInput) bool {
            path, _ := in.Arg("path")
            seen = append(seen, in.Requester+":"+in.Capability+":"+path)
            return todayOnly(in)
        },
    }}
    m.OnMessage(message_event.Raw("read ~outer | write | finish", "caller"))
    res := pipeResult(t, ep)
    if res.Handle() != "outer" || res.Destination() != "caller" ||
        !strings.Contains(res.Message(), "NotPermitted.Mycelium") {
        t.Fatalf("wrong outer reply: %s to %s", res.Message(), res.Destination())
    }
    if len(seen) != 1 || seen[0] != "caller:target.write:private.md" {
        t.Fatalf("guard saw %v", seen)
    }
    if first := pipeCall(t, ep); first.Command() != "source.read" {
        t.Fatalf("wrong first stage: %s", first.Command())
    }
    select {
    case call := <-ep.calls:
        t.Fatalf("unexpected later call: %s", call.Command())
    default:
    }
}
```

```bash
go test -count=1 ./internal/mycelium -run '^TestGuardSeesInheritedPath$' -v -timeout 30s
```

**Why wait for `pipeResult` first:** `startPipe` uses a goroutine. The arrival of the outer result tells you the chain has finished. Looking at the channel immediately after `OnMessage` would let a broken implementation pass because nothing has run yet. Don't add sleeps.

### A paper debugger for the pipe

Draw three boxes on a napkin. Label them `outer`, `stage 1`, `stage 2`. Inside each, write down the owner of the handle and whether someone is waiting for it. The labels below describe the important stable points in this example, not every transient map operation.

| Time | Outer handle | Stage handle | What to expect |
|---|---|---|---|
| After `startPipe` reserves `outer` | Mapped for the pipe, empty responder | None | Nobody can reply as if they owned an ordinary capability called `outer`. |
| `runPipe` submits `read` | Still reserved | Stage 1 maps to `source`; waiter registered | Stage 1's actor is `SPORE.pipe` and requester is `caller`. |
| Source completes | Still reserved | Stage 1 consumed, response delivered to waiter | The user does **not** receive an intermediate final reply. |
| `pipeForward` examines source output | Still reserved | Stage 2 not mapped yet | `path` survives because the destination declares it; `ok` does not. |
| Write guard vetoes | Still reserved until `runPipe` sends | Stage 2 has generated text but **no mapping or waiter** | `ctx.Respond` gets the error immediately. |
| `runPipe` returns the error | Outer mapping removed | No live stage | The reply handle is `outer`; the failed subject is the write stage. |

An easy detail to miss: constructing a string containing `~stage2` is **not** registering the handle. That is why you can reject the fully built second stage without touching either handle map. If you see code in the local guard deleting `outer`, you're taking responsibility away from the pipe.

The first-stage input in this exercise is deliberately empty. If you ask “where did `path` come from?”, start at the fake provider's output, then follow `retrieveInputs` → `pipeForward` → `requestFields` → `RequestWithTimeout`. Looking at the outer string again won't help.

Try two small exercises to see where the design pays off:

1. Add a green twin: return `today.md`, expect exactly `source.read`, `target.write`, `target.finish` in order, final `ok` on `outer`. The last stage uses `caller`, not `SPORE.pipe:caller`.
2. Change only the binding to `source.read`. If it requires an input path the first request has none. It should be denied **before** source executes. The guard doesn't see future output. This is why request and response guards are different features.

If pressed for time, prefer this test over a registration API or a more elaborate predicate language.

## 5. Make the boundaries explicit (hour 4–5)

### A. Check delegated identity with permission already granted

The earlier base-denial test used a delegated cast but never entered the guard. Exercise a real veto with a non-system caller and a grant. No extra imports:

```go
func TestGuardChecksCallerRepliesToActor(t *testing.T) {
    m, ep := setupPipeTest(t, guardOK)
    m.allowance.OnManifestWithdrawal(manifest_event.New(&manifest.Manifest{
        ID: "caller", Trust: manifest.System,
    }))
    setupPermissionGrant(t, m)
    grantPermission(t, m, "source.read")
    var requester string
    m.guards = map[string][]requestGuard{"source.read": {
        func(in guardInput) bool { requester = in.Requester; return false },
    }}
    req := sync_event.Request("read ~d", "actor:caller")
    m.OnSynchronizedRequest(req)
    res := req.Response()
    if requester != "caller" || res == nil || res.Destination() != "actor" ||
        res.Handle() != "d" || !strings.Contains(res.Message(), "NotPermitted.Mycelium") {
        t.Fatalf("requester=%q response=%v", requester, res)
    }
    select {
    case call := <-ep.calls:
        t.Fatalf("guarded request reached %s", call.Command())
    default:
    }
}
```

`setupPermissionGrant` and `grantPermission` come from `ai_permission_routing_test.go`. They operate on test state, not your installed hub's grant file. `req.Response()` is the result here. Don't wait on `ep.responses` for a synchronized denial.

### B. Pick one extra boundary, not all of them

| Pick if curious about… | Try | Existing example |
|---|---|---|
| One-use permits | Extend a **new copy of the fixture setup** for the direct permission-request case. Get an issued test permit, submit a guarded read that vetoes it, try another read with the same permit. Guard sees only the first call. Never log the permit. | `internal/mycelium/ai_permission_routing_test.go` → `TestPermissionRequestWorksAcrossRoutes`; `internal/permission/ai_can_test.go` |
| Raw aliases | Bind to `dev.sporeos.foundry.alias` (the raw address, not `.run`). Inspect `Arg("raw")` after shaping. A literal pipe or `request.permission` inside that string is data. | `internal/mycelium/ai_raw_routing_test.go` → `setupRawTest`, `TestRawRequestShapesBodyAndUsesNormalRouting` |
| I/O | Bind to the resolved `caller.io.confirm` in the I/O fixture, not `io.confirm`. Verify a matching denial reaches the correct actor. Keep this out of real confirmation paths for now. | `internal/mycelium/ai_io_routing_test.go` → `TestSynchronizedIOUsesOriginalRequester` |
| Attachment order | Register local checks A/B/C. B vetoes. C must not run even if it would approve. An unrelated exact capability still flows. | Local `TestGuardDirect`; `internal/mycelium/commandMap.go` |
| No accidental rewrite | Inspect a quoted `path`, including spaces and a literal pipe. Let it through. Compare the target's actual input text to the expected original. | `internal/mycelium/ai_pipe_test.go` → `TestPipeForwardsMatchingFieldsAndPreservesWireValues` |

For the permit exercise, the real confirmation path needs permission to call the permission API **and** the shell confirmation endpoint. Don't relax those to make a fixture pass. Copy the test's grants and fake confirmation handler. A guard targeting that helper can block the prompt itself, so restrict your binding to the actual operation.

### C. Checkpoint

```bash
gofmt -w internal/mycelium/guard.go internal/mycelium/ai_guard_test.go
go test -count=1 ./internal/mycelium -run '^TestGuard' -v
go test -count=1 ./internal/permission ./internal/mycelium
git --no-pager diff --check
git --no-pager status --short
```

If you have battery, `go test -race -count=1 ./internal/mycelium -run '^TestGuard'` is useful, especially after adding a provider or shared probe. The first race build can be expensive. Keep it optional.

**Five hours is a very good stopping point.** You now have evidence for the desired attachment position, not just a sketch of grammar. The test-only map is still not a user-facing feature. If a guard must be installed at runtime, that needs a separate trusted configuration design.

## 6. Optional: make the guard feel like a Spore node (hour 5–7)

Only do this if the pipe test is green. This is a **test experiment**, not a recommendation to put a blocking callback in the live listener.

### The design question

Can a guard use an ordinary capability call, no new `guard` verb? The v0d3 sketch suggests yes. Separate the two successful outcomes:

```text
~g1:policy.check_read allowed=true ok    # the check ran, allow original
~g1:policy.check_read allowed=false ok   # the check ran, veto original
```

`ok` describes the **check**. Only an explicit `allowed=true` can admit the **original**. A guard that crashed, timed out, cancelled, sent the wrong response, or omitted `allowed` must not accidentally grant. The original caller gets exactly one ordinary response, never the check's reply.

Think of two independent conversations:

```text
outer   caller --> hub                 read path="today.md" ~original
inner               hub --> policy     policy.check_read path="today.md" ~g1
inner               hub <-- policy     ~g1:policy.check_read allowed=true ok
outer               hub --> source     read path="today.md" ~original
outer   caller <-- hub <-- source      ~original:source.read ... ok
```

For a denial, delete the two `source` lines and return the hub's regular denial on `original`. Never let a policy node select a replacement destination, rewrite arguments, supply a new requester, or reply under the caller's handle. Those are different powers.

### A. Use the existing fixture as a second node

`setupPipeTest` already has independent logical providers `source` and `target`. Use `target.finish` **only as a stand-in for `policy.check_read`**. That lets you run an entire second request through the router without extra manifests or sockets. Bind the guard only to `source.read`; the secondary `target.finish` request gets normal permission checking and has no guard of its own.

Look at `internal/mycelium/util_hint.go` → `providerHint` for the correlation checks and `internal/mycelium/ai_dynamic_hint_test.go` for testing an independent provider. **Don't copy its fallback behavior:** missing suggestions are fine; a required policy decision cannot default to yes. The hint hook is a special internal route, not a general permission model.

Add the following imports to `ai_guard_test.go` only if doing this section:

```go
"crypto/rand"
"time"
"spored/internal/cparser"
"spored/internal/utilities/out"
```

First write a tiny verdict decoder. This prototype accepts an intentionally narrow response, from a known fixture, with one result field. It is **not** a complete production wire validator.

```go
func fixtureVerdict(res message_event.IResponseContext, h string) bool {
    if res == nil || res.Origin() != "target" || res.Handle() != h {
        return false
    }
    p, ok := cparser.ParseAndValidate(res.Message())
    return ok && p.Type == cparser.TypeResponse &&
        p.Handle == h && p.Command == "target.finish" &&
        len(p.Flags) == 1 && p.Flags[0] == "ok" &&
        len(p.Args) == 1 && p.Args["allowed"] == "true"
}
```

Now try the whole interaction. This fixture returns replies synchronously in memory; the timed request allows the hub to wait for a bounded period if the test endpoint unexpectedly fails to reply.

```go
func TestGuardPolicyRoundTrip(t *testing.T) {
    for _, tc := range []struct {
        decision string
        wantOK   bool
    }{
        {"allowed=true ok", true},
        {"allowed=false ok", false},
        {"ok", false},
        {"allowed=true ok cancelled", false},
        {`error code=Generic.Policy what="unavailable"`, false},
    } {
        t.Run(tc.decision, func(t *testing.T) {
            m, ep := setupPipeTest(t, func(c message_event.IRequestContext) string {
                if c.Command() == "target.finish" {
                    return fmt.Sprintf("~%s:target.finish %s", c.Handle(), tc.decision)
                }
                return guardOK(c)
            })
            m.guards = map[string][]requestGuard{"source.read": {
                func(in guardInput) bool {
                    path, ok := in.Arg("path")
                    if !ok {
                        return false
                    }
                    h := "guard_" + rand.Text()
                    msg := "target.finish " + out.Pair("path", path).String() + " ~" + h
                    limit := time.Second
                    req := sync_event.RequestWithTimeout(msg, "fixture:"+in.Requester, &limit)
                    m.OnSynchronizedRequest(req)
                    return fixtureVerdict(req.Response(), h)
                },
            }}

            m.OnMessage(message_event.Raw(`read path="two words.md" ~outer`, "caller"))
            res := pipeResult(t, ep)
            check := pipeCall(t, ep)
            parsed, ok := cparser.ParseAndValidate(check.Message())
            if !ok || check.Command() != "target.finish" || check.Handle() == "outer" ||
                check.Origin() != "caller" || parsed.Args["path"] != "two words.md" {
                t.Fatal("missing or malformed policy check")
            }
            if res.Handle() != "outer" || res.Destination() != "caller" {
                t.Fatal("wrong outer correlation")
            }
            if tc.wantOK {
                if !strings.Contains(res.Message(), " ok") {
                    t.Fatalf("wanted success: %s", res.Message())
                }
                if c := pipeCall(t, ep); c.Command() != "source.read" || c.Handle() != "outer" {
                    t.Fatal("wrong original delivery")
                }
            } else if !strings.Contains(res.Message(), "NotPermitted.Mycelium") {
                t.Fatalf("wanted denial: %s", res.Message())
            }
            select {
            case extra := <-ep.calls:
                t.Fatalf("extra delivery: %s", extra.Command())
            default:
            }
        })
    }
}
```

```bash
go test -count=1 ./internal/mycelium -run '^TestGuardPolicyRoundTrip$' -v -timeout 30s
```

This experiment uses the fixture's trusted `caller` to authorize the secondary request. `fixture:` is a test actor, **not** a new privileged identity. It proves correlation, minimal argument projection and verdict handling. It doesn't decide who should be authorized to invoke a real policy service. If a production check requires special rights, decide that explicitly rather than switching the caller to the hub.

Two worthwhile extensions if you fly through it:

- [ ] Have the fake policy return `""` to simulate silence, not an `error` line. Wait for the positive timeout, verify veto, then verify `!m.pending.Has(check.Handle())` and that the internal handle is no longer present via `m.handles.getRequester`. Use the same test shape; never `Sleep` to synchronize. A zero or negative **duration passed directly to `WaitForTimeout`** means wait indefinitely, not fail immediately.
- [ ] Return the expected handle from `target` but put `target.write` in the reply subject. The transport may accept a reply from the expected owner; the verdict decoder must still reject the wrong capability.

### B. Why not ship that callback unchanged

Read these pieces in order if the above felt suspiciously easy:

1. `internal/node/node.go` → `listen`: reads a line and dispatches `Message.Notify` before the next read.
2. `internal/event/simple.go` → `Notify`: copies the subscriber list, then calls subscribers inline.
3. `internal/mycelium/mycelium.go` → `awaitRequest`: registers a waiter, notifies the request, then waits. A timed context can move dispatch into a goroutine, **not the entire caller's wait**.
4. `internal/utilities/await/await.go` → `WaitForTimeout`: the timeout covers the wait, not every earlier step in route resolution or permission prompting.

If the requester is also the policy node, the router can sit waiting for an answer on the very connection whose read loop it is occupying. Even with different nodes, a dependency back to the requester can produce the same stall. The in-memory fake replies reentrantly, hiding this problem.

**Write a production design note, not a rushed concurrency patch.** Use these states:

```text
permission passed -> reserve original as pending-policy
                  -> launch bounded independent check
                  -> deny/timeout/disconnect: complete original once, release
                  -> approve: transfer reservation to expected responder once
                  -> ordinary target reply/timeout cleanup
```

This is a later design, not the local helper's implementation. A remote wait creates a gap that a local predicate doesn't: an approved route may change or the caller may leave while the decision is outstanding. Decide how to reserve and transfer a handle atomically before adding a goroutine. Don't delete and reinsert it, allow an early provider reply, or let retries consume permission twice. Synchronized callers still need one `ctx.Respond` result that the invoking code can actually wait for.

Other decisions to record, not solve tonight:

- **Authority to attach:** a provider offering a check is not the same thing as the owner opting a route into it. Prefer a trusted hub-owned binding initially. An arbitrary manifest must not elect itself to inspect other nodes' inputs. No silently unguarded interval when the policy provider disappears.
- **Ordering:** an ordered list per exact capability is enough for now. If later adding request transforms, make final authorization apply to the actual destination and argument values delivered. A checked path cannot be changed after approval.
- **Cycles:** reject self-attachment and indirect loops such as A checking B checking A. Start with leaf checks and a bounded deadline. Don't use a caller-supplied `skipGuard` flag, and don't let a lock span dispatch or a remote wait.
- **Privacy:** project only explicitly approved fields, e.g. `path`. Never forward the original raw request, tokens, arbitrary flags or prior-stage payload wholesale. Even a path can be sensitive. Log a decision category, not the request body. `ParsedMessage.Args` is a map; don't assume it preserves duplicate occurrences for wire validation.
- **Other hooks:** broadcasts have fan-out and no reply. Subscription and delivery are different decisions. A response veto can't reverse a write, and a streamed response may already have leaked chunks by completion. Those need different contracts. Don't sweep them into this request helper.

---

## A. Follow one message all the way through

**Goal:** be able to stop at a breakpoint, look at six locals, and tell whether you're before or after the decision. This section works even with no debugger installed. Open a split view: router left, test right. Use the following input all the way through:

```text
read path="two words.md" ~r1
```

Assume the fixture caller has permission and `source` owns `read`. In this example the policy permits only `today.md`.

### A1. What the hub knows at each point

| Stop in `internal/mycelium/mycelium.go` | Value | Important distinction |
|---|---|---|
| `raw := ctx.Message()` | `read path="two words.md" ~r1` | Wire text has quotes. No `cast=` yet. |
| `origin := ctx.Origin()` | `caller` | The identity comes from the transport context. |
| `m.raw.IsRaw(raw)` | false in this fixture | A raw-role request has a different shaping step. |
| `splitPipe(raw)` | One stage | A `\|` inside a quoted value would still be data. |
| `deconstructOrigin(origin)` | `caller`, `caller`, `caller` | Three variables happen to equal each other in this case. Don't conflate their meanings. |
| `extractHandleFromRequest` | `r1` | No leading tilde in Go. |
| `extractCommandFromRequest` | `read` | This is the user's spelling. |
| `retrieveNodeAndFqName` | `source`, `source.read`, true | Owner and canonical capability are separate facts. |
| `canDeliver` entry | `caller`, `source.read`, `r1`, original wire | The binding key and first word of `raw` can differ. |
| `in.Arg("path")` | `two words.md`, true | Semantic value, not a quoted wire fragment. |
| On rejection | `ResponseError(..., "r1", "read", "caller")` | Denial uses the caller's spelling in this direct example. |
| On acceptance instead | `message_event.Request(raw, origin, "source.read", "source", "r1")` | Dispatch is keyed on the canonical command, even if the wire still starts with `read`. |

**Repeat mentally with `actor:caller`.** The first string returned by `deconstructOrigin` is the full `actor:caller` cast. `requester` is `caller`; `actor` is `actor`. The guard evaluates `caller`. A direct denial goes to `actor`. The request's `Cast()` remains `actor:caller`. These are three jobs: who originated the operation, who is carrying it out on their behalf, and where the reply goes.

### A2. The three notifications people tend to mix up

Open `internal/event/dispatcher.go` and search for `Message: Simple`, `Request: Complex` and `Response: Complex`.

| Event | Meaning | Who sees it? |
|---|---|---|
| `Message.Notify(Raw(...))` | A line arrived; classify it. This includes replies. | Raw message subscribers, including Mycelium. |
| `Request.Notify(request)` | The router has decided to deliver an operation. | Registered handlers whose `Api()` contains `ctx.Command()`. |
| `Response.Notify(response)` | A result should go to a particular destination. | Registered handlers whose `Ids()` contains `ctx.Destination()`. |
| `SynchronizedRequest.Notify(req)` | A caller in the hub wants a response returned through a context. | Synchronized handlers. After notification the invoker looks at `req.Response()`. |

Why not subscribe a guard to `Request`? Look at `internal/event/complex.go` → `Notify`. It copies the matching subscriber slice, releases the lock and calls each matching subscriber. There is no veto result from `OnRequest`. An observer cannot retract a delivery that already happened, nor prevent the next subscriber being called. Guards therefore belong in the decision *before* request publication. The same distinction will matter for transforms.

### A3. Direct response versus a synchronized return

```text
Direct request, denied:
  OnMessage -> ResponseError -> Response.Notify -> caller writer

Direct request, allowed:
  OnMessage -> mapHandle -> Request.Notify -> provider writer
  [later] provider line -> OnMessage -> checkHandle -> consumeHandle
                       -> Response.Notify -> caller writer

Synchronized request, denied:
  OnSynchronizedRequest -> ctx.Respond(error) -> invoker reads ctx.Response()

Synchronized request, allowed:
  OnSynchronizedRequest -> mapHandle -> awaitRequest
                        -> pending.Await BEFORE Request.Notify
  [provider reply] OnMessage -> consumeHandle -> pending.Receive
  [wait returns] ctx.Respond(result) -> invoker reads ctx.Response()
```

The fast test endpoint can reply **inside** the original `Request.Notify` call. Registering the waiter first is what makes such an immediate answer work. Moving the guard to the other side of `pending.Await` introduces a lifetime it now has to clean up. You don't need that lifetime for a local check.

### A4. What not to expect in a test

`internal/node/request_node/request_node.go` appends `cast=` at the writer boundary. `internal/node/response_node/response_node.go` appends `capture=` at the other writer boundary. The plain `pipeTestEndpoint` consumes contexts one step earlier. A missing `capture=` there is not evidence the router forgot the author of the reply. Inspect `res.Origin()` or do lab C.

A real lazy-launched provider may need to start before it can accept the request. The request handler owns that behavior. A veto before request publication also avoids **starting a process for a denied operation**. Don't move the check to the provider writer simply because it is easier to find the final text there.

### A5. A six-breakpoint debugging recipe

Set breakpoints by the indicated statements rather than recording numbers that move as you type:

1. `node, fqName, ok := ...` or the synchronized `fqCmd` equivalent. Step once. Do you have the expected owner?
2. `if !m.allowance.Can(...)` in the helper. Step over; never re-evaluate this function in a debugger watch expression. It has effects.
3. `checks, bound := m.guards[capability]`. Inspect `bound` and `len(checks)`. Seeing zero doesn't distinguish missing from present-but-empty.
4. `if !check(in)` inside the loop. Inspect only the fixture values. Did you get `today.md` or a string including quotation marks?
5. `m.handles.mapHandle` for this request. It must not run after a veto. During a prompt you may hit it for *other* requests; compare handle and capability.
6. `pipeTestEndpoint.OnRequest`. If `source.read` arrives after denial, the current helper is not actually gating delivery. If only the check capability arrives in lab 6, that's expected.

For debugging by terminal rather than breakpoints:

```bash
go test -count=1 -run '^TestGuardDirect$' -v -timeout 15s ./internal/mycelium
go test -count=1 -run '^TestGuardSeesInheritedPath$' -v -timeout 15s ./internal/mycelium
```

`witness.Incoming` is earlier than the authorization decision. Seeing a line there proves arrival, not delivery. In these tests the target call channel (or the writer in lab C) is the evidence of delivery. Prefer a `t.Logf` recording an artificial test case label and a check count to printing whole messages, permission values or personal filenames.

## B. Build the helper in four passes

This is an alternate way to implement section 2 if you'd rather discover it incrementally. It ends at **the same helper**, not a second one.

### Pass 1: extract without changing behavior

Write the `canDeliver` signature with those four strings. Its only line at first is `return m.allowance.Can(requester, capability, raw)`. Change the two call sites. The unused `handle` parameter is fine in Go. Don't add `guard.go` imports you don't yet use.

Run the existing route tests only. `TestGuardDirect` should still fail if you've added it. You're proving the extraction is behavior-neutral, not trying to hide the failing new test.

```bash
go test -count=1 -run 'Test(PipeChecksEachStage|SynchronizedRequestChecksOriginalCaller|PermissionRequestWorksAcrossRoutes)$' ./internal/mycelium
```

### Pass 2: learn what a binding means

Add the field and the declarations. Separate the `Can` call from lookup. Finish with three cases:

1. Base authorization denied → `false`.
2. No map entry for the resolved capability → `true`.
3. Any matching binding → temporarily `false` until it is actually evaluated.

Run `TestGuardDirect`. It should now get past the first half and fail because `today.md` is also denied. If both calls succeed, the binding key is wrong or the helper isn't used. If both fail and `in.Arg` hasn't run, that is the expected middle state. Don't leave this temporary branch as the implementation.

### Pass 3: build a read-only view

Add the parse and type/handle checks. Use the canonical capability from the router and the extracted values from the parser. `Arg` is a closure over a map private to this one inspection. Practically, `v, ok := in.Arg("path")` is how you tell `path=""` from an absent `path`. A rule may choose to reject both, but the API shouldn't collapse them.

Keep two representations separate:

```text
inspection:   parsed values, suitable for comparison; no direct token argument
delivery:     router's existing wire text and existing cleanup rules
```

Deleting an entry from `pm.Args` changes only this guard view. It does **not** rewrite the original text, redact nested payloads or make the wire safe to forward to another node. Conversely, don't pass the parsed map through `Stringify` to get the original request back. Quoting, order, arrays, escaped newlines and flags are protocol details you didn't volunteer to redesign.

### Pass 4: run a conjunction, not a vote

Insert the ordered loop and explicit errors from section 2. An allow means “continue to the next required condition,” not “skip the remaining conditions.” This is a useful small test to add to `ai_guard_test.go` with the imports from sections 1 and 3:

```go
func TestGuardBindingSemantics(t *testing.T) {
    for _, tc := range []struct {
        name, wantTrace string
        wantDelivery bool
    }{
        {"unbound", "", true},
        {"empty", "", false},
        {"nil-check", "A", false},
        {"veto", "AB", false},
        {"all", "ABC", true},
    } {
        t.Run(tc.name, func(t *testing.T) {
            m, ep := setupPipeTest(t, guardOK)
            trace := ""
            record := func(label string, answer bool) requestGuard {
                return func(in guardInput) bool {
                    trace += label
                    return answer
                }
            }
            a, b, c := record("A", true), record("B", tc.name != "veto"), record("C", true)
            m.guards = map[string][]requestGuard{}
            switch tc.name {
            case "unbound":
                m.guards["target.write"] = []requestGuard{record("X", false)}
            case "empty":
                m.guards["source.read"] = []requestGuard{}
            case "nil-check":
                m.guards["source.read"] = []requestGuard{a, nil, c}
            default:
                m.guards["source.read"] = []requestGuard{a, b, c}
            }
            req := sync_event.Request("read ~order", "caller")
            m.OnSynchronizedRequest(req)
            res := req.Response()
            if res == nil || trace != tc.wantTrace {
                t.Fatalf("trace=%q, want %q; result=%v", trace, tc.wantTrace, res)
            }
            if tc.wantDelivery {
                if !strings.Contains(res.Message(), " ok") ||
                    pipeCall(t, ep).Command() != "source.read" {
                    t.Fatal("expected one successful read")
                }
            } else if !strings.Contains(res.Message(), "NotPermitted.Mycelium") {
                t.Fatalf("wrong rejection: %s", res.Message())
            }
            select {
            case extra := <-ep.calls:
                t.Fatalf("unexpected delivery: %s", extra.Command())
            default:
            }
        })
    }
}
```

Here `trace` belongs to a single serialized test case. Don't lift a mutable counter or string into a production closure shared by different nodes. Immutable bindings don't make values captured by the functions automatically thread-safe.

### What the tests distinguish

| A tempting implementation | Test that should catch it | Observable difference |
|---|---|---|
| Look up `pm.Command` instead of the canonical capability | Direct test's first case | `read` reaches the provider despite the `source.read` rule. |
| Check only the ordinary request path | Inherited-path test | The middle pipe stage executes. |
| Run checks before ordinary permission | After-permission test | Same outward denial, but `seen` is nonzero. |
| Use the actor for policy | Delegation test | Guard sees the wrong identity or is never called. |
| Return as soon as one check says yes | Binding semantics, `veto` case | Trace is `A`, not `AB`. |
| Treat all zero-length results as unbound | Binding semantics, `empty` case | Broken policy silently allows delivery. |
| Send a denial and continue | Direct test or wire lab | Provider sees work; there may also be a second reply. |

This is how to decide if another test is useful: name a realistic wrong implementation that currently passes. If you can't name one, move on.

## C. Watch both ends of the wire without sockets

**Best optional exercise if you like seeing the system work.** It uses the hub's actual request and response node handlers, not just `pipeTestEndpoint`. Two tiny in-memory writers stand in for connected sockets. No service, daemon, client library changes or external programs. The test deliberately delays the successful provider reply so you can inspect a live handle.

Expected sequence:

```text
1. caller submits private.md     -> no provider bytes, caller gets hub denial
2. caller reuses the same handle -> one provider line ending in cast=caller
3. before provider answers       -> handle alive; caller has no new result
4. provider explicitly replies   -> one result ending in capture=source; handle gone
```

Put this complete optional file in `internal/mycelium/ai_guard_wire_test.go`. It reuses `todayOnly` from section 1. It deliberately uses **`newTestMycelium`, not `setupPipeTest`**. The latter would register a second handler for the same command and automatically reply, invalidating the pause in step 3.

```go
package mycelium

import (
    "testing"

    "spored/internal/cparser"
    "spored/internal/event"
    manifest_event "spored/internal/event/manifest"
    message_event "spored/internal/event/message"
    "spored/internal/manifest"
    "spored/internal/node/request_node"
    "spored/internal/node/response_node"
)

type guardWire struct { lines []string }

func (w *guardWire) WriteMessage(s string) { w.lines = append(w.lines, s) }

func TestGuardWireBoundary(t *testing.T) {
    event.Init()
    m := newTestMycelium(t)
    m.guards = map[string][]requestGuard{"source.read": {todayOnly}}
    m.Open()
    t.Cleanup(m.Close)

    caller := &manifest.Manifest{ID: "caller", Trust: manifest.System}
    source := &manifest.Manifest{ID: "source", Api: []manifest.Command{{Name: "read"}}}
    var toSource, toCaller guardWire
    send := request_node.New()
    send.Open(source)
    t.Cleanup(send.Close)
    send.Connect(&toSource)
    reply := response_node.New()
    reply.Open(caller)
    t.Cleanup(reply.Close)
    reply.Connect(&toCaller)
    for _, man := range []*manifest.Manifest{caller, source} {
        event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
    }
    line := func(from, text string) {
        event.Dispatch().Message.Notify(message_event.Raw(text, from))
    }

    line("caller", `read path="private.md" ~wire`)
    if len(toSource.lines) != 0 || len(toCaller.lines) != 1 {
        t.Fatalf("after denial: provider=%d caller=%d", len(toSource.lines), len(toCaller.lines))
    }
    denied, ok := cparser.ParseAndValidate(toCaller.lines[0])
    if !ok || denied.Handle != "wire" || denied.Args["code"] != "NotPermitted.Mycelium" ||
        denied.Args["capture"] != "dev.sporeos.SPORE" {
        t.Fatalf("denial wire: %q", toCaller.lines[0])
    }
    if _, live := m.handles.getRequester("wire"); live || m.pending.Has("wire") {
        t.Fatal("denied request retained state")
    }

    line("caller", `read path="today.md" ~wire`)
    if len(toSource.lines) != 1 || len(toCaller.lines) != 1 {
        t.Fatal("expected exactly one request and no early success")
    }
    sent, ok := cparser.ParseAndValidate(toSource.lines[0])
    if !ok || sent.Handle != "wire" || sent.Args["cast"] != "caller" ||
        sent.Args["path"] != "today.md" || !m.handles.checkHandle("wire", "source") {
        t.Fatalf("request wire: %q", toSource.lines[0])
    }
    line("source", `~wire:source.read result=done ok`)
    if len(toCaller.lines) != 2 || len(toSource.lines) != 1 {
        t.Fatal("expected only one more message, the provider reply")
    }
    result, ok := cparser.ParseAndValidate(toCaller.lines[1])
    if !ok || result.Handle != "wire" || result.Args["capture"] != "source" ||
        result.Args["result"] != "done" {
        t.Fatalf("success wire: %q", toCaller.lines[1])
    }
    if _, live := m.handles.getRequester("wire"); live {
        t.Fatal("completed request retained its handle")
    }
    t.Logf("denied: %s\nsent: %s\nreturned: %s",
        toCaller.lines[0], toSource.lines[0], toCaller.lines[1])
}
```

```bash
go test -count=1 ./internal/mycelium -run '^TestGuardWireBoundary$' -v
```

The slice writer is appropriate **only for these inline direct calls**. If you adapt this lab for a pipe, a spawned goroutine, or timed policy checks, use channels and explicit synchronization. Don't read a shared slice concurrently just because this version works.

The fixture doesn't test handshake, OS trust establishment, socket framing, or a real app receiving the result. It is precisely one layer deeper than the original handler probe. Compare the denial's `capture` to the allowed reply's `capture`: the author of the refusal is the hub, not the application that was never asked.

## D. Follow a real confirmation and a veto

This is the case that makes “guard is half done” a particularly good observation. The hub already knows how to ask a question on behalf of a caller, route it, wait, and resume the original operation. Reuse that understanding, but don't confuse granting a permit with a guard's verdict.

### D1. Read `Allowance.Can` as a sequence, not a set

The first matching branch wins. This table describes the current implementation, not every future trust/risk idea in the spec.

| Branch in `internal/permission/allowance.go` | Consequence for the new helper |
|---|---|
| Manifest says `protected` | The existing branch requires the hub identity. A guard cannot approve a denied protected request. |
| Manifest says `admin` | Existing confirmation via `hyphae.Confirm` comes first; failure ends the attempt. Don't make your test launch a real admin prompt. |
| Persistent grant present | Ordinary permission succeeds without spending an unnecessary temporary permit. The guard still runs. |
| Requester recognized as system | Ordinary permission succeeds for this branch, but the earlier protected/admin branches already had priority. The guard still runs. |
| No token and no `request.permission` flag | Deny without asking for permission or running the new guard. |
| No token and the flag is present | The permission system requests a permit, then re-enters its own authorization logic. |
| Explicit temporary permit | The permission layer checks it against this caller and capability and consumes a valid matching permit. Guards do not issue, validate or return it. |

### D2. Trace a yes that turns into a no

Start the test with only the two grants below. In particular, **do not grant `source.read`** and don't give this caller system trust.

```text
caller can call dev.sporeos.SPORE.permission.request
caller can call dev.sporeos.shell.io.confirm
```

Now trace `read path="private.md" request.permission ~p`:

1. The router resolves `source.read`. Its outer `canDeliver` calls `Allowance.Can`.
2. No standing grant. `Can` notices the flag. It releases its lock and calls `spore.RequestPermission`. Look in `internal/spore/static.go` for that function.
3. The helper constructs a **separate** synchronized request to `dev.sporeos.SPORE.permission.request` with a generated handle and actor/caller cast. This passes through the synchronized gate. The first grant matters here.
4. `Allowance.OnRequest` handles the permission API and asks `dev.sporeos.shell.io.confirm` on behalf of the original caller. This is another synchronized route. The second grant matters here. This path names the shell explicitly; it isn't a generic `io.confirm` lookup.
5. The fake shell replies `ok yes`. The permission handler creates a short-lived one-use grant and returns its response internally.
6. `Can` retries its **own** check with the returned permit and consumes it. The router is still in the original single call to `m.allowance.Can`. There was no second outer request.
7. `canDeliver` finally evaluates the `source.read` binding once. `private.md` is not accepted. No `source.read` request is sent. The user gets the ordinary denial on `p`.

The original flag and a permit aren't interchangeable. The flag asks the hub to go do work. The permit is the result of that work. The policy should need neither.

### D3. Run that flow without an actual prompt

Optional file: `internal/mycelium/ai_guard_prompt_test.go`. It uses `permissionFlowEndpoint`, `setupPermissionGrant` and `grantPermission` from the existing permission tests, plus `todayOnly` from this note. The shell is fake; the permission machinery is the real in-process implementation.

```go
package mycelium

import (
    "strings"
    "testing"

    "spored/internal/base"
    "spored/internal/event"
    manifest_event "spored/internal/event/manifest"
    message_event "spored/internal/event/message"
    sync_event "spored/internal/event/sync"
    "spored/internal/manifest"
)

func TestGuardAfterPrompt(t *testing.T) {
    event.Init()
    m := newTestMycelium(t)
    m.Open()
    t.Cleanup(m.Close)
    ep := &permissionFlowEndpoint{
        Base: base.New(), calls: make(chan message_event.IRequestContext, 8),
        responses: make(chan message_event.IResponseContext, 1),
    }
    event.Subscribe(ep)
    t.Cleanup(func() { event.Unsubscribe(ep) })
    for _, man := range []*manifest.Manifest{
        {ID: "source", Api: []manifest.Command{{Name: "read"}}},
        {ID: "dev.sporeos.shell", Roles: []string{"io"},
            Api: []manifest.Command{{Name: "io.confirm"}}},
        {ID: "dev.sporeos.SPORE", Trust: manifest.System,
            Api: []manifest.Command{{Name: "permission.request"}}},
    } {
        event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
    }
    setupPermissionGrant(t, m)
    grantPermission(t, m, "dev.sporeos.SPORE.permission.request")
    grantPermission(t, m, "dev.sporeos.shell.io.confirm")

    checked := 0
    m.guards = map[string][]requestGuard{"source.read": {
        func(in guardInput) bool {
            checked++
            return todayOnly(in)
        },
    }}
    for _, tc := range []struct {
        request, result string
        checks int
        calls []string
    }{
        {`read path="private.md" request.permission ~p`, "NotPermitted.Mycelium",
            1, []string{"dev.sporeos.shell.io.confirm"}},
        {`read path="today.md" ~q`, "NotPermitted.Mycelium", 1, nil},
        {`read path="today.md" request.permission ~r`, " ok",
            2, []string{"dev.sporeos.shell.io.confirm", "source.read"}},
    } {
        req := sync_event.Request(tc.request, "caller")
        m.OnSynchronizedRequest(req)
        res := req.Response()
        if res == nil || !strings.Contains(res.Message(), tc.result) || checked != tc.checks {
            t.Fatalf("request %q: want %s; checks=%d, want %d",
                tc.request, tc.result, checked, tc.checks)
        }
        for _, want := range tc.calls {
            select {
            case got := <-ep.calls:
                if got.Command() != want || got.Origin() != "caller" {
                    t.Fatalf("got %s from %s, want %s from caller",
                        got.Command(), got.Origin(), want)
                }
                if want == "source.read" && strings.Contains(got.Message(), "request.permission") {
                    t.Fatal("permission flag reached provider")
                }
            default:
                t.Fatalf("missing call to %s", want)
            }
        }
        select {
        case extra := <-ep.calls:
            t.Fatalf("unexpected call to %s", extra.Command())
        default:
        }
    }
}
```

```bash
go test -count=1 ./internal/mycelium -run '^TestGuardAfterPrompt$' -timeout 30s
go test -count=1 ./internal/permission -run '^TestCan'
```

Read the cases vertically. `p` proves a successful prompt can't override the guard. `q` proves that approving the previous prompt didn't create a permanent grant, and that a base rejection doesn't reach the guard. `r` proves that a legitimate caller with a new approval still works. The counters are cumulative. The test deliberately does **not** claim that `q` proves token consumption by itself; it did not present a token. The permission package's `TestCanConsumesOnlyMatchingToken` and `TestCanUnlocksDuringPermissionRequest` check the actual one-use behavior.

The endpoint's call list records the fake shell and the fake data provider. The permission API itself goes to `Allowance.OnRequest`, not to that endpoint; do not expect three entries. If you see zero prompts, distinguish “already granted” from “not authorized to ask” before changing any policy code.

## E. Feed a guard from a stream

This connects the guard project to your multiline/stream idea without implementing another feature. The first stage returns a **streamed field**. Does the second stage's request guard see the final field, a placeholder, the last chunk, or nothing?

Predict the answer before running this. The relevant sequence is:

```text
caller       read ~outer | write
source       ~stage1:source.read path=<<
source       ~stage1:path<< pri
source       ~stage1:path<< vate.md
source       ~stage1:path>>
source       ~stage1:source.read ok
hub          assembles a completed source response with path="private.md"
pipe         builds the write request
guard        inspects the completed path once
target       receives nothing
```

Open `internal/mycelium/streamMap.go` → `completeHandle`. The hub retains the opening response, installs completed field bodies into it, and adds the completion fields. The final line from the producer doesn't repeat the assembled value. Closing a field does **not** complete the request. Only the final response advances this pipe.

Append to the same `ai_guard_test.go` as the main exercises. It needs the original imports including `fmt` and `message_event`, not a second `package` declaration.

```go
func TestGuardAfterStreamAssembly(t *testing.T) {
    m, ep := setupPipeTest(t, func(c message_event.IRequestContext) string {
        if c.Command() == "source.read" {
            return "" // the test supplies the stream after it learns the stage handle
        }
        return guardOK(c)
    })
    var seen []string
    m.guards = map[string][]requestGuard{"target.write": {
        func(in guardInput) bool {
            path, _ := in.Arg("path")
            seen = append(seen, path)
            return todayOnly(in)
        },
    }}
    m.OnMessage(message_event.Raw("read ~outer | write", "caller"))
    first := pipeCall(t, ep)
    if first.Command() != "source.read" || first.Handle() == "outer" {
        t.Fatal("expected a separate first-stage request")
    }
    frame := func(tail string) {
        msg := fmt.Sprintf("~%s:%s", first.Handle(), tail)
        m.OnMessage(message_event.Raw(msg, "source"))
    }
    frame("source.read path=<<")
    frame("path<< pri")
    frame("path<< vate.md")
    frame("path>>")
    frame("source.read ok")
    res := pipeResult(t, ep)
    if len(seen) != 1 || seen[0] != "private.md" {
        t.Fatalf("expected exactly one assembled value, got %q", seen)
    }
    if res.Handle() != "outer" || !strings.Contains(res.Message(), "NotPermitted.Mycelium") {
        t.Fatalf("unexpected result: %s", res.Message())
    }
    select {
    case extra := <-ep.calls:
        t.Fatalf("unexpected delivery: %s", extra.Command())
    default:
    }
}
```

```bash
go test -count=1 -run '^TestGuardAfterStreamAssembly$' -timeout 30s -v ./internal/mycelium
```

**Why this is more than a fun example:**

- If the test asserted only denial, an absent field would also make `todayOnly` say no. Asserting the exact assembled value catches that false positive.
- If it checked only the value, the router might still forward the write after computing a veto. Checking `ep.calls` establishes the enforcement point.
- If the producer sent `path` again in the completion frame, you wouldn't know whether assembly mattered. Two chunks and a plain `ok` isolate that mechanism.
- The requester may already have seen stream events before the write guard runs. The test establishes **no delivery to the write provider**, not secrecy of the first response. Look at `TestDelegatedStreamAndResponseDestinations` for that distinction.

Try a green twin without adding a second whole test: change the chunks to `to` and `day.md`, expect `today.md`, `ok`, and one `target.write` delivery. In a second variant close no field and end with an ordinary `ok`. Review `TestInvalidStreamCompletionFailsRequest` before predicting whether the write guard will run. A malformed stream should fail upstream of that guard.

### A design consequence for future response guards

Suppose a policy is “don't show a particular value to the requester.” A guard on the final assembled response is too late if chunks already went to that requester. You have three different possible products:

| Contract | Earliest useful check | Price |
|---|---|---|
| May this requester receive a stream from this capability at all? | Before forwarding the opening frame | You know the metadata but not the eventual content. |
| May the next provider consume the completed field? | The next stage's request gate, as tested above | The first operation already happened. |
| May the requester see the field only after its entire contents pass policy? | Buffer privately before any delivery, decide, then release or discard | Requires explicit size bounds, cancellation, failure behavior and a different latency contract. |

The hard part isn't a new prefix. It is writing down **what has already been observed** when the guard says no. The same reasoning applies to a watch that may never finish: there may be no final aggregate to inspect.

## F. Design the attachment before the grammar

There are three separate statements that sound like “register a guard.” Treating them as one is where the design can get complicated.

1. **Offer:** a node declares it implements a capability such as `policy.check_read`. This says it knows how to answer a question.
2. **Bind:** an authorized owner says that a particular delivery must consult that capability. This is a policy change and grants the check provider visibility into certain inputs.
3. **Invoke:** for one actual message the hub resolves a binding, sends exactly what it needs, consumes a verdict and completes the original message.

An offer does not imply consent to bind. A binding does not imply the check provider is currently connected. A valid request to a check provider does not imply policy approval. You can work on each statement in isolation.

### F1. A concrete story rather than a generic plugin system

An editor, a notes reader, and a workspace policy node are installed. The user grants the editor the ability to read a note. Later the user decides the editor should only see notes from the active project. What should each party know?

| Party | Knows | Doesn't need |
|---|---|---|
| Editor | `notes.read`, its own arguments, its own request handle | The policy process ID, internal handles, the number of checks. |
| Hub | Resolved requester, actor, target owner, capability, selected rules, attachment revision | The actual algorithm for deciding which project is active. |
| Policy node | Only the explicitly selected project/note input and, if relevant, the authenticated requester | The whole note, the caller's permit, the original request handle, unrelated flags. |
| Notes provider | The same ordinary authorized request it would otherwise receive | A list of every check, intermediate decisions, or a reason to trust caller-supplied approval. |

The rule might use `project_id`, not a filename. The toy filename predicate was useful for the fixture, but a stable domain identifier can express intent better. Don't turn the router into a partial reimplementation of every filesystem or application.

### F2. Where to attach, and what a veto actually promises

Use this grid to decide which hooks merit separate contracts. It is a design inventory, not a list to implement.

| Position | Facts available | What a veto can still prevent | Open question |
|---|---|---|---|
| Request before delivery | Requester, canonical subject, effective input | Target execution via this route | This flight's contract. |
| Response before delivery | Provider, original request association, result | Delivery of this result, not the original side effect | How to complete the caller's pending request with an error? |
| Topic subscription | Resolved topic and proposed subscriber | Joining the subscriber set | Is it re-evaluated on reconnection or grant change? |
| Publication before fan-out | Publisher, topic, payload | Delivery to everyone | Is silence enough when publish has no reply? |
| Per-subscriber delivery | Publisher, topic, subscriber, payload | Delivery to that subscriber only | Should a slow check delay every other recipient? |
| Watch attach | Requester, provider, selection | Creation of a new relationship | Which policy changes invalidate already open watches? |
| Watch emit | Current provider, watch owner, event | One future event | Is a denied event dropped or does it terminate the watch? |
| Node-wide request policy | Resolved provider owner plus capability | Calls arriving at that node | Is matching by node ownership or a textual prefix? Prefer resolved ownership. |

For topics in this checkout, read `internal/mycelium/topics.go` → `OnRequest` and `topicSubscribe`. Routing a command called `dev.sporeos.SPORE.topic.subscribe` isn't the same as checking the resolved topic: a short topic string is resolved **inside** subscription handling. Publication follows another branch in `OnMessage`. A rule on the subscribe API doesn't automatically protect publication or each recipient. Keep that as a distinct design note.

### F3. Write the policy examples first

Here is an illustrative *hub policy document*, not syntax for a node manifest and not something the current loader recognizes:

```yaml
bindings:
  - id: editor-notes-workspace
    position: before_request_delivery
    target: com.example.notes.read
    checks:
      - capability: com.example.workspace.check_note
        pass: [project_id, note_id]
        include_requester: true
        timeout_ms: 500
      - capability: com.example.retention.check_read
        pass: [note_id]
        include_requester: false
        timeout_ms: 250
```

For this example only, define the rules precisely:

- Binding targets one canonical capability, **all callers**. The `id` beginning with “editor” does not filter the caller. If only the editor should be covered, explicitly add a requester selector and tests for a second caller. Never infer behavior from user-facing labels.
- The list order is execution order. Check two never sees any input if check one says no. Neither receives the other's result. The final verdict is an AND of required approvals.
- `pass` is an allowlist, not “everything except a handful of secrets.” Required selected inputs that are absent need a defined failure behavior. No string interpolation of user values into command names; use the existing output encoding helpers for values.
- `include_requester` is about disclosure, not principal selection. An internal delegated `cast` can itself reveal the caller. You cannot promise anonymity merely by omitting `requester=`. Decide transport identity and what the provider sees before offering that setting.
- `timeout_ms` values are examples; start measurements before assigning defaults. A single total deadline must also bound the chain, not just each hop.
- An unavailable **required** check means no target delivery. Removing a *binding* and losing a *provider* are not the same operation.

Now try to describe an actual policy you'd use in your own developer workflow. If you can express it with ordinary permissions alone, delete that example and pick a better one. A useful guard normally depends on something that changes between two calls with the same requester and capability.

### F4. Resolve conflicts deliberately

Example: an organization-level rule applies to every request to a provider, a project rule applies to `notes.read`, and a user adds an editor-specific check. Who wins?

For a first implementation, don't invent numeric priorities or “override allow.” Consider a fixed order of applicability: provider-wide checks, capability checks, then requester-specific checks. Within each bucket use a stable explicit list. The set of applicable conditions only grows. A narrow rule cannot undo a wider denial. **Order still matters** because it changes which providers see inputs, latency, and what gets logged.

Pick one answer to each before coding a real loader:

- Duplicate binding IDs: reject the new configuration rather than silently replacing an existing rule.
- Duplicate checks with different input projections: don't assume they are equivalent. Resolve or reject ambiguity rather than accidentally sending a request twice.
- Unknown target at startup: distinguish desired policy from currently available routes. A binding may be installed while its target is offline. When that target appears, policy must apply before its first eligible request.
- Unknown policy provider at startup: keep the binding required and unavailable; an administrator can see the reason. Do not downgrade to no binding.
- Provider update while a check is outstanding: do not accept a result from a different provider generation merely because its textual ID matches.
- Bad reload: keep the last known good set active. On a cold start with no valid policy, define which managed routes remain unavailable. A parse error should not silently produce an empty map.

### F5. How to grow out of the test map without overbuilding

**Stage 0, today:** `map[canonicalCapability][]requestGuard`. Built once, read many times, no runtime writes. Ideal for proving semantics. Avoid the temptation to allocate it in every new hub just to put a toy rule in it.

**Stage 1, if local checks become real:** give the binding an ID and pass a validated, immutable set into the hub's construction path. Look at `internal/mycelium/mycelium.go` → `New`, `Open`, `Load`. Check which configuration calls are needed for bootstrapping before binding to internal state or control-plane commands. Avoid an implicit dependency in which loading policy requires asking a policy that hasn't loaded.

**Stage 2, only if reload is required:** parse and validate a new snapshot separately. Swap it as a unit. Readers take a reference and release the registry lock before invoking a check. Copy slices as well as the map if anything will be mutated. A shallow map copy alone still shares slice backing arrays. Keep a revision for diagnosing decisions made during a reload.

**Stage 3, only when providers are real:** separate installed policy from provider availability. Manifest announcement and withdrawal are useful signals for availability, not authorization to edit other nodes' bindings. Compare `commandMap.OnManifestWithdrawal` with `ai_withdrawal_test.go` for the existing distinction between an owner and an abbreviation candidate.

This answers the initial “likely no new grammar” intuition: ordinary check calls can use the existing grammar. What you still need is **a trusted way to specify the binding and its lifetime**, which isn't necessarily a new kind of message.

## G. Design the remote wait on paper

This section is deliberately deeper than the seven-hour demo. Don't add a background worker in the last 20 minutes of the flight. Draw the state transitions and try to break your own mental model with harmless event orderings.

### G1. Why a goroutine alone doesn't solve it

```text
node A's listen goroutine
  reads original request
  calls Message.Notify
  enters guard and waits for a response

policy node B
  receives the check
  needs an ordinary follow-up answer from A

node A's connection
  now has another message to read
  but its listen goroutine is still waiting inside the first request
```

The simplest cycle is A acting as its own policy provider, but a perfectly ordinary indirect dependency can produce the same wait. A timed inner `Request.Notify` in a goroutine doesn't free the outer reader if it still waits for the verdict on its own stack. Returning immediately from the *synchronized* handler instead creates a different bug: its invoker may read a nil result before the worker sets it.

Two design constraints follow:

1. A direct inbound reader must be able to return to reading while a remote decision is pending. The pending operation needs an explicit completion owner, a capacity bound and cancellation.
2. A synchronized caller expects a completed response on return. Preserve that contract by locating the asynchronous boundary at an appropriate caller or worker, not by returning early from `OnSynchronizedRequest` and filling the context later.

The existing `startPipe` is a useful pattern for transferring work off the reader after reserving an outer handle. It isn't a drop-in solution for every guard. Pipes already have an owner, stages, and a single terminal send path. A remote guard needs equivalent ownership before it copies the concurrency.

### G2. Two handles, two owners, one terminal result

Imagine an original handle `h7` and an internal check handle `g9`. The requester supplied `h7`. The hub generated `g9`. They must never be substitutes for one another.

| State | `h7` | `g9` | Who can finish the outer operation? |
|---|---|---|---|
| Classified | No target mapping yet | None | Router can reject obvious invalid requests. |
| Authorized and reserved for policy | Owned by pending decision, not yet target | Not started | Decision owner can deny or cancel. |
| Checking | Still reserved | Expected check provider + waiter | Decision owner consumes one verdict; provider can't directly answer `h7`. |
| Approved | Ownership transferred to target | Completed and retired | Ordinary response path. |
| Denied, timed out or abandoned | Released by terminal path | Retired or cancelled | Nobody; late callbacks cannot revive it. |
| Target completed | Released normally | None | Nobody. |

This is **proposed** remote state, not how the local helper works. In the local version you can wait until after the veto to map the target handle. Remote waits introduce a much longer interval, during which a second operation can try to use the same handle. A future design needs explicit reservation and transfer, not a casual `deleteHandle` followed by `mapHandle`.

In the current `handleMap`, entries contain `origin` and `responder`. The pipe path already uses an empty responder for its outer reservation. Resist giving that same special string several more meanings. If reservations become shared infrastructure, name the phase explicitly or give the reservation an owner type. Make completion compare an operation identity as well as the reusable wire handle.

### G3. Paper-test six timelines

Write each event sequence on a separate line. Circle the **one** event authorized to publish the final result. Cross out every late or redundant event. For each sequence answer “which maps are empty now?” and “who can still run?”

| Sequence | Required behavior |
|---|---|
| `reserve → check → deny → late allow` | Exactly one denial; no target request; the late event has no authority. |
| `reserve → check → timeout → caller reuses h7 → old reply` | Old completion cannot affect the new operation. A per-attempt identity or generation is necessary. |
| `reserve → check → requester disconnects → allow` | Do not start work for the abandoned request under this proposed contract. Cancel or retire the check. |
| `reserve → check → target withdrawn → allow` | Do not transfer the operation to an unrelated replacement. End it and require a fresh request. |
| `reserve → check → allow → target reply immediately` | The mapping and any waiter must already be ready when delivery starts. Complete once. |
| `reserve → check → policy changed → allow from old revision` | Choose revision semantics. Conservative first choice: fail the stale operation with a retryable explanation rather than repeating permission prompts. |

If two goroutines can both decide “I am responsible for replying,” a lock around a map lookup isn't sufficient. Make the transition itself conditional: only the one owner that moves an operation from *checking* to its next state may perform that state's effect. Release locks before calling other components, and have a single cleanup path for a transition that can't be completed.

### G4. Timeout arithmetic that matters here

Read `internal/mycelium/pipe.go` → `pipeTimeout`, `internal/event/sync/sync_event.go` → `RequestWithTimeout`, `internal/mycelium/mycelium.go` → `awaitRequest` and `internal/utilities/await/await.go` → `WaitForTimeout` together. The same-looking zero is not the same concept in each layer.

| Input | Existing behavior |
|---|---|
| No per-stage override | Normal pending default, currently 12 seconds. |
| Pipe wire `timeout=false` | Pointer to zero duration, meaning no wait limit. |
| Pipe wire `timeout=0` | Converted to a positive one-nanosecond duration, an effectively immediate timeout rather than an infinite wait. |
| Go override `&duration` with `duration <= 0` | `WaitForTimeout` waits on the channel without a timer. |

**Don't pass an exhausted remaining budget as zero.** Decide it has expired before calling an API where zero means infinite. Also, the current target wait starts after the permission check, when `awaitRequest` actually waits. Adding a remote policy wait before it doesn't automatically make that policy time part of a pipe's configured timeout. That requires a deliberate contract.

Illustrative design: a managed operation gets an absolute deadline two seconds after admission. The first check spends 350 ms, the second spends 450 ms. Roughly 1200 ms remains for target work, not another two seconds per hop. Each hop gets the smaller of its own cap and the remaining budget. If a human prompt is involved, decide whether its time counts separately; don't silently impose machine-speed deadlines on a human.

Make the policy timeout finite even if the user asked for an indefinitely running target operation. “I am willing to wait for my build” isn't the same promise as “let an unavailable policy node accumulate unlimited pending requests.”

### G5. The operational questions that a green demo doesn't answer

- **Load:** how many checks can run concurrently, globally and per requester? What result does the caller see when capacity is exhausted? Never silently skip the policy because a queue is full.
- **Retries:** a repeated check could produce side effects or another prompt. Start with no implicit retries. Make the caller resubmit explicitly; never automatically repeat the original operation after delivery.
- **Side effects:** aim for pure policy providers. If they emit audit events, distinguish those events from approval and make repeated observations harmless.
- **Cache:** two reads with the same capability can have different inputs or policy state. Avoid caching per-call decisions until you can state a complete key, lifetime and revocation rule.
- **Diagnostics:** record rule ID, phase, duration, disposition and a non-sensitive reason category. Avoid request bodies and user data. A public denial can remain generic while diagnostics distinguish negative decisions from unavailable checks.
- **Identity:** ordinary permission to ask a checker vs a dedicated internal check channel is a design decision. Keep the check's authenticated caller, the checked requester and the original reply actor separate. A user-supplied argument is not proof of identity.
- **Transform later:** if a transform changes the path or destination after a check, you no longer know that you authorized the delivered operation. Prefer a final, stable route before the one authoritative check. A transform that must see sensitive input needs its own disclosure rules.

**A good stopping point for this section:** draw a state machine in which every transition has an owner, a deadline and an observable result. If you cannot describe the disconnect path or prevent duplicate completion, leave the node experiment in tests. You still have a useful local change.

## H. Turn the results into a small spec change

If you're too tired to code but want to make concrete progress, write a short proposal next to your own notes. Read the local docs in this order from `spored/`:

```text
../../spore-os-protocol/versions/v0d3/GUARD.md      current example and open questions
../../spore-os-protocol/versions/v0d3/REQUEST.md    one logical reply
../../spore-os-protocol/versions/v0d3/GRAMMAR.md    identity, handles and pipe behavior
../../spore-os-protocol/versions/v0d3/SECURITY.md   grants, prompts and one-use semantics
../../spore-os-protocol/versions/v0d3/MUTATE.md     different power: changing what's delivered
```

### H1. A draft you can actually edit

> **Request-delivery guards — proposed semantics.** A guard is an additional condition on delivery of a resolved request. It does not grant permission or modify the request. The hub checks ordinary authorization for the original requester before making request data available to applicable guards. A request with no applicable guards follows ordinary routing.
>
> Required guards evaluate the effective inputs of the resolved capability in binding order. A rejection stops evaluation and prevents delivery to the target. The caller receives one ordinary failure on the original operation's handle. When the caller is delegated, normal reply routing still applies.
>
> Each pipe stage is a separate request for this purpose. Its effective inputs include fields inherited from earlier completed stages. A rejection stops later stages. It does not undo work already performed. A permit consumed during authorization is not restored by a later guard rejection.
>
> A policy check, if implemented as a capability call, is a separate conversation. A successful check call is not necessarily approval. A required check that cannot produce a valid approval does not allow delivery. Attachment authority, remote execution and cancellation details remain open.

Notice what's *not* in the paragraph: a new verb, a language binding, a YAML schema, a mandatory public error code, reply guards, or an implementation-specific Go map. A protocol can standardize observable behavior while leaving most of those choices open. Don't describe a test experiment as a published implementation.

### H2. Evidence to carry to Brussels

| Claim in the proposed text | Evidence if you ran the exercise |
|---|---|
| Can narrow but not grant | `TestGuardDirect`, `TestGuardAfterPermission` |
| Guard order, unrelated routes, broken bindings | `TestGuardBindingSemantics` |
| Original caller, correct reply actor | `TestGuardChecksCallerRepliesToActor` |
| No provider bytes, correct authorship, handle reusable | `TestGuardWireBoundary` |
| Prompt approval and guard approval are independent | `TestGuardAfterPrompt` |
| Effective stage inputs matter | `TestGuardSeesInheritedPath`, `TestGuardAfterStreamAssembly` |
| Successful policy call is not necessarily approval | `TestGuardPolicyRoundTrip` |
| Remote provider behavior under disconnect, backlog or reload | **Not established.** Design work, not a guarantee. |

### H3. If you only want one last useful half-hour

- **5 minutes:** choose one claim above. Run just its test with `-v`. Write down what would fail if you removed the check.
- **10 minutes:** put the positive and negative transcript next to each other. Change a single fact between them. If you need to change three things, simplify the example.
- **10 minutes:** read the production helper without the tests. Is every return obviously a permission denial, no matching policy, configuration failure or final approval? Can you identify the only call to ordinary `Can`?
- **5 minutes:** record one unresolved decision. A good question for Brussels is whether guards should first become hub-owned local bindings or callable nodes, now that both costs are clearer.

### H4. One-command checkpoint and copy map

All optional snippets are additive. Don't paste imports in the middle of a Go file. If you're reconstructing after a break, here is where each belongs:

| Destination under `internal/mycelium/` | Contents |
|---|---|
| `mycelium.go` | One `guards` field, two substitutions. No change to watch or to dispatch. |
| `guard.go` | Types and helper in section 2. No test functions. |
| `ai_guard_test.go` | Section 1 starter + section 3 imports and test + sections 4 and 5. Optionally add section 6 imports and both functions, B's binding test, E's stream test. |
| `ai_guard_wire_test.go` | Complete optional lab C. Depends on section 1's `todayOnly`. |
| `ai_guard_prompt_test.go` | Complete optional lab D. Also depends on `todayOnly`. |

```bash
cd /home/mh/dev/spore-os/spored
GOPROXY=off GOTOOLCHAIN=local go test -count=1 -timeout 45s ./internal/mycelium -run '^TestGuard'
```

If that passes, run the two focused packages from section 0 and check the working tree. If a larger package fails, rerun the exact failing test alone, then with the guard tests. A test that passes only alone suggests shared dispatcher state or unfinished work from another test; don't immediately rewrite the permission logic.

---

## When you're stuck

Use a 15-minute rule: if you haven't learned anything new in 15 minutes, shrink the problem to one test or write down the unresolved choice. You do not need to finish a framework on a plane.

| Symptom | First move |
|---|---|
| `go.mod file not found` | `cd /home/mh/dev/spore-os/spored`. Check `go env GOMOD`. |
| Missing compiler / `-lspore_parser` | Check `go env CGO_ENABLED CC CXX`, `ls ../../spore-client-libs/dist/libspore_parser.a`. The archive was present at preboarding. Don't rebuild it for routine Go changes. |
| Parser really must be rebuilt | From `spored/`, `make -C ../../spore-client-libs/parser release`, then `go test -a -count=1 ./internal/mycelium -run '^TestGuard'`. The Go cache doesn't notice a replaced C archive. See `../docs/DEVELOPMENT.md`. Avoid this on low battery. |
| Offline module missing | Don't wipe module/build caches or start an upgrade. Use the previously working terminal and checkout. If blocked, switch to the paper exercise below and save the exact error for Brussels. |
| `undefined: setupPipeTest` | Test package must be `mycelium`, not `mycelium_test`. Run the package, not a lone `.go` file. Combine the imports in a single block. |
| Denial test gets `ok` | Check `fqName` vs the abbreviation; check both call sites. Are you binding to `source.read` instead of `read`? Is your fixture assigning the map to the same `m`? |
| Veto works in shell but not a pipe | `runPipe` submits `OnSynchronizedRequest`. The direct route isn't the whole router. Look for the second call at `fqCmd`. |
| Policy never called | Check base permission, selected FQ name and test trust. A correctly rejected base request never reaches the guard. Guarded input also needs valid grammar. |
| Guard called twice | Don't run in `startPipe` and at each stage, or in `Can` and the router. Count by **resolved capability**, not all nested requests. |
| `Collision.Pipe` instead of denial | Avoid setting the same field explicitly and forwarding it. Start with `read ~outer \| write \| finish` and let stage one supply `path`. |
| `pipe did not respond` | For synchronized tests inspect `req.Response()`; for direct calls use `pipeResult`. Fixture replies go to `caller`, not an arbitrary delegated actor. For direct `actor:caller` copy `delegatedRoutingProbe` from `ai_delegated_routing_test.go`. |
| Hangs on the second reply | The endpoint's response channel holds one item. Consume each direct result before sending another. Run the single test with `-timeout 15s -v`; inspect the blocked goroutine. |
| Test alone passes; suite fails | Use `setupPipeTest` per case, no parallel tests, no leaked subscribers, no writes to shared state after the fixture starts serving. |
| Permission prompt recurses | Keep bindings exact. Do not bind to permission, confirmation or state services during the experiment. Don't put a blanket exception in the production router. |
| You are editing the grammar or manifest loader | Pause. One Go binding and a passing end-to-end fixture establish the semantics first. Write the schema idea below and come back. |

### No-code fallback (20 minutes)

Copy this miniature policy into Obsidian as **design data**, not a proposed wire message or an implemented manifest:

```yaml
position: before_request_delivery
capability: source.read
checks:
  - provider: policy.check_read
    inputs: [path]
    on_failure: deny
```

Trace four examples using the table. A dash means “never reached”.

| Case | Permission | Check | Target | Caller sees |
|---|---|---|---|---|
| Ungranted caller | no | — | — | existing permission denial |
| Granted caller, private path | yes | `allowed=false ok` | — | denial on original handle |
| Granted caller, check unavailable | yes | timeout | — | one failure, no target work |
| Granted caller, ordinary path | yes | `allowed=true ok` | exactly once | target response |

Then write one sentence each: who controls the binding; what happens on provider withdrawal; which argument names leave the hub; how does an already running check finish if the caller disconnects. That's useful progress even without a compiler.

## Brussels handoff

```bash
cd /home/mh/dev/spore-os/spored
go test -count=1 ./internal/mycelium -run '^TestGuard' -v
go test -count=1 ./internal/permission ./internal/mycelium
git --no-pager status --short
git --no-pager diff -- internal/mycelium/mycelium.go
```

Remember a plain Git diff omits untracked files. Keep the pre-existing watch edits separate from the guard work. No need to commit on the plane.

Paste this at the layover:

```text
Flight 1: Guard, request delivery only.
Last green checkpoint:
Files changed (including untracked):
First failing test and exact output, if any:
Guard attachment and ordering I chose:
Behavior for token / timeout / disconnect:
One thing I don't understand yet:
Next decision I want help with:
```

**If everything else gets fuzzy:** don't redesign permissions. Make `read ~outer | write | finish` stop before `write` because of a path nobody typed. That's the proof that the guard lives in the right place.
