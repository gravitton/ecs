//engine:simulation

package ecs

// column is the elements of one component of the entities of an archetype, by their row.
type column interface {
	// appendRow appends the element at the row of the column of the same component it comes from.
	appendRow(from column, row archetypeRow)
	// appendColumn appends every element of the column of the same component they come from.
	appendColumn(from column)
	// extend appends the number of zero elements of the component.
	extend(count int)
	// remove takes the element at the row out, the last element moved into its place.
	remove(row archetypeRow)
	// clear takes every element out.
	clear()
	// snapshot passes the elements to the visitor.
	snapshot(visitor Visitor)
}

// columnsOf returns an empty column of each of the components, in their order.
func columnsOf(components []component) []column {
	columns := make([]column, len(components))
	for i, c := range components {
		columns[i] = c.newColumn()
	}

	return columns
}

// typedColumn is the column of a component of type T.
type typedColumn[T any] struct {
	items []T
}

// get returns the element at the row.
func (c *typedColumn[T]) get(row archetypeRow) *T {
	return &c.items[row]
}

// set stores the value as the element at the row.
func (c *typedColumn[T]) set(row archetypeRow, value T) {
	c.items[row] = value
}

// fill stores the value as every element from the first row to the last.
func (c *typedColumn[T]) fill(first archetypeRow, value T) {
	items := c.items[first:]
	for i := range items {
		items[i] = value
	}
}

func (c *typedColumn[T]) appendRow(from column, row archetypeRow) {
	c.items = append(c.items, from.(*typedColumn[T]).items[row])
}

func (c *typedColumn[T]) appendColumn(from column) {
	c.items = append(c.items, from.(*typedColumn[T]).items...)
}

func (c *typedColumn[T]) extend(count int) {
	if count == 1 {
		var zero T
		c.items = append(c.items, zero)
	} else {
		c.items = append(c.items, make([]T, count)...)
	}
}

func (c *typedColumn[T]) remove(row archetypeRow) {
	last := len(c.items) - 1
	c.items[row] = c.items[last]
	clear(c.items[last:])
	c.items = c.items[:last]
}

func (c *typedColumn[T]) clear() {
	clear(c.items)
	c.items = c.items[:0]
}

func (c *typedColumn[T]) snapshot(visitor Visitor) {
	visitor.Visit(&c.items)
}
