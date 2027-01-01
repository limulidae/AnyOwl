package tray

import (
	"image"
	"reflect"
	"testing"
)

// differ is how many dots of two pictures are clearly not the same, by how much there is of them and not by their color.
func differ(a, b *image.NRGBA) (n int) {
	for i := 3; i < len(a.Pix); i += 4 {
		if d := int(a.Pix[i]) - int(b.Pix[i]); d > 100 || d < -100 {
			n++
		}
	}
	return n
}

func TestPicture(t *testing.T) {
	looks := []Look{Here, Asking, Paused, Needs, Newer, Full}
	for _, size := range []int{16, 20, 24, 32, 40, 64} {
		for i, a := range looks {
			p := Picture(a, Plain, size)
			if p.Rect.Dx() != size || p.Rect.Dy() != size {
				t.Fatal(p.Rect)
			}
			for k := 0; k < len(p.Pix); k += 4 {
				if p.Pix[k]|p.Pix[k+1]|p.Pix[k+2] != 0 {
					t.Fatalf("%s of %d has a color of its own", a, size)
				}
			}
			for _, b := range looks[i+1:] { // Also without any color, each is another picture.
				if n := differ(p, Picture(b, Plain, size)); n*50 < size*size {
					t.Errorf("%s and %s look the same at %d: %d dots differ", a, b, size, n)
				}
			}
			for _, on := range []Bar{Dark, Light} {
				if c := Picture(a, on, size).NRGBAAt(size/4, size*3/4); c.A != 255 {
					t.Errorf("%s of %d on %s has a hole: %v", a, size, on, c)
				}
			}
		}
	}
	if edge := Picture(Here, Light, 64).NRGBAAt(2, 32); edge.R > 60 {
		t.Errorf("on a light bar the owl has no edge: %v", edge)
	}
}

func TestPath(t *testing.T) {
	got := path("M1 2h3v-1l.5.5-1 2ZM9 9c1 0 2 1 2 2")
	if len(got) != 2 || !reflect.DeepEqual(got[0], []point{{1, 2}, {4, 2}, {4, 1}, {4.5, 1.5}, {3.5, 3.5}}) {
		t.Fatal(got)
	}
	if last := got[1][len(got[1])-1]; last != (point{11, 11}) {
		t.Fatal(last)
	}
}

func TestFlat(t *testing.T) {
	all := flat([]Item{{Text: "a"}, {}, {Text: "b", Sub: []Item{{Text: "c"}, {Text: "d"}}}, {Text: "e"}})
	said := ""
	for _, i := range all {
		said += i.Text + "."
	}
	if said != "a..b.c.d.e." {
		t.Error(said)
	}
}

func BenchmarkPicture(b *testing.B) {
	for b.Loop() {
		pictures = map[string]*image.NRGBA{}
		Picture(Newer, Light, 64)
	}
}
