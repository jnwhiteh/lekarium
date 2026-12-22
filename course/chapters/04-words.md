# 4. Words on the screen

You asked for a frame counter on the screen in Chapter 1, and the honest answer was "not yet". Now you have everything it takes. By the end of this chapter your program can write whatever you like in its own window.

This one is short, and there's no trick in it. You're building a tool, and you'll use it from the next chapter to the end of the course.

## A font is a picture

OpenGL has no idea what a letter is. But you can draw a picture, and a letter is a small one. So here are ninety-five of them in one image:

![Ninety-five white characters in a grid](../assets/font.png)

(They're white on nothing, so you may need a dark background to see them.) The file is [`course/assets/font.png`](../assets/font.png), and here's how it's laid out:

- The image is 320 by 192 pixels, divided into cells of 20 by 32: sixteen columns and six rows.
- The characters are in ASCII order, starting with the space, number 32, in the top left. They run along each row and then down to the next. The very last cell is empty.
- The letters are meant to sit 16 pixels apart. That's less than the width of a cell, because each one has some empty space round it.

The font is Go Mono, by Bigelow & Holmes. Its licence is in [`font-LICENSE.txt`](../assets/font-LICENSE.txt), and has to travel with the picture.

You could load every letter as its own texture, but there's no need. In Chapter 3 the corners of your sprite went to the corners of the picture. They don't have to. Give them places *inside* the picture, and you'll draw only the part between them.

**Your turn: draw a single capital A.**

1. Load the font image with the code you wrote for the ghost. The letters are white with soft edges, so everything you settled about alpha in Chapter 3 applies here too.
2. Work out on paper which column and row the A is in, counting both from zero, then which texture coordinates its four corners need.
3. Draw it at its own size in framebuffer pixels. Then try it at four times that, and check that you can't see any of its neighbours.

An A is a kind letter to start with, because it's nearly the same if you flip it left to right. Try an R and a g before you trust it.

## The problem

**Your turn: write a function that puts any line of text anywhere in the window.** Here's what must be true:

- You give it some text and a position, and it draws the text there. Decide what the position means: the middle of the text, or one of its corners, or something else? Pick whichever you'd want when you're putting a score in the top left of a window that can change size.
- It can write in any colour, from the same white font. You may have done this already, when you tinted the ghost.
- A character that isn't in the picture, such as `é`, shows up as one stand-in of your choice. One, not two, and nothing after it is out of place.
- At their own size, letters are as crisp as they are in the font image. As with the ghost, that means starting each one on a whole framebuffer pixel.
- You can also draw them at twice the size, because these letters are small on a Retina screen. Try both of Chapter 3's filters there, and keep whichever you'd rather read.
- Every letter is right, not only the ones you tried.

To check that last one, write all ninety-five characters in order across a few lines, and hold it up next to the font image. It's much easier to spot one letter out of place that way than in a sentence, where your brain helpfully reads what it expects.

If you want a second line, or text that lines up on the right, those are yours to design. Build them when you need them.

## The counter

**Your turn: put your frame rate in the corner of the window.**

1. Show frames per second, and beside it the milliseconds each frame takes.
2. Make it readable. If the number changes every frame, nobody can read it, so decide how often it should change and what it should say when it does. An average? The most recent frame? The worst one?
3. Make it stay readable over black, over white and over the ghost.
4. Add a key that shows and hides it.

That second step is a real decision. Think about a game that runs perfectly, apart from one horrible stutter every second. What would your counter say?

A tool for measuring things shouldn't be the slowest thing you're measuring.

**Your turn: find out what the counter costs.**

1. Turn on `SwapInterval(0)`, and print the average milliseconds per frame to the terminal once a second.
2. Write down that number with the counter showing, and again with it hidden. The difference is what the counter costs.
3. If it's less than half a millisecond, forget about it. If it's more, make a note of it. It'll matter in the next chapter, which will also show you where to look.

## Something to play with

- A drop shadow: draw the text twice.
- Text that types itself out, one letter at a time.
- Letters that ride up and down on a wave. You know what sine is for.
- Label the ghost. Its name should follow it about.
- Show the position of the mouse, live. It's surprisingly useful.

## If you're having fun

All optional:

- Make your own font image, from any font on your computer. The package `golang.org/x/image/font/opentype` does the hard part.
- Every letter here is the same width. Most fonts aren't like that: an `i` is thin and a `W` is wide. What would you need to know about each letter, and where would you keep it?
- A little console: type into the window, and see it appear.

## After you've had your go

<details>
<summary>Open this once your counter works.</summary>

- Joey de Vries, Learn OpenGL: [Text Rendering](https://learnopengl.com/In-Practice/Text-Rendering). Does the same thing with a real font library, and a different width for every letter.
- Aria Desires, [Text Rendering Hates You](https://faultlore.com/blah/text-hates-you/). Everything we've just ignored, and why text is one of the hardest things a computer draws. Funny, and slightly frightening.
- Chris Green at Valve, [Improved Alpha-Tested Magnification](https://steamcdn-a.akamaihd.net/apps/valve/2007/SIGGRAPH2007_AlphaTestedMagnification.pdf). How to keep letters sharp at any size, using a small picture and a clever shader.

</details>

## Before you move on

Write a few lines in [your notebook](../notebook.md). Was a shorter chapter with no surprise in it a relief, or a bit flat? That'll help decide how many more there are like it.
