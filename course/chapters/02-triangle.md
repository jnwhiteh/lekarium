# 2. A triangle, and what the GPU wants from you

By the end of this chapter your bouncing box will be back, spinning this time, and drawn by the graphics card with no cheating. Between here and there is a triangle that takes about a hundred lines to draw, and that will do its best to tell you nothing at all when it goes wrong.

## The other computer

Your program runs on the CPU. The GPU is a second computer in the same machine, with its own memory and its own programs, and it's good at exactly one thing: doing the same small sum a few million times at once.

So you don't tell it "draw a triangle here". You do what you'd do with any remote machine:

1. Send it some data: the corners of your shapes.
2. Send it two small programs, called **shaders**.
3. Say go.

The first program, the **vertex shader**, runs once for each corner. Its job is to answer *where on the screen is this corner?* The GPU then works out which pixels fall inside the triangle, and runs the second program, the **fragment shader**, once for each of them. Its job is to answer *what colour is this pixel?*

```
 corners ──> vertex shader ──> which pixels? ──> fragment shader ──> screen
 (yours)        (yours)        (the GPU's)          (yours)
```

You write both shaders in GLSL, a small language that looks like C. They arrive at the graphics driver as text and are compiled while your program runs.

## One white triangle

Here's the ceremony. Every line has to be right before anything appears, so take this part as it is.

Chapter 1 now lives in `engine/ch01/`, so start this one as a new program in `engine/ch02/`. The old box still runs with `go run ./engine/ch01` whenever you want to compare. Copy over your window setup, loop, `GameState`, `RunTick` and `drawGamestate`, because the box comes back at the end. Leave these behind:

- `draw`, `drawMoving`, `drawGravity` and their variables: your earlier attempts.
- The three-second sleep at tick 43. It's done its job.
- `SwapInterval(0)`. Nothing here needs a fast machine, so you can let the program wait for the screen again.

**Your turn: add the four pieces below, and get a white triangle.** Don't draw the box or the red line for now.

The two shaders:

```go
const vertexShader = `#version 330 core
layout (location = 0) in vec2 position;

void main() {
	gl_Position = vec4(position, 0.0, 1.0);
}
`

const fragmentShader = `#version 330 core
out vec4 color;

void main() {
	color = vec4(1.0, 1.0, 1.0, 1.0);
}
`
```

Two functions to compile them and join them into one program:

```go
func compile(kind uint32, source string) uint32 {
	shader := gl.CreateShader(kind)
	text, free := gl.Strs(source + "\x00")
	gl.ShaderSource(shader, 1, text, nil)
	free()
	gl.CompileShader(shader)

	var ok int32
	gl.GetShaderiv(shader, gl.COMPILE_STATUS, &ok)
	if ok == gl.FALSE {
		var buf [1024]byte
		gl.GetShaderInfoLog(shader, int32(len(buf)), nil, &buf[0])
		log.Fatal("shader: ", gl.GoStr(&buf[0]))
	}
	return shader
}

func link(vertex, fragment uint32) uint32 {
	program := gl.CreateProgram()
	gl.AttachShader(program, vertex)
	gl.AttachShader(program, fragment)
	gl.LinkProgram(program)

	var ok int32
	gl.GetProgramiv(program, gl.LINK_STATUS, &ok)
	if ok == gl.FALSE {
		var buf [1024]byte
		gl.GetProgramInfoLog(program, int32(len(buf)), nil, &buf[0])
		log.Fatal("program: ", gl.GoStr(&buf[0]))
	}
	return program
}
```

Once, after `gl.Init`:

```go
program := link(
	compile(gl.VERTEX_SHADER, vertexShader),
	compile(gl.FRAGMENT_SHADER, fragmentShader),
)

corners := []float32{
	-0.5, -0.5,
	0.5, -0.5,
	0.0, 0.5,
}

// "layout" remembers how to read the buffer. "buffer" is memory on the GPU.
var layout, buffer uint32
gl.GenVertexArrays(1, &layout)
gl.BindVertexArray(layout)

gl.GenBuffers(1, &buffer)
gl.BindBuffer(gl.ARRAY_BUFFER, buffer)
gl.BufferData(gl.ARRAY_BUFFER, len(corners)*4, gl.Ptr(corners), gl.STATIC_DRAW)

// Input 0 of the vertex shader is 2 floats. Each corner starts 8 bytes
// after the last one, and the first starts at byte 0.
gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 2*4, 0)
gl.EnableVertexAttribArray(0)
```

And every frame, after the clear and before `SwapBuffers`. In your program both of those are inside `drawGamestate`, so either `program` and `layout` have to get in there, or the drawing has to be arranged differently. That's your call:

```go
gl.UseProgram(program)
gl.BindVertexArray(layout)
gl.DrawArrays(gl.TRIANGLES, 0, 3)
```

The scissor test applies to triangles too, so make sure it's off when you draw them.

You should have a white triangle. Look at the three corners in the code and at where they landed. No pixels anywhere: the middle of the window is `0, 0`, and the edges are at -1 and 1. Up is positive. This is the only space the GPU understands, and it's called **clip space**. Hold on to that, because it's going to matter.

Somebody has to tell OpenGL how clip space maps onto the window's real pixels, and that's [`glViewport`](https://docs.gl/gl3/glViewport). It counts in the same pixels `glScissor` did. Your Mac may quietly keep it up to date when the window is resized, but OpenGL doesn't promise that, so set it yourself each time you draw.

When you want to know what a Go function expects, `go doc` is quickest: try `go doc -short github.com/go-gl/gl/v3.3-core/gl.Viewport`. It gives you the types. (Leave out `-short` for this package and you'll get every constant in OpenGL as well.) For what a call *means*, [docs.gl](https://docs.gl/) is the friendliest reference.

## Make it say something useful

OpenGL's worst habit is silence. Get to know it now, while there's only one triangle to suspect.

**Your turn: break it four ways.** Do them one at a time, and put each one right again before the next. For each, write down what you expect, then what you see in the window and in the terminal.

1. Take a semicolon out of a shader.
2. Do that again with the `if ok == gl.FALSE` checks commented out.
3. Leave out the `EnableVertexAttribArray` line.
4. Claim that each corner starts 12 bytes after the last one, instead of 8.

When OpenGL is unhappy it writes down an error code and carries on. It only tells you if you ask, by calling `gl.GetError()`, and even then it only knows about some mistakes.

**Your turn: build something that tells you when OpenGL is unhappy.**

1. It should ask `gl.GetError()`, and if the answer isn't `gl.NO_ERROR`, print the code and roughly where in your program it happened. Ask at least once in every frame, after drawing, as well as after your setup. Whether it stops the program is up to you.
2. Go back through the four breakages with it switched on. Write down which ones it catches and which it doesn't.

You'll be glad of it by Chapter 5.

## Colour the corners

A corner can carry more than a position. Let's give each one a colour: red, green and blue, each from 0 to 1.

The colours travel in the same buffer as the positions, so each corner becomes five numbers instead of two, and OpenGL has to be told how to find both. The comment above `VertexAttribPointerWithOffset` is the place to start. Everything there is counted in bytes, and the numbers must be `float32`.

The colour arrives at the vertex shader, but it's the fragment shader that needs it. An `out` in the first becomes an `in` of the same name in the second.

**Your turn: give each corner its own colour.**

1. Find out where each corner's position and colour begin in the new buffer, in bytes. Draw the buffer on paper, or have Go list it for you and mark up the output:

   ```go
   for i, number := range corners {
   	fmt.Println("byte", i*4, "holds", number)
   }
   ```

2. Make a prediction. The vertex shader runs three times. The fragment shader runs once for every pixel in the triangle, and there are a great many. You only gave it three colours. What will be in the middle?
3. Build it and see. If the layout is wrong you won't get an error, you'll get modern art.

## Make it spin

To turn something, you need to know where a point goes when it moves around a circle. Two points are enough to see it. Start with one that's 1 to the right of the centre, and one that's 1 above it, and turn both by an angle *a*, anticlockwise:

| Point | No turn | 30° | 90° | Any angle |
|---|---|---|---|---|
| Right | (1, 0) | (0.87, 0.5) | (0, 1) | (cos *a*, sin *a*) |
| Up | (0, 1) | (-0.5, 0.87) | (-1, 0) | (-sin *a*, cos *a*) |

If you've ever wondered what sine and cosine are *for*, it's this: they say where you are on a circle. Cosine is how far across, sine is how far up.

Every other point is some amount of "right" plus some amount of "up". The point (3, 2) is three rights and two ups, and it still is after you turn it, using the turned versions:

```
new x = x * cos(a) - y * sin(a)
new y = x * sin(a) + y * cos(a)
```

Go and GLSL both measure angles in radians: a full turn is 2π, about 6.28, so 90° is π/2.

**Your turn: see where (3, 2) goes when you turn it by 90°.** Take whichever route suits you:

- **On paper:** put the numbers into those two lines, and check the answer against a sketch.
- **In Go:** write the two lines as a small function. Try it on the "right" and "up" points first, at 30° and 90°, and check it against the table. Then give it (3, 2). Expect near misses, such as `0.49999999999999994` for 0.5, or `6e-17` for 0. That's only rounding.

That's all the maths in this chapter.

You could turn the corners in Go and send them again every frame. This time, let the GPU do it. The corners never change; only the angle does. A value that's the same for every corner in a draw is called a **uniform**. The vertex shader declares it with `uniform float angle;`, and you set it from Go once the program is in use:

```go
where := gl.GetUniformLocation(program, gl.Str("angle\x00"))
gl.Uniform1f(where, angle)
```

The location stays the same, so you only need to look it up once. If it comes back as -1, the shader has no such uniform: the name is misspelled, or it's declared but not used yet. Setting it does nothing, and OpenGL won't mention it.

**Your turn: spin the triangle.**

1. Turn it steadily, about one full turn every four seconds. You know how to do "steadily" now, and which half of your program it belongs in.
2. Watch it go round a few times.
3. Now hold it still, by setting the angle to a fixed number. Take a screenshot at 0, and another at exactly a quarter turn (π/2). Find the edge that was at the bottom at 0, and measure it in both.
4. Write down the two lengths, and anything else you notice.

**This is a good place to stop for the night.**

## The problem

**Your turn: bring back the box from Chapter 1.** It should bounce just as it did, but it's now drawn with triangles, with a colour at each corner, and it spins about its own centre as it goes.

What must be true:

- `GameState` and `RunTick` talk about the box the way they did in Chapter 1: a position and a size in framebuffer pixels, plus an angle. They have never heard of -1 and 1.
- The box is a square, and it's the same square at every moment of its spin.
- That's still true in a tall thin window, and in a short wide one.
- It bounces off the same walls as before. (Let the corners poke through as it turns. A spinning box that collides properly is a problem for Part 3.)

Everything else is up to you. Some things to chew on:

- Somewhere, pixels have to become clip space. Should Go do that, or the vertex shader? What does each choice mean you have to send, and how often?
- `xOffset` and `yOffset` mark the box's bottom left corner. Which point should it turn about?
- The box is moved, turned and resized. Does it matter which you do first? Try a different order on purpose and see.
- If you wanted a second box, how much of your code would you have to repeat?

The middle of the window forgives a lot of mistakes. The corners don't.

**Your turn: when you think it's right, check it standing still.** Stop the ticks so the box stays where you put it, and make it 400 framebuffer pixels wide so it's easy to measure in a screenshot.

1. Set the angle to 0 and park the box in the bottom left corner of the window. Two of its sides should lie exactly along the window's edges, and it should measure 400 pixels each way. If it's smaller, some of it is cut off.
2. Do the same in the top right corner, working out its place from the window's size as it is now, not as it was when the program started.
3. Park it well away from the middle of the window, along the window's longer direction, but with at least 90 pixels clear on every side so it has room to turn. Take screenshots at three angles: 0, an eighth of a turn (π/4) and a quarter turn (π/2). At a quarter turn it should cover exactly the same pixels as at 0, with only the colours moved round. At an eighth it should be a diamond, as wide as it is tall, with its middle where it was before.
4. Drag the window tall and thin, then short and wide, but keep it at least 600 framebuffer pixels each way so the diamond fits. Repeat the first three steps in each.

Then put the size back, let it bounce and spin, and resize the window while it runs. It should stay the same square throughout, and its middle should follow the same path as if it weren't spinning. Don't worry if it leaves the top of a short window for a while: it still bounces to the height it was dropped from.

If you're stuck, take one corner of the box and follow it all the way from pixels to the screen, looking at its numbers at every step. Do it on paper, or do the same sums in Go and print each step, since a shader can't print. `/ta` will happily go through it with you.

## Something to play with

A fragment shader is a tiny program that decides one pixel, and it's the cheapest fun in graphics. Pass it the time as a uniform, and see what you can do:

- Make the box's colours pulse.
- Give it stripes, then make them slide. The time isn't enough for this one. What else does a pixel need to know?
- Cut a round hole in it. (`discard;` gives up on a pixel.) From there, can you draw a circle using only two triangles?

## If you're having fun

All optional:

- Reload the shaders from disk whenever they change, without restarting. What should happen when the new one has a typo in it?
- Draw a shape with as many sides as you ask for.
- Make the box squash when it lands and stretch as it falls. Animators have been doing this for a century, and it looks wonderful.

## After you've had your go

<details>
<summary>Open this once your box spins and stays square, or you've honestly run out of ideas.</summary>

- Joey de Vries, Learn OpenGL: [Hello Triangle](https://learnopengl.com/Getting-started/Hello-Triangle) and [Shaders](https://learnopengl.com/Getting-started/Shaders). The standard introduction, in C++. You've now done most of both chapters.
- Patricio Gonzalez Vivo and Jen Lowe, [The Book of Shaders](https://thebookofshaders.com/). Fragment shaders and nothing else, with examples you can edit in the page.
- Fabian Giesen, [A trip through the Graphics Pipeline](https://fgiesen.wordpress.com/2011/07/09/a-trip-through-the-graphics-pipeline-2011-index/). What really happens after you say go. It's deep, and worth a skim now and a proper read in a year.

Most engines pack the moving, turning, resizing and converting into a single object called a matrix. You've done the same work by hand, and in Part 2, when there's a camera to deal with as well, you'll see why they bother.

</details>

## Before you move on

Tell me how it went, with `/course-feedback` or in [your notebook](../notebook.md), whichever you prefer. Did the circle make sense? Was the ceremony at the start bearable? Too big, too small, or about right? And if a section felt thin, which one, and what did you want there?
