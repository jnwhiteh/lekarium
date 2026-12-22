# Spoilers: planning notes

New Chapter 8, "Hold the line". A small invaders game, between vectors (`06.md`) and animation (`07.md`).

Student: stop here. These notes give away the problems before you meet them.

Not tested. The idea of an invaders game is the student's: a prelude to the larger defend-the-core game, against the computer.

---

## Shape of the chapter
No new ideas, or nearly none. Make a game from what they have, then show it to somebody. No planned trap.

## On screen at the end
Waves come down the screen, the player moves with held keys and shoots, there's a score, and there's something to lose. The chapter's ghost sprite would make a good invader.

## The open problem
A complete game: it starts, gets harder, ends, and can be started again. The student chooses the rules. The only new technique is "did this shot hit that?", which is the distance between two points from the vectors chapter.

## Keep it small
State plainly what's out of scope: tiles, walls, pathfinding, menus, isometric drawing. The student built ahead in "Make it move" (feedback, 20:16), so say what isn't needed.

## Extras
One or two sounds and a small burst when something is hit. Cheap, and they change how it feels.

## Why it sits here
- Animation then improves a real game, and its attack has something to hit.
- The split then divides a real game, so cheating has something to gain.
- Parts 2 to 5 grow it towards defend-the-core.

## To test before writing
- Can a fast shot pass through an invader between two updates, especially at 10 updates a second? If so, decide whether to leave it for Part 3.
- Playing sound through Ebitengine without taking window focus.
