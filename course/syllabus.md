# Syllabus

A direction, not a contract. Parts will grow, split and move. Chapters are written one or two ahead, against the code you really have.

| Part | What you build | What you learn on the way |
|---|---|---|
| 0. Bare metal | Raw OpenGL: a window, a triangle, a sprite, then thousands of them | Game loops, the GPU, shaders, batching, atlases: what an engine gives you for free |
| 1. First light | The same ideas on Ebitengine: input, movement, animation | Vectors; keeping simulation and drawing apart |
| 2. The isometric world | Tile maps, a camera, mouse picking | Your first matrices; drawing things in the right order |
| 3. Bodies | Collision, sliding along walls, knockback, projectiles | Shapes and overlap, dot products, spatial grids |
| 4. Minds | Creatures that find their way and make choices | Graph search, A*, flow fields, steering, state machines, behaviour trees |
| 5. Defend the core | **The first full game:** towers, waves, a core to lose | Game rules, balance, pulling an engine out of a game |
| 6. The split | A headless server, your own protocol, two players | Wire formats, authority, trust |
| 7. Hiding lag | A game that feels good on a bad network | Prediction, reconciliation, interpolation, simulating packet loss |
| 8. Fog of war | You can't see what I'm building | Line of sight, per-player state, writing a maphack and starving it |
| 9. The vault | Items, inventory, trading | Write-ahead logs, idempotency, crash recovery, attacking your own trades |
| 10. The RPG | Stats, abilities, loot, dialogue, quests, zones | Data-driven design, moving between areas |
| 11. Looking good | Lighting, particles, sound, polish | Shaders in earnest, game feel |
| 12. The living world | A world that stays up | Persistence, matchmaking, replays, load tests, operations |
| 13. The Rust client | A second client from the protocol spec alone | Whether the protocol was as clean as we thought |

We're skipping full rigid-body physics (stacking, joints) unless a game needs it.

## How the client/server split arrives
1. **Part 1:** one process; client and simulation joined by an in-memory connection.
2. **Part 5:** that connection carries encoded bytes, with a delay knob.
3. **Part 6:** a real socket, a headless server, a second player. One-process mode stays.
4. **Part 8:** updates are already built per player, so fog of war is a filter.

## Part 0, roughly
1. A window with a heartbeat: your own game loop
2. A triangle, and what the GPU wants from you
3. A sprite: textures and transparency, ending with bitmap text and an on-screen FPS counter
4. A hundred thousand sprites: make it crawl, then make it fly

## Part 1, roughly
5. Somebody else's loop: the same scene on Ebitengine
6. Which way, and how far: vectors, by walking around
7. Walk like you mean it: animation and facing
8. Cut it in half: the simulation and the client part ways
