//engine:simulation

package ecs

import (
	"cmp"
	"reflect"
)

// components is the components of a world: the component types, by their type, and the pairs, by
// their ids, each made the first time the world is given it.
type components struct {
	types map[reflect.Type]component
	pairs map[id]component
}

// lookup returns the component of type T, and false where the world was never given the type.
func (c *components) lookup[T any]() (component, bool) {
	return c.get(reflect.TypeFor[T]())
}

// get returns the component of the type, and false where the world was never given the type.
func (c *components) get(kind reflect.Type) (component, bool) {
	found, ok := c.types[kind]

	return found, ok
}

// add records the component of type T of the world, the entity, and returns it, the map made the
// first time.
func (c *components) add[T any](world *World, entity Entity) component {
	if c.types == nil {
		c.types = map[reflect.Type]component{}
	}

	created := newComponent[T](world, entity.id)
	c.types[reflect.TypeFor[T]()] = created

	return created
}

// getPair returns the component of the pair, and false where the world was never given the pair.
func (c *components) getPair(pair id) (component, bool) {
	found, ok := c.pairs[pair]

	return found, ok
}

// addPair records the component of the pair of the world, of type T, and returns it, the map made
// the first time.
func (c *components) addPair[T any](world *World, pair id) component {
	if c.pairs == nil {
		c.pairs = map[id]component{}
	}

	created := newComponent[T](world, pair)
	c.pairs[pair] = created

	return created
}

// component is what a world keeps of a component type or of a pair: its id, how its columns are
// made, and its mapping.
type component struct {
	// id is the id of the component: of the entity of the world the type is, or of the pair.
	id id
	// newColumn returns an empty column of the type.
	newColumn func() column
	// mapping is the mapping of the component alone, where it takes the entities of each archetype.
	mapping *mapping
}

// newComponent returns the component of type T of the id.
func newComponent[T any](world *World, id id) component {
	created := component{
		id: id,
		newColumn: func() column {
			return &typedColumn[T]{}
		},
		mapping: &mapping{},
	}
	*created.mapping = newMapping(world, created)

	return created
}

// compare returns the order of the component and the other by their ids: negative before it,
// zero for the same, positive after it.
func (c component) compare(other component) int {
	return cmp.Compare(c.id, other.id)
}

// componentTag is the component every component type holds, so the archetypes of the types hold no
// other entity and those of the other entities no type.
type componentTag struct{}
