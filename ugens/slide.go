package ugens

import "math"

// Slide is an option that slides (varlag in Sonic Pi's core.clj): it goes to each new value over
// its slide, a control block at a time.
type Slide struct {
	Name        string
	Asked, Slid float64                 // where it is to go, and its slide, as last said
	Jumps       bool                    // it does not slide
	As          func(x float64) float64 // what is made of the number before it slides; nil: nothing
	Level       float64
	seg         Segments
	on          bool
}

func (l *Slide) move(to, blocks float64, shape int, curve float64) {
	switch {
	case !l.on:
		l.seg.to = l.Level
	case l.seg.shape == 8: // it was held, and goes on from where it was held for
		l.Level = l.seg.to
	}
	l.seg.Level, l.seg.residual = l.Level, 0
	l.seg.Begin(to, blocks, shape, curve)
	l.on = true
}

func (l *Slide) Next() float64 {
	was := l.Level
	if l.on {
		if l.seg.Count == 0 {
			l.Level, l.on = l.seg.to, false // EnvGen has where it came to for a block yet
			return was
		}
		was = l.seg.Next()
		l.Level = l.seg.Level
	}
	return was
}

// NewSlide is an option as a note's first options have it.
func NewSlide(name string, d float64, opt map[string]float64) Slide {
	if x, ok := opt[name]; ok {
		d = x
	}
	return Slide{Name: name, Level: d, Asked: d, Slid: opt[name+"_slide"]}
}

// change has an option go on as changed says, some options by their names. opt is all that has been said of the
// note until now, and those with it: a slide that is said once is meant from then on. In Sonic Pi an option
// starts to move where its value is another, or its slide.
func (l *Slide) Change(changed, opt map[string]float64, kr float64) {
	to, slide := l.Asked, max(0, opt[l.Name+"_slide"])
	if x, ok := changed[l.Name]; ok {
		if to = x; l.As != nil {
			to = l.As(x)
		}
	}
	if float32(to) == float32(l.Asked) && float32(slide) == float32(l.Slid) {
		return
	}
	l.Asked, l.Slid = to, slide
	if l.Jumps { // from this control block on; one that slides, though in no time, is there with the next
		l.Level = to
		return
	}
	shape := 1
	if x, ok := opt[l.Name+"_slide_shape"]; ok {
		shape = int(x)
	}
	l.move(to, slide*kr, shape, opt[l.Name+"_slide_curve"])
}

// Segments is a stage of SuperCollider's EnvGen after another, by its own sums, so that each starts
// where the one before it came to.
type Segments struct {
	Level, to            float64
	shape, Count         int
	grow, a2, b1, y1, y2 float64
	residual             float64 // of a control block, which the next stage gets
}

func (g *Segments) Begin(to, blocks float64, shape int, curve float64) {
	length := blocks + g.residual
	n := max(1, length)
	g.Count = int(math.Min(n, 1e12))
	g.residual = length - float64(g.Count)
	if g.Count == 1 {
		shape = 1
	}
	if shape == 5 && math.Abs(curve) < 0.001 {
		shape = 1
	}
	from, before := g.Level, g.to
	g.shape, g.to = shape, to
	switch shape {
	case 0: // there at once
		g.Level = to
	case 8: // where it was, until the end
		g.Level = before
	case 2: // it neither begins nor ends at nothing
		g.Level = nonZero(from, to)
		g.grow = math.Pow(nonZero(to, g.Level)/g.Level, 1/n)
	case 3:
		w := math.Pi / n
		g.a2, g.b1, g.y1 = (to+from)*0.5, 2*math.Cos(w), (to-from)*0.5
		g.y2 = g.y1 * math.Sin(math.Pi*0.5-w)
		g.Level = g.a2 - g.y1
	case 4:
		w := math.Pi * 0.5 / n
		g.b1 = 2 * math.Cos(w)
		if to >= from {
			g.a2, g.y1, g.y2 = from, 0, -math.Sin(w)*(to-from)
		} else {
			g.a2, g.y1, g.y2 = to, from-to, math.Cos(w)*(from-to)
		}
		g.Level = g.a2 + g.y1
	case 5:
		a := (to - from) / (1 - math.Exp(curve))
		g.a2, g.b1, g.grow = from+a, a, math.Exp(curve/n)
	case 6:
		g.y1 = root(from)
		g.grow = (root(to) - g.y1) / n
	case 7:
		g.y1 = math.Cbrt(from)
		g.grow = (math.Cbrt(to) - g.y1) / n
	default:
		g.shape, g.grow = 1, (to-from)/n
	}
}

// Shapes 2, 6 and 7 are as Sonic Pi's own engine has them (SuperSonic 0.107.1, at 99e5cdc, dsp/scsynth/synth/plugins/LFUGens.cpp), and
// not as SuperCollider's: that takes the root of a negative number, which is none, and stays at 0 where it starts there.

// root is the square root of x, with its sign.
func root(x float64) float64 { return math.Copysign(math.Sqrt(math.Abs(x)), x) }

// nonZero is x, or for 0 so little that it is not heard, on the side of the other end.
func nonZero(x, other float64) float64 {
	switch {
	case x != 0:
		return x
	case other < 0:
		return -1e-4
	}
	return 1e-4
}

// Next is the level now, and a control block on.
func (g *Segments) Next() float64 {
	was := g.Level
	g.Count--
	switch g.shape {
	case 0, 8:
	case 2:
		g.Level *= g.grow
	case 3, 4:
		y := g.b1*g.y1 - g.y2
		g.y1, g.y2 = y, g.y1
		if g.shape == 3 {
			g.Level = g.a2 - y
		} else {
			g.Level = g.a2 + y
		}
	case 5:
		g.b1 *= g.grow
		g.Level = g.a2 - g.b1
	case 6:
		g.y1 += g.grow
		g.Level = g.y1 * math.Abs(g.y1)
	case 7:
		g.y1 += g.grow
		g.Level = g.y1 * g.y1 * g.y1
	default:
		g.Level += g.grow
	}
	if math.IsNaN(g.Level) || math.IsInf(g.Level, 0) {
		g.Level = 0
	}
	return was
}

// Still is whether it is where it was to go.
func (l *Slide) Still() bool { return !l.on }

// Put has it at another value, without a slide.
func (l *Slide) Put(x float64) { l.Level, l.Asked, l.on = x, x, false }
