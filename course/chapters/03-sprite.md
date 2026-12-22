# 3. A sprite, and the space around it

By the end of this chapter a small glowing ghost will follow your mouse around the window. It's the first thing in this course that does what you tell it. It'll float over black and over white, and look right on both, which is harder than it sounds.

Here it is:

![A small, pale, glowing ghost, waving](../assets/ghost.png)

It's 64 pixels square and lives in [`course/assets/ghost.png`](../assets/ghost.png). Copy it next to your code. If you'd rather draw your own, do, but give it a soft glow that fades away to nothing before the edge of the picture, and make its left side different from its right.

## A picture on the GPU

An image that lives in the GPU's memory is called a **texture**. Drawing one is less of a leap than it sounds. In Chapter 2 each corner carried a colour, and the GPU blended the three colours across the triangle. This time each corner carries a *place in the picture*, and the GPU blends those instead. The fragment shader is handed a place, looks up the colour there, and that's the pixel.

Places in a picture are called **texture coordinates**. They run from 0 to 1 in both directions, whatever size the picture is: `0, 0` is one corner, `1, 1` is the corner opposite, and `0.5, 0.5` is the middle.

First, get the picture into Go. The standard library reads PNG files, and `//go:embed` will put the file inside your program so it can't get lost. The GPU wants plain bytes: red, green, blue and alpha for each pixel, one row after another. Alpha says how solid the pixel is, from 0 for invisible to 255 for solid.

One wrinkle: `png.Decode` gives you a different Go type depending on what's in the file. The usual way round that is to make an `image.RGBA` of the same size, copy the picture into it with `draw.Draw`, and use its `Pix`, which is laid out just as the GPU wants it.

Then send it over. This part is ceremony, so take it as it is:

```go
var texture uint32
gl.GenTextures(1, &texture)
gl.BindTexture(gl.TEXTURE_2D, texture)
gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, width, height, 0,
	gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pixels))
```

The two `FILTER` lines say what to do when a pixel on the screen falls between pixels in the picture: `LINEAR` mixes the nearest four, and `NEAREST` picks the closest one. Don't leave them out. The default expects a set of smaller copies of the picture that we haven't made, and without them you get black and, as usual, no complaint.

In the fragment shader, a texture is a uniform of type `sampler2D`, and you look things up with `texture`:

```glsl
uniform sampler2D picture;
in vec2 place;
...
color = texture(picture, place);
```

You don't need to set `picture` while you only have one texture bound. It starts out pointing at the right one.

**Your turn: put the ghost on your box from Chapter 2.**

1. Stop it spinning and bouncing for now. Park it in the middle of the window.
2. Make it exactly 64 by 64 *framebuffer* pixels, so that each pixel of the picture lands on exactly one of them.
3. Swap each corner's colour for a place in the picture, and draw it.
4. Is it the right way up? Compare it with the picture above. If it isn't, turn it over by changing the texture coordinates.
5. Either way, write down *why* it came out as it did. Which row of the picture did you send first, and which edge of the box did you give it to?

The ghost will be sitting in a dark box. (If your window's background is black you won't see it, so pick another colour for now.) Getting rid of that box is next.

## Seeing through it

The file knows which pixels are see-through, and you've faithfully sent that along, but to the GPU alpha is only a fourth number. Nobody has said what to do with it.

What to do with it is a small sum, done for every pixel, called **blending**. If a pixel is 30% solid, you want 30% of the sprite and 70% of whatever was there already:

```
result = sprite * alpha + background * (1 - alpha)
```

You can't write that in the fragment shader, because it isn't told what's already on the screen. It's a fixed step after the shader, and you choose the two multipliers with [`glBlendFunc`](https://docs.gl/gl3/glBlendFunc). Once, at the start:

```go
gl.Enable(gl.BLEND)
gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
```

"Source" is what you're drawing, so read that as *sprite times alpha, background times one minus alpha*. It's the line you'll find in nearly every tutorial.

**Your turn: let the ghost out of its box.**

1. Turn blending on, and check that the box has gone.
2. Paint the left half of the window black and the right half white, behind the ghost. The scissor trick still works, and so do your rectangles. You'll need both halves for the rest of the chapter.

## Something to steer

`window.GetCursorPos()` tells you where the mouse is. Before you use it, remember what happened last time two parts of the system each told you where something was.

**Your turn: make the ghost follow the mouse.**

1. Put the middle of the ghost under the pointer.
2. The mouse can stop partway between two framebuffer pixels. Round the ghost's position so that it always starts on a whole one, or it'll go slightly soft as it moves.
3. Point at each of the four corners of the window. The middle of the ghost should be at the corner, with about a quarter of the ghost showing. Resize the window and check all four again.

Drag it about for a bit. You've earned it.

**This is a good place to stop for the night.**

## The problem

The ghost's glow is pale blue, and it gets more and more see-through towards the outside. So this is what it should look like:

- **Over black:** pale blue by the ghost, getting steadily darker until it's black.
- **Over white:** pale blue by the ghost, getting steadily lighter until it's white.

**Your turn: compare your ghost with that description.**

1. Hold it over the black half and take a screenshot, then do the same over the white half. (On a Mac, Shift-Command-3 takes the whole screen without moving the mouse.)
2. Enlarge both until you can see single pixels, and follow the glow from the ghost outwards.
3. Write down what you see on each side, and anywhere it doesn't match.

Your eyes will only take you so far, so let's get some numbers. Forget the ghost for a moment, and take a single pixel of pure red that's half solid: red 255, green 0, blue 0, alpha 128.

**Your turn: work out by hand what that pixel should look like on the screen.** Use the blending sum from earlier, and count 128 as a half.

1. Work out its red, green and blue over black, where the background is 0, 0, 0.
2. Do the same over white, where the background is 255, 255, 255.

**Your turn: see what your program makes of it.**

1. Make a small picture of that red in Go: an `image.NRGBA`, 16 by 16, with every pixel set to `color.NRGBA{255, 0, 0, 128}`.
2. Send it through exactly the same code as the ghost, starting from just after `png.Decode`.
3. Draw it twice at fixed places, 64 framebuffer pixels wide: once in the middle of the black half, and once in the middle of the white half. Keep the ghost out of the way.
4. Ask the GPU what it really drew, by reading the pixel at the centre of each square. Do this after drawing and before `SwapBuffers`. `x` and `y` count from the same corner as `glScissor`, in the same pixels:

   ```go
   var got [4]uint8
   gl.ReadPixels(x, y, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&got[0]))
   ```

5. Compare the first three numbers with yours. Ignore the fourth: it's the window's own alpha, and nothing on the screen depends on it.

**Your turn: make the two agree.** You're done when all of these are true:

- The red comes out as you worked out, over black *and* over white, give or take 1.
- The ghost matches the description at the top of this section, over both.
- You've written down what the red, green, blue and alpha of that red pixel are at each stop: in the Go image you made, in the bytes you send to the GPU, and coming out of the shader. You can print the first two. You can't print from a shader, so work the third out from what your shader does. Then, next to them, write the sum the blend does with them.

Check both backgrounds every time you change something. There's more than one way to be wrong here, and at least one of them gets the red pixel exactly right over one colour.

> **If yours matched from the start,** you probably loaded the picture differently from the way I suggested, or chose a different blend. Try it with both of my suggestions, the `image.RGBA` and the `glBlendFunc` line, and work out why they don't get on.

If you're stuck, that written list is the way in. Fill it in one stop at a time, printing the numbers wherever you can get at them.

There's more than one good answer. Whichever you choose, it's a promise that every picture you ever load has to keep, so put it somewhere you'll find it again.

## Something to play with

- Draw the ghost at half strength, then make it fade in and out. Which numbers have to change now?
- Tint it. A ghost that's about to explode ought to be red.
- Have it lag behind the mouse, as if it were floating after it.
- Flip it so that it faces the way it's going.

## If you're having fun

All optional:

- **Hidden colours.** An invisible pixel still has a red, a green and a blue. Make a hard-edged copy of the ghost, as an `image.NRGBA`: every pixel less than half solid becomes completely invisible, and the rest completely solid. Then make a second copy, the same except that its invisible pixels are bright magenta. Nobody should be able to tell the two apart. Draw both over white at four times their size, and look at their edges. Can you tell? Why, or why not?
- **Crunchy pixels.** Draw yourself a 16 by 16 character with hard edges, and eyes one pixel wide. Show it with `NEAREST` at three times its size, in framebuffer pixels, then at two and a half times. Each time, let it drift slowly sideways a fraction of a pixel per frame, take a few screenshots, and enlarge them to compare how wide its eyes are. What would you do about it?
- **Two ghosts.** Put one half behind the other. Does it matter which is drawn first?

## After you've had your go

<details>
<summary>Open this once your ghost looks right on both sides, or you've honestly run out of ideas.</summary>

What you've been working on is usually called **premultiplied alpha**. The two ways of storing a see-through colour are *straight*, where the colour is left alone, and *premultiplied*, where it has already been multiplied by alpha. Both are fine. Mixing them isn't.

- The Go blog, [The Go image package](https://go.dev/blog/image). Look for what it says about `color.RGBA` and `color.NRGBA`.
- Shawn Hargreaves, [Premultiplied alpha](https://shawnhargreaves.com/blog/premultiplied-alpha.html). Short, and from someone who put it into a widely used game framework.
- Joey de Vries, Learn OpenGL: [Textures](https://learnopengl.com/Getting-started/Textures) and [Blending](https://learnopengl.com/Advanced-OpenGL/Blending). The usual recipe, in C++. You're now in a position to say when it works.
- Thomas Porter and Tom Duff, [Compositing Digital Images](https://keithp.com/~keithp/porterduff/p253-porter.pdf), 1984. The paper behind it all, and still readable.

When you meet Ebitengine in Part 1, find out which of the two it chose.

</details>

## Before you move on

Write a few lines in [your notebook](../notebook.md). Did it bother you before you were told to look for it? Was following one pixel useful, or tedious? Too big, too small, or about right?
