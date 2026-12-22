# Syllabus

A direction, not a contract. Parts will grow, split and move. Chapters are drafted a part ahead, then adjusted to your code and feedback before you start them.

| Part | What you build | What you learn on the way |
|---|---|---|
| 0. Bare metal | Raw OpenGL: a window, a triangle, a sprite, some text, then thousands of sprites | Game loops, the GPU, shaders, batching, atlases: what an engine gives you for free |
| 1. First light | Ebitengine, input and movement, then **your first small game:** hold off waves of invaders | Vectors, animation, a first taste of sound; keeping simulation and drawing apart |
| 2. The isometric world | Tile maps, a camera, mouse picking | Your first matrices; drawing things in the right order |
| 3. Bodies | Collision, sliding along walls, knockback, better projectiles | Shapes and overlap, dot products, spatial grids |
| 4. Minds | Creatures that find their way and make choices | Graph search, A*, flow fields, steering, state machines |
| 5. Defend the core | **The first full game:** towers, waves, a core to lose, a build menu, and something worth owning at the end | Game rules, balance, on-screen interfaces, pulling an engine out of a game |
| 6. The split | A headless server, your own protocol, two players | Wire formats, authority, trust |
| 7. Hiding lag | A game that feels good on a bad network | Prediction, reconciliation, interpolation, simulating packet loss |
| 8. Fog of war | You can't see what I'm building | Line of sight, per-player state, writing a maphack and starving it |
| 9. The vault | Items, inventory, trading, and the windows to do it in | Write-ahead logs, idempotency, crash recovery, attacking your own trades |
| 10. The RPG | Stats, abilities, loot, dialogue, quests, zones | Data-driven design, behaviour trees, moving between areas |
| 11. Looking good | Lighting, richer particles and sound, polish | Shaders in earnest, game feel |
| 12. The living world | A world that stays up | Persistence, matchmaking, replays, load tests, operations |
| 13. The Rust client | A second client from the protocol spec alone | Whether the protocol was as clean as we thought |

Each part should end by making the game better with what you already know. Sound and a few particles belong there, long before Part 11.

We're skipping full rigid-body physics (stacking, joints) unless a game needs it.

**Who you're playing against:** the computer in Part 1's small game. In the big game the computer is the default opponent, and a human can take its place. So from Part 5 the rules allow for an opposing side, whoever is running it.

## How the client/server split arrives
1. **Part 1:** one process; client and simulation joined by an in-memory connection. Each update is made for a particular player, even while everyone is told the same thing.
2. **Parts 2 to 5:** every new feature must still work for a client with no graphics.
3. **Part 6:** first that connection carries encoded bytes, with a delay knob. Then a real socket, a headless server, a second player. One-process mode stays.
4. **Part 8:** updates are already made per player, so fog of war is a filter.

## Part 0, roughly
1. A window with a heartbeat: your own game loop
2. A triangle, and what the GPU wants from you
3. A sprite: textures and transparency
4. Words on the screen: text, and your FPS counter
5. A hundred thousand sprites: make it crawl, then make it fly

## Part 1, roughly
6. Somebody else's loop: the same scene on Ebitengine
7. Which way, and how far: vectors, by walking around
8. Hold the line: a small invaders game, with a score and a way to lose
9. Walk like you mean it: animation and facing
10. Cut it in half: the simulation and the client part ways
