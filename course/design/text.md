# Spoilers: planning notes

New Chapter 4, "Words on the screen". Moved out of the sprite chapter's notes (`03.md`).

Student: stop here. These notes give away the problems before you meet them.

Not tested.

---

## Shape of the chapter
Short, and a different kind: build a tool the student asked for. They've asked for an FPS counter twice. No planned trap.

## On screen at the end
Any text they like, and a frame-rate counter they can read.

## The open problem
A font is one image holding many small pictures, so this is the last chapter's sprite with a different part of the texture for each letter. Give them the font image and its layout; they write the lookup and the drawing. Ask how often the number should update: one that changes every frame can't be read.

## Watch for
Drawing a letter at a time by rewriting a small buffer may be very slow on this driver (`findings/04.md`, T1). That would distort the next chapter's measurements. Test it, and look at how the student wrote theirs.

## Sets up
Measuring the crowd in the next chapter, a score in the invaders chapter, and picking part of a texture for sprite sheets.
