package main

import (
	"fmt"
	"hash/fnv"

	"github.com/gravitton/ecs"
)

var figures = []figure{
	{"hero", hero},
	{"storage", storage},
	{"queries", queries},
	{"moves", moves},
	{"batches", batches},
	{"relationships", relationships},
	{"pairs", pairs},
	{"deferred", deferred},
	{"snapshots", snapshots},
}

func storage(t theme) []*panel {
	w := ecs.NewWorld()
	rock, ship, probe := w.New(), w.New(), w.New()
	w.Set(rock, position{X: 4, Y: 2})
	w.Set(ship, position{X: 1})
	w.Set(probe, position{X: 6, Y: 3})
	w.Set(probe, velocity{Y: 1})
	columns := components(t, w)

	made := tablesPanel(t, "w.Set(probe, velocity{Y: 1})")
	made.tables(tablesOf(w, columns), []ecs.Entity{probe})
	made.note = "two tables, a column of each component"

	w.Set(ship, velocity{X: 2})
	moved := tablesPanel(t, "w.Set(ship, velocity{X: 2})")
	moved.tables(tablesOf(w, columns), []ecs.Entity{ship})
	moved.note = "the ship moved to the table of both"

	w.Delete(probe)
	deleted := tablesPanel(t, "w.Delete(probe)")
	deleted.tables(tablesOf(w, columns), []ecs.Entity{ship})
	deleted.note = "the last row moved into its place"

	return []*panel{made, moved, deleted}
}

func queries(t theme) []*panel {
	w := ecs.NewWorld()
	rocks := ecs.NewMapper1[position](w)
	ships := ecs.NewMapper2[position, velocity](w)
	tagged := ecs.NewMapper3[position, velocity, marked](w)
	rocks.NewBatch(2, position{})
	ships.NewBatch(3, position{}, velocity{X: 1})
	tagged.NewBatch(2, position{}, velocity{X: 1}, marked{})
	columns := components(t, w)

	movers := ecs.NewQuery2[position, velocity](w)
	all := tablesPanel(t, "movers.Tables()")
	all.tables(tablesOf(w, columns), entitiesOf(movers.Tables()))
	all.note = fmt.Sprintf("%d entities", movers.Len())

	unmarked := ecs.NewQuery2[position, velocity](w).Without[marked]()
	without := tablesPanel(t, "unmarked.Tables()")
	without.tables(tablesOf(w, columns), entitiesOf(unmarked.Tables()))
	without.note = fmt.Sprintf("%d entities", unmarked.Len())

	return []*panel{all, without}
}

func moves(t theme) []*panel {
	w := ecs.NewWorld()
	columns := components(t, w)

	ship := w.New()
	w.Set(ship, position{X: 1})
	stages := []table{rowOf(ship, columns)}
	w.Set(ship, velocity{X: 2})
	stages = append(stages, rowOf(ship, columns))
	w.Add[marked](ship)
	stages = append(stages, rowOf(ship, columns))
	world := tablesPanel(t, "w.Set(ship, velocity{X: 2}); w.Add[marked](ship)")
	world.path(stages)
	world.note = fmt.Sprintf("%d moves", len(stages)-1)

	tagger := ecs.NewMapper2[velocity, marked](w)
	probe := w.New()
	w.Set(probe, position{X: 4})
	stages = []table{rowOf(probe, columns)}
	tagger.Set(probe, velocity{Y: 1}, marked{})
	stages = append(stages, rowOf(probe, columns))
	mapper := tablesPanel(t, "tagger.Set(probe, velocity{Y: 1}, marked{})")
	mapper.path(stages)
	mapper.note = fmt.Sprintf("%d move", len(stages)-1)

	return []*panel{world, mapper}
}

func batches(t theme) []*panel {
	w := ecs.NewWorld()
	rocks := ecs.NewMapper1[position](w)
	spawner := ecs.NewMapper2[position, velocity](w)
	marker := ecs.NewMapper1[marked](w)
	movers := ecs.NewQuery2[position, velocity](w)
	all := movers.Batch()
	columns := components(t, w)

	rocks.NewBatch(2, position{})
	spawner.NewBatch(3, position{}, velocity{X: 1})
	made := tablesPanel(t, "spawner.NewBatch(3, …)")
	made.tables(tablesOf(w, columns), entitiesOf(movers.Tables()))
	made.note = fmt.Sprintf("%d entities made in one table", movers.Len())

	marker.SetBatch(all, marked{})
	set := tablesPanel(t, "marker.SetBatch(all, marked{})")
	set.tables(tablesOf(w, columns), entitiesOf(movers.Tables()))
	set.note = fmt.Sprintf("%d entities moved together", movers.Len())

	moved := movers.Len()
	w.DeleteBatch(all)
	deleted := tablesPanel(t, "w.DeleteBatch(all)")
	deleted.tables(tablesOf(w, columns), entitiesOf(movers.Tables()))
	deleted.note = fmt.Sprintf("%d entities deleted, the rocks left alone", moved)

	return []*panel{made, set, deleted}
}

func relationships(t theme) []*panel {
	w := ecs.NewWorld()
	people := ecs.NewMapper1[position](w)
	singer, drummer := people.New(position{}), people.New(position{})
	fans := []ecs.Entity{people.New(position{}), people.New(position{}), people.New(position{})}
	w.AddPair[likes](fans[0], singer)
	w.AddPair[likes](fans[1], singer)
	w.AddPair[likes](fans[2], drummer)
	columns := append(components(t, w),
		component{name: "(likes, singer)", color: t.sectors[5], value: pairValueOf[likes](w, singer)},
		component{name: "(likes, drummer)", color: t.sectors[6], value: pairValueOf[likes](w, drummer)},
	)

	ofSinger := ecs.NewQuery1[position](w).WithPair[likes](singer)
	pair := tablesPanel(t, "WithPair[likes](singer)")
	pair.tables(tablesOf(w, columns), entitiesOf(ofSinger.Tables()))
	pair.note = fmt.Sprintf("%d entities", ofSinger.Len())

	ofAny := ecs.NewQuery1[position](w).WithRelation[likes]()
	relation := tablesPanel(t, "WithRelation[likes]()")
	relation.tables(tablesOf(w, columns), entitiesOf(ofAny.Tables()))
	relation.note = fmt.Sprintf("%d entities", ofAny.Len())

	w.Delete(singer)
	deleted := tablesPanel(t, "w.Delete(singer)")
	deleted.tables(tablesOf(w, columns), entitiesOf(ofAny.Tables()))
	deleted.note = fmt.Sprintf("%d entity", ofAny.Len())

	return []*panel{pair, relation, deleted}
}

func pairs(t theme) []*panel {
	w := ecs.NewWorld()
	people := ecs.NewMapper1[position](w)
	borrower, student := people.New(position{}), people.New(position{})
	bank, friend := people.New(position{}), people.New(position{})
	w.SetPair(borrower, bank, owes{Amount: 100})
	w.SetPair(borrower, friend, owes{Amount: 5})
	w.SetPair(student, bank, owes{Amount: 20})
	columns := append(components(t, w),
		component{name: "(owes, bank)", color: t.sectors[5], value: pairValueOf[owes](w, bank)},
		component{name: "(owes, friend)", color: t.sectors[6], value: pairValueOf[owes](w, friend)},
	)

	debts := ecs.NewQuery1[owes](w).Pairs[owes]()
	stored := tablesPanel(t, "w.SetPair(borrower, bank, owes{Amount: 100})")
	stored.tables(tablesOf(w, columns), entitiesOf(debts.Tables()))
	stored.note = "a column for each pair"

	all := tablesPanel(t, "debts.All()")
	rows := rowsOf(t, debts)
	all.table(0, rows, rows.entities)
	all.note = "a row for each pair, with its target"

	toBank := ecs.NewQuery1[owes](w).Pair[owes](bank)
	one := tablesPanel(t, "toBank.All()")
	rows = rowsOf(t, toBank)
	rows.columns = rows.columns[1:]
	one.table(0, rows, rows.entities)
	one.note = "the pairs of one target"

	return []*panel{stored, all, one}
}

func deferred(t theme) []*panel {
	w := ecs.NewWorld()
	spawner := ecs.NewMapper2[position, velocity](w)
	for _, x := range []float64{2, 7, 3, 9, 4} {
		spawner.New(position{X: x}, velocity{X: 1})
	}
	movers := ecs.NewQuery2[position, velocity](w)
	columns := components(t, w)

	before := entitiesOf(movers.Tables())
	var asked []ecs.Entity
	var during []table
	for row := range movers.All() {
		if p, _ := row.Get(); p.X > 5 {
			w.Delete(row.Entity())
			asked = append(asked, row.Entity())
		}
		during = tablesOf(w, columns)
	}

	inside := tablesPanel(t, "w.Delete(row.Entity())")
	inside.tables(during, asked)
	inside.note = fmt.Sprintf("%d deletes queued, the world read as it was", len(asked))

	after := tablesPanel(t, "for row := range movers.All() { … }")
	var moved []ecs.Entity
	for i, e := range entitiesOf(movers.Tables()) {
		if before[i] != e {
			moved = append(moved, e)
		}
	}
	after.tables(tablesOf(w, columns), moved)
	after.note = "made as the range ends, the last row moved into a freed one"

	return []*panel{inside, after}
}

func snapshots(t theme) []*panel {
	w := ecs.NewWorld()
	rocks := ecs.NewMapper1[position](w)
	ships := ecs.NewMapper2[position, velocity](w)
	rock := rocks.New(position{X: 4, Y: 2})
	ship := ships.New(position{X: 1}, velocity{X: 2})
	columns := components(t, w)

	var taken capture
	w.Snapshot(taken.Visit)
	before := tablesPanel(t, "w.Snapshot(taken.Visit)")
	before.tables(tablesOf(w, columns), []ecs.Entity{rock, ship})
	before.note = hashOf(w)

	w.Set(ship, position{X: 9})
	w.Delete(rock)
	changed := tablesPanel(t, "w.Delete(rock)")
	changed.tables(tablesOf(w, columns), []ecs.Entity{ship})
	changed.note = hashOf(w)

	restored := restore{capture: &taken}
	w.Snapshot(restored.Visit)
	after := tablesPanel(t, "w.Snapshot(restored.Visit)")
	after.tables(tablesOf(w, columns), []ecs.Entity{rock, ship})
	after.note = hashOf(w)

	return []*panel{before, changed, after}
}

func rowsOf(t theme, debts *ecs.Query1[owes]) table {
	var entities []ecs.Entity
	var targets, amounts []string
	for row := range debts.All() {
		entities = append(entities, row.Entity())
		targets = append(targets, row.Target().String())
		amounts = append(amounts, fmt.Sprint(*row.Get()))
	}

	return table{entities: entities, columns: []column{
		{name: "Target()", color: t.cell, values: targets},
		{name: "owes", color: t.sectors[5], values: amounts},
	}}
}

func hashOf(w *ecs.World) string {
	h := hasher{hash: fnv.New64a()}
	w.Snapshot(h.Visit)

	return fmt.Sprintf("hash %016x", h.hash.Sum64())
}
