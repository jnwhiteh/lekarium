# Spoilers: findings

Student: stop here. Everything below gives Chapter 8 away.

(Intended location: `course/design/findings/08.md`. A hook stopped this agent writing outside `reference/`, so it is here for the coordinator to move.)

Probes are in `reference/probes/ch08/` (`letter`, `onegor`, `replay`). Apple M5, 10 cores, Go 1.27.5, no window. "Drawing" is a busy wait spread over the entities, and frames are paced by Go tickers, not vsync. Other agents may have been using the machine, so read the percentages as rough.

## Summary

The torn message is real but depends on a choice a good backend engineer may well not make, and when made it is often invisible or absent. The planned "characters flicker" picture should not be promised.

## T1. Reused slice, goroutine, slower reader

**Answer.** Yes, it tears, but how often is decided by the alignment of the two loops more than by how slow the reader is.

Reader that receives each message and then walks it (20 entities, sim 60 Hz, unbuffered):

| reader | drawing 0.1 / 1 / 5 ms | mixed frames |
|---|---|---|
| 30 fps | all | 100% |
| 60 fps | all | 0% |
| 120 fps | all | 0% |

- 30 fps, capacity 1: 99% mixed. Capacity 16: 82% mixed, 18% consistent but newer than what was sent.
- 30 fps, capacity 1, non-blocking send that drops: 2% mixed, 98% newer than sent. Not flicker, just a silently different message.
- 60 fps, drawing 20 ms: 100% mixed.
- Sim paced only by the blocking send (no ticker): 88-98% mixed.

Game-loop reader (polls each frame, keeps the newest message, redraws it), capacity 1, mixed frames:

| frame rate | 0.1 ms | 1 ms | 4 ms |
|---|---|---|---|
| 59.94 | 7% | 8% | 9% |
| 60 | 100% | 99% | 99% |
| 120 | 42% | 0.3% | 20% |
| 144 | 3% | 13% | 25% |

The 120 row is not monotonic, which is the point: it is phase. An unbuffered channel at 120 fps and 1 ms gave 49%.

**What a mixed frame looks like.** Some entities are one tick ahead of the others. At 200 px/s that is about 3 px for one frame. I doubt anyone sees that; this is arithmetic, not an observation.

**Race detector.** Reused slice, reused map and fresh slice of pointers: reported in 19 or 20 of 20 one-second runs in every plain configuration. Fresh copies: 0 of 10, correctly.

One hole: when the reader sends a command back after every frame and the sim drains commands before writing, the detector reported 0 of 20 at 60 and 120 fps (and 0 of 10 over five seconds), with no torn frames either. The return message orders the two sides by luck of timing. The same program at 30 fps: 100% torn and 20 of 20 reported. A command every 30 frames: 20 of 20. So a design that sends the mouse target every frame can carry a latent race that `-race` does not mention.

**Map.** It can crash with "concurrent map iteration and map write", but not dependably. Five-second runs, crashes out of 5:

| | 10 us drawing | 0.1 ms | 1 ms |
|---|---|---|---|
| 20 entities, 59.94 fps | 4 | 5 | 0 |
| 20 entities, 120 fps | 5 | 5 | 0 |
| 2 entities, 59.94 fps | 0 | 0 | 0 |
| 2 entities, 120 fps | 1 | 0 | 0 |

With realistic drawing time (1 ms) or a small game (2 entries) it mostly tears silently: 17-50% mixed frames at 0.1-1 ms with no crash.

**Confidence.** High that the behaviour exists and that rates are phase-dependent. Low that any particular percentage will recur on the student's program.

## T2. Unbuffered channel, and one goroutine

**Unbuffered.** Still shows (above). It only guarantees the hand-over, not that the reader has finished.

**One goroutine** (step the sim, queue the message, drain before drawing; virtual time, so exact):

| design | 30 fps | 60 fps | 120 fps |
|---|---|---|---|
| fresh slice each tick | nothing | nothing | nothing |
| reused slice: message changed before it was read | 300/600 | 0/600 | 0/600 |
| reused slice: previous and current snapshot identical | 100% | 100% | 100% |
| two buffers used alternately | nothing | nothing | nothing |

No mixing is possible here and `-race` has nothing to say. An unbuffered channel in one goroutine simply deadlocks (standard Go, not probed).

The two-buffer row covers at most two ticks per frame, without keeping anything longer.

**This is the most dependable symptom found.** With a reused slice, a client that keeps the previous message for Chapter 5's smoothing has two views of the same memory, so smoothing silently stops working, on every frame. It shows mainly on a display faster than 60 Hz. A client that copies positions into its own per-ID store shows nothing at all. Under concurrency I infer the same aliasing happens; not measured there.

**Ordinary designs where the planned moment never happens:**

- The sim keeps its own entity type and builds a new message slice each tick. This is the likeliest design: the "neither side can reach into the other" requirement pushes towards separate wire types and a conversion loop. It is correct without any thought about aliasing.
- A fixed-size array of entity values in the message.
- Messages that describe changes by value.
- Request and reply in strict turns.
- One goroutine, latest message only, nothing retained.

It does happen if the sim reuses the buffer to save allocations, sends its own slice or map directly, or sends pointers (a fresh slice of pointers tore 82% at 30 fps). A value struct that itself holds a slice, such as a path, is a shallow copy too; reasoned, not probed.

**Confidence.** High.

**For the chapter.** Do not stage moment 1 as something that will happen. Options: make it a question the student has to answer about their own message ("what happens to this message after you send it?"), or an experiment: keep the previous message, slow the client to 30 fps, run with `-race`. It could also be a test: take a message, step the sim, check the message is unchanged. That catches the variants above deterministically, without the race detector.

## T3. Replaying recorded commands

200 runs of 30 simulated seconds per case, same process.

**Same binary.** With entities in a slice, or a map read through sorted keys: one result in all 200 runs, every case, 2 to 20 entities. Separate process runs agreed too.

**Ranging over a map:**

| entities | independent movement | pushing apart | first-in-range attack |
|---|---|---|---|
| 2 | 1 result | 200 results | 2 results (183 of 200 alike) |
| 4 | 1 | 200 | 15 |
| 8 | 1 | 200 | 34 |
| 20 | 1 | 200 | 167 |

So a map breaks replay only once entities affect each other. With movement alone it is invisible, and with two entities and an attack it passes a run-it-twice test about 84% of the time.

**A second map effect, visible on screen.** A list built by ranging a map comes out in a different order from the frame before in 22% of frames with 2 entries, 68% with 5, 87% with 8, 91% with 20. If the client draws in message order, overlapping characters swap which is on top: real flicker, much more likely to be seen than the torn-slice kind. It also makes a test that compares two snapshot slices fail although the state is the same.

**Not identical across build modes.** Plain and `-gcflags=all=-N -l` builds agree. `-race` and `-cover` builds agree with each other and differ from the plain build (around the 11th or 12th significant digit in one position). On arm64 the compiler fuses a multiply and an add, and in `dx*dx + dy*dy` it fused a different one of the two products under instrumentation (seen in the disassembly). So run-twice tests are fine, but a result saved from the game may not match under `go test -race`. It matters again if client and server are ever built differently (Part 5).

**Not checked.** Another architecture (no Rosetta here, so the amd64 build would not run). Commands arriving from another goroutine: the recorded list must be keyed by tick, or the comparison means nothing; this is reasoning, not a probe.

**Confidence.** High.

## Moments 2 and 3 (reasoning only, not probed)

- **Generous server.** Click-to-move leads naturally to "walk to this point", which cannot teleport. A bot sending a far point just walks there. The hole more likely to exist is the other half: a command naming an entity ID, so one player drives another. Also worth asking about: attack range and cooldown checked only on the client, and destinations that are off the map or not numbers. Frame the key moment as "write a hostile bot" rather than expecting position commands.
- **Ghost.** With whole snapshots and drawing straight from them, it cannot happen. It needs change-only messages, or client memory keyed by ID (smoothing history, a chosen target) that outlives the entity. The second is plausible after Chapter 5; offer it as a question, not as a promised moment.
