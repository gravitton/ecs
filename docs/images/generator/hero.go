package main

import (
	"fmt"

	"github.com/gravitton/ecs"
	geom "github.com/gravitton/geometry"
)

const (
	heroScale  = 19.0
	heroRadius = 6.0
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

type tile struct {
	at geom.Point[int]
}

type wall struct{}

type rough struct{}

type scout struct{}

type goal struct{}

type near struct{}

func hero(t theme) []*panel {
	w := ecs.NewWorld()
	tiles := ecs.NewQuery1[tile](w)
	runner := heroWorld(w)
	at := tiles.Get(runner).at

	walls := ecs.NewQuery1[tile](w).With[wall]()
	for row := range walls.All() {
		if row.Get().at.Float().DistanceTo(at.Float()) <= heroRadius {
			w.AddPair[near](row.Entity(), runner)
		}
	}

	with := heroPanel(t, "With[wall]()", w)
	with.returned(tiles, entitiesOf(walls.Tables()))
	with.note = fmt.Sprintf("%d entities", walls.Len())

	tables := heroPanel(t, "Tables()", w)
	count := 0
	for table := range tiles.Tables() {
		for _, e := range table.Entities() {
			tables.tile(tiles.Get(e).at, style{fill: t.sectors[(count+1)%len(t.sectors)]})
		}
		count++
	}
	tables.lattice(w)
	tables.actors(w)
	tables.note = fmt.Sprintf("%d tables, one colour each", count)

	nearRunner := ecs.NewQuery1[tile](w).WithPair[near](runner)
	pair := heroPanel(t, "WithPair[near](scout)", w)
	pair.returned(tiles, entitiesOf(nearRunner.Tables()))
	pair.ring(at, heroRadius, t.cool)
	pair.note = fmt.Sprintf("%d walls within six cells", nearRunner.Len())

	return []*panel{tables, with, pair}
}

func heroWorld(w *ecs.World) ecs.Entity {
	var runner ecs.Entity
	for y, line := range heroMap {
		for x, kind := range []byte(line) {
			e := w.New()
			w.Set(e, tile{at: geom.Pt(x, y)})
			switch kind {
			case '#':
				w.Add[wall](e)
			case '~':
				w.Add[rough](e)
			case 'S':
				w.Add[scout](e)
				runner = e
			case 'G':
				w.Add[goal](e)
			case '.':
			default:
				panic(fmt.Sprintf("diagrams: unknown tile %q", kind))
			}
		}
	}

	return runner
}

func heroPanel(t theme, caption string, w *ecs.World) *panel {
	p := newPanel(t, caption, geom.Sz(heroScale, heroScale))
	p.clip(geom.Bx(geom.Pt(0.0, 0.0), p.pixel(geom.Pt(float64(len(heroMap[0])), float64(len(heroMap))))))
	for row := range ecs.NewQuery1[tile](w).All() {
		p.tile(row.Get().at, style{fill: t.cell})
	}
	for row := range ecs.NewQuery1[tile](w).With[rough]().All() {
		p.tile(row.Get().at, style{fill: t.leafSoft})
	}
	for row := range ecs.NewQuery1[tile](w).With[wall]().All() {
		p.tile(row.Get().at, style{fill: t.wall})
	}
	p.lattice(w)
	p.actors(w)

	return p
}

func (p *panel) lattice(w *ecs.World) {
	for row := range ecs.NewQuery1[tile](w).All() {
		p.tile(row.Get().at, style{stroke: p.theme.edge, width: 1})
	}
}

func (p *panel) actors(w *ecs.World) {
	for row := range ecs.NewQuery1[tile](w).With[scout]().All() {
		p.disc(row.Get().at, p.theme.accent)
	}
	for row := range ecs.NewQuery1[tile](w).With[goal]().All() {
		p.disc(row.Get().at, p.theme.cool)
	}
}

func (p *panel) returned(tiles *ecs.Query1[tile], entities []ecs.Entity) {
	for _, e := range entities {
		p.tile(tiles.Get(e).at, style{stroke: p.theme.accent, width: 2.5})
	}
}
