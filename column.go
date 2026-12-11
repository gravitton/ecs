//engine:simulation

package ecs

// column is the elements of one component of the entities of an archetype, by their row.
type column interface {
	// appendFrom appends the element at the row of the column of the same component it comes from.
	appendFrom(from column, row archetypeRow)
	// appendZero appends the zero element of the component.
	appendZero()
	// remove takes the element at the row out, the last element moved into its place.
	remove(row archetypeRow)
}

// typedColumn is the column of a component of type T.
type typedColumn[T any] struct {
	items []T
}

// get returns the element at the row.
func (c *typedColumn[T]) get(row archetypeRow) *T {
	return &c.items[row]
}

func (c *typedColumn[T]) appendFrom(from column, row archetypeRow) {
	c.items = append(c.items, from.(*typedColumn[T]).items[row])
}

func (c *typedColumn[T]) appendZero() {
	var zero T
	c.items = append(c.items, zero)
}

func (c *typedColumn[T]) remove(row archetypeRow) {
	last := len(c.items) - 1
	c.items[row] = c.items[last]
	clear(c.items[last:])
	c.items = c.items[:last]
}
