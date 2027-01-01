package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"
	"strings"
	"sync"
)

// The owl is drawn here and not kept as pictures, so that it is sharp at every size a screen may want. Its head, eyes and beak are those of
// internal/web/page/icon.svg; pack/icons/draw.mjs sees to it that they stay so.
const (
	head = "M2.5 3.5C7 3.5 12.5 5 16 8.5 19.5 5 25 3.5 29.5 3.5 28.8 6.5 29 9.5 29 13v5c0 7.5-5.5 12.5-13 12.5S3 25.5 3 18v-5c0-3.5.2-6.5-.5-9.5Z"
	beak = "M13.8 19.5h4.4L16 24Z"
	// Shut eyes are a little heavier than on the page, for the few dots there are.
	shut = "M5.7 15.2c1.9 3.4 6.7 3.4 8.6 0M17.7 15.2c1.9 3.4 6.7 3.4 8.6 0"
)

// Look is how things are, in one glance. Each has a form of its own, so that nobody has to know a color.
type Look string

const (
	Here   Look = "here"   // It runs: the eyes are open.
	Asking Look = "asking" // An app is getting an answer: it speaks.
	Paused Look = "paused" // The eyes are shut.
	Needs  Look = "needs"  // Something waits for the person.
	Newer  Look = "newer"  // There is a newer version.
	Full   Look = "full"   // An AI has reached its limit: a small dot, not a warning. Nothing is broken.
)

// Bar is what the owl sits on.
type Bar string

const (
	Dark  Bar = "dark"
	Light Bar = "light"
	Plain Bar = "plain" // A Mac gives the owl its color itself. It wants only the form.
)

var (
	yellow = color.NRGBA{0xff, 0xc8, 0x3d, 0xff}
	pale   = color.NRGBA{0xff, 0xf8, 0xe1, 0xff}
	navy   = color.NRGBA{0x14, 0x21, 0x3d, 0xff}
	white  = color.NRGBA{0xff, 0xff, 0xff, 0xff}
	blue   = color.NRGBA{0x2b, 0x6b, 0xf0, 0xff}
	red    = color.NRGBA{0xd9, 0x2d, 0x20, 0xff}
	amber  = color.NRGBA{0xe8, 0x8b, 0x0c, 0xff}
	sand   = color.NRGBA{0xc9, 0xbd, 0x9c, 0xff}
	black  = color.NRGBA{0, 0, 0, 0xff}
	none   = color.NRGBA{} // Takes away what is there.
)

type point struct{ x, y float64 }

// shape is a circle, or lines that are filled or drawn with a pen of some width.
type shape struct {
	at    point
	r     float64
	lines [][]point
	pen   float64
	fill  bool
	paint color.NRGBA

	least, most point // Outside of these there is nothing of it.
}

func (s *shape) holds(p point) bool {
	if p.x < s.least.x || p.y < s.least.y || p.x > s.most.x || p.y > s.most.y {
		return false
	}
	if s.r > 0 {
		return math.Hypot(p.x-s.at.x, p.y-s.at.y) <= s.r
	}
	in := false
	for _, l := range s.lines {
		for i := range l {
			a, b := l[i], l[(i+1)%len(l)]
			if s.fill && (a.y > p.y) != (b.y > p.y) && p.x < (b.x-a.x)*(p.y-a.y)/(b.y-a.y)+a.x {
				in = !in
			}
			if s.pen > 0 && (s.fill || i+1 < len(l)) && near(p, a, b) <= s.pen/2 {
				return true
			}
		}
	}
	return in
}

func (s *shape) measure() {
	s.least, s.most = point{s.at.x - s.r, s.at.y - s.r}, point{s.at.x + s.r, s.at.y + s.r}
	if s.r == 0 {
		s.least, s.most = s.lines[0][0], s.lines[0][0]
	}
	for _, l := range s.lines {
		for _, p := range l {
			s.least = point{min(s.least.x, p.x-s.pen/2), min(s.least.y, p.y-s.pen/2)}
			s.most = point{max(s.most.x, p.x+s.pen/2), max(s.most.y, p.y+s.pen/2)}
		}
	}
}

// near is how far a point is from a line between two others.
func near(p, a, b point) float64 {
	dx, dy := b.x-a.x, b.y-a.y
	t := 0.0
	if d := dx*dx + dy*dy; d > 0 {
		t = max(0, min(1, ((p.x-a.x)*dx+(p.y-a.y)*dy)/d))
	}
	return math.Hypot(p.x-a.x-t*dx, p.y-a.y-t*dy)
}

// path reads the few words of an SVG path that the owl is written in.
func path(d string) (lines [][]point) {
	var line []point
	var at, start, last point
	word, was := byte(0), byte(0)
	number := func() float64 {
		d = strings.TrimLeft(d, " ,")
		i, dot := 0, false
		for i < len(d) && (d[i] >= '0' && d[i] <= '9' || i == 0 && d[i] == '-' || d[i] == '.' && !dot) {
			dot = dot || d[i] == '.'
			i++
		}
		v, _ := strconv.ParseFloat(d[:i], 64)
		d = d[i:]
		return v
	}
	for {
		d = strings.TrimLeft(d, " ,")
		if d == "" {
			break
		}
		if c := d[0]; c >= 'A' && c != '.' {
			word, d = c, d[1:]
		}
		from := point{}
		if word >= 'a' {
			from = at
		}
		next := func() point { x := number(); return point{from.x + x, from.y + number()} }
		switch word | 0x20 {
		case 'm':
			if line != nil {
				lines = append(lines, line)
			}
			at = next()
			start, line = at, []point{at}
			word = word - 'm' + 'l' // What follows without a word is a line.
		case 'l':
			at = next()
			line = append(line, at)
		case 'h':
			at.x = from.x + number()
			line = append(line, at)
		case 'v':
			at.y = from.y + number()
			line = append(line, at)
		case 'c', 's':
			a := point{2*at.x - last.x, 2*at.y - last.y}
			if word|0x20 == 'c' {
				a = next()
			} else if was != 'c' && was != 's' {
				a = at
			}
			b, to := next(), point{}
			to = next()
			for i := 1; i <= 24; i++ {
				t := float64(i) / 24
				u := 1 - t
				line = append(line, point{u*u*u*at.x + 3*u*u*t*a.x + 3*u*t*t*b.x + t*t*t*to.x, u*u*u*at.y + 3*u*u*t*a.y + 3*u*t*t*b.y + t*t*t*to.y})
			}
			last, at = b, to
		case 'z':
			at = start
		default:
			return lines
		}
		was = word | 0x20
	}
	return append(lines, line)
}

// The owl leaves some room at the edges of its square. A small picture needs that too, so only this part of it is drawn.
const corner, wide = 1.4, 30.2

// box is as high as it says, from y down, and stands in the middle of x.
func box(x, y, wide, high float64, c color.NRGBA) shape {
	return shape{lines: [][]point{{{x - wide/2, y}, {x + wide/2, y}, {x + wide/2, y + high}, {x - wide/2, y + high}}}, fill: true, paint: c}
}

func round(x, y, r float64, c color.NRGBA) shape { return shape{at: point{x, y}, r: r, paint: c} }
func filled(d string, pen float64, c color.NRGBA) shape {
	return shape{lines: path(d), fill: true, pen: pen, paint: c}
}
func drawn(d string, pen float64, c color.NRGBA) shape {
	return shape{lines: path(d), pen: pen, paint: c}
}

// owl gives the shapes of a picture that will be so many dots wide, the lowest first.
func owl(look Look, on Bar, size int) []shape {
	few := size < 32
	body, eye, dark, mark := yellow, pale, navy, white
	if look == Paused {
		body = sand
	}
	if on == Plain {
		body, eye, dark, mark = black, none, black, none
	}
	edge := 0.0
	all := []shape{}
	if on == Light {
		edge = 2.2
		all = append(all, filled(head, edge, navy))
		all = append(all, filled(head, 0, body))
	} else {
		all = append(all, filled(head, 0, body))
	}
	pupil := 2.9
	if few {
		pupil = 3.4
	}
	if look == Paused {
		pen := 1.9
		if few {
			pen = 2.6
		}
		lid := dark
		if on == Plain {
			lid = none
		}
		all = append(all, drawn(shut, pen, lid))
	} else {
		all = append(all, round(10, 15.5, 6, eye), round(22, 15.5, 6, eye), round(10, 15.5, pupil, dark), round(22, 15.5, pupil, dark))
		if !few && on != Plain {
			all = append(all, round(11, 14.4, 1, white), round(23, 14.4, 1, white))
		}
	}
	nose := dark
	if on == Plain {
		nose = none
	}
	all = append(all, filled(beak, 1, nose))
	// What is said beside the owl stands apart from it by a thin gap, so that it reads on any bar.
	gap := 2.4
	switch look {
	case Asking:
		const bubble = "M20.5 1.5h7.5c1.7 0 3 1.3 3 3v5c0 1.7-1.3 3-3 3h-3.2l-3.8 3.2v-3.2h-.5c-1.7 0-3-1.3-3-3v-5c0-1.7 1.3-3 3-3Z"
		tint := blue
		if on == Plain {
			tint = black
		}
		all = append(all, filled(bubble, 2*gap, none), filled(bubble, 0, tint))
		if few {
			all = append(all, drawn("M20.8 7h6.4", 2, mark))
		} else {
			all = append(all, round(20.8, 7, 1.15, mark), round(24.25, 7, 1.15, mark), round(27.7, 7, 1.15, mark))
		}
	case Full:
		// A small dot in the corner: full, not broken. No exclamation mark.
		tint := amber
		if on == Plain {
			tint = black
		}
		all = append(all, round(24.5, 24.5, 4.2+gap, none), round(24.5, 24.5, 4.2, tint))
	case Needs, Newer:
		// The strokes fall on whole dots. Between two of them they would be gray.
		dot := wide / float64(size)
		n := math.Max(1, math.Round(2.3/dot))
		pen, x := n*dot, corner+math.Round((23.7-corner)/dot-n/2)*dot+n*dot/2
		row := func(y float64) float64 { return corner + math.Round((y-corner)/dot)*dot }
		tint := red
		if look == Newer {
			tint = blue
		}
		if on == Plain {
			tint = black
		}
		all = append(all, round(x, 23.7, 7.7+gap, none), round(x, 23.7, 7.7, tint))
		if look == Needs {
			all = append(all, box(x, row(18.9), pen, row(25.2)-row(18.9), mark), box(x, row(26.9), pen, math.Max(1, math.Round(2/dot))*dot, mark))
		} else {
			all = append(all, box(x, row(20), pen, row(28.6)-row(20), mark), shape{lines: [][]point{{{x - 3.7, 23.6}, {x, 19.9}, {x + 3.7, 23.6}}}, pen: 2.1, paint: mark})
		}
	}
	return all
}

// touched are the shapes that may have a part in one dot.
func touched(all []shape, x, y, dot float64) (out []shape) {
	for _, s := range all {
		if x+dot >= s.least.x && x <= s.most.x && y+dot >= s.least.y && y <= s.most.y {
			out = append(out, s)
		}
	}
	return out
}

var (
	pictures = map[string]*image.NRGBA{}
	guard    sync.Mutex
)

// Picture draws the owl, so many dots wide and high.
func Picture(look Look, on Bar, size int) *image.NRGBA {
	key := string(look) + string(on) + strconv.Itoa(size)
	guard.Lock()
	defer guard.Unlock()
	if p := pictures[key]; p != nil {
		return p
	}
	fine := 8 // Each dot is looked at in 8 by 8 places. A big picture needs less.
	if size >= 32 {
		fine = 5
	}
	all := owl(look, on, size)
	for i := range all {
		all[i].measure()
	}
	dot := wide / float64(size)
	p := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			var r, g, b, a float64
			all := touched(all, corner+float64(x)*dot, corner+float64(y)*dot, dot)
			if len(all) == 0 {
				continue
			}
			for i := range fine * fine {
				at := point{corner + (float64(x)+(float64(i%fine)+.5)/float64(fine))*dot, corner + (float64(y)+(float64(i/fine)+.5)/float64(fine))*dot}
				for j := len(all) - 1; j >= 0; j-- {
					if all[j].holds(at) {
						if c := all[j].paint; c.A > 0 {
							r, g, b, a = r+float64(c.R), g+float64(c.G), b+float64(c.B), a+1
						}
						break
					}
				}
			}
			if a > 0 {
				p.SetNRGBA(x, y, color.NRGBA{uint8(r/a + .5), uint8(g/a + .5), uint8(b/a + .5), uint8(a*255/float64(fine*fine) + .5)})
			}
		}
	}
	pictures[key] = p
	return p
}

// PNG is such a picture as a file.
func PNG(look Look, on Bar, size int) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, Picture(look, on, size))
	return b.Bytes()
}
