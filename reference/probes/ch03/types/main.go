// T3: which concrete type image/png returns, and what survives the trip.
package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
)

func chunk(b *bytes.Buffer, kind string, data []byte) {
	binary.Write(b, binary.BigEndian, uint32(len(data)))
	c := append([]byte(kind), data...)
	b.Write(c)
	binary.Write(b, binary.BigEndian, crc32.ChecksumIEEE(c))
}

// make a 2x1 PNG by hand so the header is exactly what we say it is.
func hand(depth, colorType byte, row []byte, plte, trns []byte) []byte {
	var b bytes.Buffer
	b.WriteString("\x89PNG\r\n\x1a\n")
	chunk(&b, "IHDR", []byte{0, 0, 0, 2, 0, 0, 0, 1, depth, colorType, 0, 0, 0})
	if plte != nil {
		chunk(&b, "PLTE", plte)
	}
	if trns != nil {
		chunk(&b, "tRNS", trns)
	}
	var z bytes.Buffer
	w := zlib.NewWriter(&z)
	w.Write(append([]byte{0}, row...))
	w.Close()
	chunk(&b, "IDAT", z.Bytes())
	chunk(&b, "IEND", nil)
	return b.Bytes()
}

func show(name string, data []byte) image.Image {
	m, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		fmt.Println(name, err)
		return nil
	}
	fmt.Printf("%-34s header depth=%d colortype=%d -> %T  px0=%v\n", name, data[24], data[25], m, m.At(0, 0))
	return m
}

func enc(m image.Image) []byte {
	var b bytes.Buffer
	png.Encode(&b, m)
	return b.Bytes()
}

func main() {
	show("RGBA 8 bit", hand(8, 6, []byte{200, 40, 10, 128, 9, 8, 7, 0}, nil, nil))
	show("RGBA 16 bit", hand(16, 6, make([]byte, 16), nil, nil))
	show("RGB 8 bit, no alpha", hand(8, 2, []byte{1, 2, 3, 4, 5, 6}, nil, nil))
	show("RGB 8 bit + tRNS", hand(8, 2, []byte{1, 2, 3, 4, 5, 6}, nil, []byte{0, 1, 0, 2, 0, 3}))
	show("paletted 8 bit + tRNS", hand(8, 3, []byte{0, 1}, []byte{200, 40, 10, 9, 8, 7}, []byte{128, 0}))
	show("paletted 4 bit", hand(4, 3, []byte{0x01}, []byte{200, 40, 10, 9, 8, 7}, nil))
	show("grey+alpha", hand(8, 4, []byte{200, 128, 9, 0}, nil, nil))
	show("grey", hand(8, 0, []byte{200, 9}, nil, nil))

	fmt.Println("\nGo's own encoder:")
	n := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	n.SetNRGBA(0, 0, color.NRGBA{200, 40, 10, 128})
	n.SetNRGBA(1, 0, color.NRGBA{255, 0, 255, 0})
	d := show("from NRGBA with alpha", enc(n)).(*image.NRGBA)
	fmt.Println("  decoded bytes", d.Pix)
	r := image.NewRGBA(n.Rect)
	draw.Draw(r, r.Rect, d, image.Point{}, draw.Src)
	fmt.Println("  draw.Src into RGBA  ", r.Pix)
	r2 := image.NewRGBA(n.Rect)
	draw.Draw(r2, r2.Rect, d, image.Point{}, draw.Over)
	fmt.Println("  draw.Over into RGBA ", r2.Pix)
	n2 := image.NewNRGBA(n.Rect)
	draw.Draw(n2, n2.Rect, d, image.Point{}, draw.Src)
	fmt.Println("  draw.Src into NRGBA ", n2.Pix)
	n3 := image.NewNRGBA(n.Rect)
	draw.Draw(n3, n3.Rect, d, image.Point{}, draw.Over)
	fmt.Println("  draw.Over into NRGBA", n3.Pix)
	show("from RGBA with alpha", enc(r))
	op := image.NewNRGBA(n.Rect)
	for i := range op.Pix {
		op.Pix[i] = 255
	}
	show("from fully opaque NRGBA", enc(op))

	// Low alpha round trip through the premultiplied route.
	lo := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	lo.SetNRGBA(0, 0, color.NRGBA{200, 100, 50, 3})
	a := image.NewRGBA(lo.Rect)
	draw.Draw(a, a.Rect, lo, image.Point{}, draw.Src)
	fmt.Println("  alpha 3: straight", lo.Pix, "-> RGBA", a.Pix, "-> back", color.NRGBAModel.Convert(a.At(0, 0)))

	// A file written by a different tool (macOS sips), if present.
	dir, _ := os.MkdirTemp("", "t3")
	defer os.RemoveAll(dir)
	src := filepath.Join(dir, "a.png")
	os.WriteFile(src, enc(n), 0o644)
	for _, f := range []string{"tiff", "png"} {
		out := filepath.Join(dir, "b."+f)
		exec.Command("sips", "-s", "format", f, src, "--out", out).Run()
		if f == "tiff" {
			exec.Command("sips", "-s", "format", "png", out, "--out", filepath.Join(dir, "c.png")).Run()
		}
	}
	for _, p := range []string{"b.png", "c.png"} {
		if data, err := os.ReadFile(filepath.Join(dir, p)); err == nil {
			if m := show("rewritten by sips "+p, data); m != nil {
				fmt.Println("  px1", m.At(1, 0))
			}
		}
	}
}
