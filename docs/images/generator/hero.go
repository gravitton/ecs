package main

import (
	"fmt"
	"math"

	"github.com/gravitton/ecs"
	geom "github.com/gravitton/geometry"
)

const (
	heroScale   = 19.0
	heroBullets = 11
	heroSpread  = 13.0
	heroSpeed   = 0.9
	heroDrift   = 0.4
	heroMiddle  = 4
	heroTicks   = 11
)

var heroMap = []string{
	"...............",
	"..#.....#......",
	"..#.....#....G.",
	"..#..~~.#......",
	"....S~~........",
	"..#..~~...##...",
	"..#.......#....",
	"..........#....",
	"...............",
}

func hero(t theme) []*panel {
	from, to := heroCenterOf('S'), heroCenterOf('G')
	w := ecs.NewWorld()
	spawner := ecs.NewMapper2[position, velocity](w)
	movers := ecs.NewQuery2[position, velocity](w)

	target := ecs.NewMapper3[position, velocity, goal](w).New(position{X: to.X, Y: to.Y}, velocity{Y: heroDrift}, goal{})
	trails := map[ecs.Entity][]point{target: {to}}
	aim := math.Atan2(to.Y-from.Y, to.X-from.X)
	var bullets []ecs.Entity
	for i := range heroBullets {
		angle := aim + float64(i-heroBullets/2)*heroSpread*math.Pi/180
		e := spawner.New(position{X: from.X, Y: from.Y}, velocity{X: heroSpeed * math.Cos(angle), Y: heroSpeed * math.Sin(angle)})
		bullets = append(bullets, e)
		trails[e] = []point{from}
	}

	fired := heroPanel(t, "spawner.New(scout, velocity)")
	for row := range movers.All() {
		p, v := row.Get()
		color := t.accent
		if row.Entity() == target {
			color = t.cool
		}
		at := point{X: p.X, Y: p.Y}
		fired.arrow(fired.pixel(at), fired.pixel(at.AddXY(float64(2.2*v.X), float64(2.2*v.Y))), style{stroke: color, width: 1.5})
	}
	fired.actors(from, trails[target])
	fired.note = fmt.Sprintf("%d bullets, and the goal in a table of its own", len(bullets))

	var moving *panel
	ended := 0
	for tick := 1; tick <= heroTicks; tick++ {
		for row := range movers.All() {
			p, v := row.Get()
			at := heroStep(point{X: p.X, Y: p.Y}, point{X: v.X, Y: v.Y})
			p.X, p.Y = at.X, at.Y
			trails[row.Entity()] = append(trails[row.Entity()], at)
			if heroBlocked(at) {
				w.Delete(row.Entity())
				ended++
			}
		}
		if tick == heroMiddle {
			moving = heroPanel(t, "for row := range movers.All()")
			moving.flight(w, bullets, trails)
			moving.actors(from, trails[target])
			moving.note = fmt.Sprintf("tick %d, the bullets and the goal moved alike", tick)
		}
	}

	deleted := heroPanel(t, "w.Delete(row.Entity())")
	deleted.flight(w, bullets, trails)
	deleted.actors(from, trails[target])
	deleted.note = fmt.Sprintf("tick %d, %d ended at a wall or the edge", heroTicks, ended)

	return []*panel{fired, moving, deleted}
}

func heroCenterOf(kind byte) point {
	for y, line := range heroMap {
		for x := range len(line) {
			if line[x] == kind {
				return point{X: float64(x) + 0.5, Y: float64(y) + 0.5}
			}
		}
	}

	panic(fmt.Sprintf("diagrams: no tile %q", kind))
}

func heroStep(at, by point) point {
	size := point{X: float64(len(heroMap[0])), Y: float64(len(heroMap))}
	fraction := 1.0
	fraction = min(fraction, heroReach(at.X, by.X, size.X))
	fraction = min(fraction, heroReach(at.Y, by.Y, size.Y))

	return point{X: at.X + float64(fraction*by.X), Y: at.Y + float64(fraction*by.Y)}
}

func heroReach(at, by, size float64) float64 {
	if by > 0 && at+by > size {
		return (size - at) / by
	}
	if by < 0 && at+by < 0 {
		return -at / by
	}

	return 1
}

func heroBlocked(at point) bool {
	if at.X <= 0 || at.Y <= 0 || at.X >= float64(len(heroMap[0])) || at.Y >= float64(len(heroMap)) {
		return true
	}

	return heroMap[int(at.Y)][int(at.X)] == '#'
}

func heroPanel(t theme, caption string) *panel {
	p := newPanel(t, caption, geom.Sz(heroScale, heroScale))
	for y, line := range heroMap {
		for x := range len(line) {
			p.tile(geom.Pt(x, y), style{fill: heroFillOf(t, line[x]), stroke: t.edge, width: 1})
		}
	}

	return p
}

func heroFillOf(t theme, kind byte) string {
	switch kind {
	case '#':
		return t.wall
	case '~':
		return t.leafSoft
	default:
		return t.cell
	}
}

func (p *panel) flight(w *ecs.World, bullets []ecs.Entity, trails map[ecs.Entity][]point) {
	for _, e := range bullets {
		trail := trails[e]
		p.polyline(p.pixels(trail), style{stroke: p.theme.accent, width: 1.5})
		end := trail[len(trail)-1]
		if w.Contains(e) {
			p.circle(p.pixel(end), 3.5, style{fill: p.theme.accent})
			continue
		}
		p.circle(p.pixel(end), 3.5, style{fill: p.theme.cell, stroke: p.theme.accent, width: 1.5})
	}
}

func (p *panel) actors(scout point, goal []point) {
	p.polyline(p.pixels(goal), style{stroke: p.theme.cool, width: 1.5})
	p.circle(p.pixel(scout), 0.3*p.scale.Width, style{fill: p.theme.accent})
	p.circle(p.pixel(goal[len(goal)-1]), 0.3*p.scale.Width, style{fill: p.theme.cool})
}

type goal struct{}
