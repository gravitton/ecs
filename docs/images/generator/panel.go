package main

import (
	"slices"

	"github.com/gravitton/ecs"
	geom "github.com/gravitton/geometry"
)

const (
	rowHeight   = 22.0
	entityWidth = 56.0
	columnWidth = 72.0
	tableGap    = 0.6
	pathGap     = 1.4
	labelPt     = 11.0
)

type panel struct {
	canvas
	scale geom.Size[float64]
}

func newPanel(t theme, caption string, scale geom.Size[float64]) *panel {
	return &panel{canvas: newCanvas(t, caption), scale: scale}
}

func tablesPanel(t theme, caption string) *panel {
	return newPanel(t, caption, geom.Sz(1.0, rowHeight))
}

func (p *panel) tile(at geom.Point[int], s style) {
	box := geom.BoxFromMin(at.Float(), geom.Sz(1.0, 1.0))
	p.polygon(p.pixels(box.Polygon().Points), s)
}

func (p *panel) disc(at geom.Point[int], color string) {
	center := at.Float().AddXY(0.5, 0.5)
	p.circle(p.pixel(center), 0.3*p.scale.Width, style{fill: color})
}

func (p *panel) ring(at geom.Point[int], radius float64, color string) {
	center := at.Float().AddXY(0.5, 0.5)
	p.circle(p.pixel(center), radius*p.scale.Width, style{stroke: color, width: 2.5, dashed: true})
}

func (p *panel) tables(tables []table, returned []ecs.Entity) {
	row := 0.0
	for _, t := range tables {
		p.table(row, t, returned)
		row += float64(len(t.entities)+1) + tableGap
	}
}

func (p *panel) path(stages []table) {
	row := 0.0
	for i, t := range stages {
		if i > 0 {
			from := p.pixel(geom.Pt(entityWidth/2, row-pathGap+0.15))
			to := p.pixel(geom.Pt(entityWidth/2, row-0.15))
			p.arrow(from, to, style{stroke: p.theme.accent, width: 2})
		}
		p.table(row, t, t.entities)
		row += float64(len(t.entities)+1) + pathGap
	}
}

func (p *panel) table(row float64, t table, returned []ecs.Entity) {
	matched := slices.ContainsFunc(t.entities, func(e ecs.Entity) bool {
		return slices.Contains(returned, e)
	})

	ink := p.theme.muted
	if matched {
		ink = p.theme.ink
	}

	x := 0.0
	p.field(geom.Pt(x, row), entityWidth, "entity", p.theme.cell, p.theme.muted)
	for i, e := range t.entities {
		fill := p.theme.cell
		if slices.Contains(returned, e) {
			fill = p.theme.accentSoft
		}
		p.field(geom.Pt(x, row+float64(i+1)), entityWidth, e.String(), fill, ink)
	}
	x += entityWidth

	for _, c := range t.columns {
		width := max(columnWidth, widthOf(c.name, labelPt)+16)
		p.field(geom.Pt(x, row), width, c.name, c.color, p.theme.ink)
		for i, value := range c.values {
			fill := p.theme.shade
			if matched {
				fill = c.color
			}
			p.field(geom.Pt(x, row+float64(i+1)), width, value, fill, ink)
		}
		x += width
	}

	if matched {
		p.frame(geom.Pt(0, row), geom.Pt(x, row+float64(len(t.entities)+1)), style{stroke: p.theme.accent, width: 2.5})
	}
}

func (p *panel) field(at point, width float64, text, fill, color string) {
	p.frame(at, at.AddXY(width, 1), style{fill: fill, stroke: p.theme.edge, width: 1})
	if text != "" {
		p.text(p.pixel(at.AddXY(width/2, 0.5)), font{size: labelPt}, span{text, color})
	}
}

func (p *panel) frame(min, max point, s style) {
	p.polygon(p.pixels(geom.Bx(min, max).Polygon().Points), s)
}

func (p *panel) pixel(at point) point {
	return at.MultiplyXY(p.scale.Width, p.scale.Height)
}

func (p *panel) pixels(points []point) []point {
	result := make([]point, len(points))
	for i, at := range points {
		result[i] = p.pixel(at)
	}

	return result
}
