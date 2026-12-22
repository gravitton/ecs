package main

import (
	"math"
	"math/rand/v2"

	"github.com/gravitton/ecs"
	geom "github.com/gravitton/geometry"
)

const (
	heroStars   = 1000
	heroArms    = 3
	heroInner   = 40.0
	heroSpan    = 500.0
	heroPull    = 5200.0
	heroTilt    = 0.52
	heroTicks   = 5
	heroHorizon = 540.0
)

func hero(t theme) []*panel {
	w := ecs.NewWorld()
	stars := ecs.NewMapper2[position, velocity](w)
	marks := ecs.NewMapper3[position, velocity, marked](w)
	movers := ecs.NewQuery2[position, velocity](w)

	random := rand.New(rand.NewPCG(2, 1))
	for range heroStars {
		reach := random.Float64()
		radius := heroInner + float64(heroSpan*reach*math.Sqrt(math.Sqrt(reach)))
		arm := random.IntN(heroArms)
		angle := float64(float64(arm)*2*math.Pi/heroArms) - radius/95 + float64(0.33*random.NormFloat64())
		speed := math.Sqrt(heroPull / radius)
		at := position{X: radius * math.Cos(angle), Y: radius * math.Sin(angle)}
		v := velocity{X: -speed * math.Sin(angle), Y: speed * math.Cos(angle)}
		if arm == 0 && random.Float64() < 0.8 {
			marks.New(at, v, marked{})
			continue
		}
		stars.New(at, v)
	}

	trails := map[ecs.Entity][]point{}
	var order []ecs.Entity
	for tick := range heroTicks {
		for row := range movers.All() {
			p, v := row.Get()
			if tick == 0 {
				order = append(order, row.Entity())
			}
			trails[row.Entity()] = append(trails[row.Entity()], geom.Pt(p.X, p.Y))
			square := float64(p.X*p.X) + float64(p.Y*p.Y)
			pull := heroPull / float64(square*math.Sqrt(square))
			v.X -= float64(pull * p.X)
			v.Y -= float64(pull * p.Y)
			p.X += v.X
			p.Y += v.Y
		}
	}

	p := newPanel(t, "for row := range movers.All()", geom.Sz(1.0, heroTilt))
	p.clip(heroArea())
	center := heroArea().Center()
	for _, e := range order {
		p.star(center, trails[e], w.Has[marked](e))
	}
	p.polygon(geom.RegularPolygonWithOrientation(center, geom.SzU(20.0), 6, geom.OrientationPointyTop).Polygon().Points, style{fill: t.ink})

	return []*panel{p}
}

func (p *panel) star(center point, trail []point, marked bool) {
	head := trail[len(trail)-1]
	line := p.pixels(trail)
	for i, at := range line {
		line[i] = center.AddXY(at.X, at.Y)
	}
	if !heroArea().Contains(line[len(line)-1]) {
		return
	}

	color := p.theme.accent
	if marked {
		color = p.theme.cool
	}
	strength := fade(head.DistanceTo(geom.Pt(0.0, 0.0)), heroHorizon)
	p.polyline(line, style{stroke: color, width: 0.9 + float64(1.5*strength), opacity: 0.05 + glow(strength)})
	p.circle(line[len(line)-1], hundredths(0.9+float64(1.3*strength)), style{fill: color, opacity: 0.3 + float64(0.7*strength)})
}
