//engine:simulation

package ecs

import "reflect"

// components is the components of a world, by their type.
type components map[reflect.Type]component

// lookup returns the component of type T, and false where the world was never given the type.
func (c components) lookup[T any]() (component, bool) {
	found, ok := c[reflect.TypeFor[T]()]

	return found, ok
}

// add records the component of type T, the entity, and returns it, the map made the first time.
func (c *components) add[T any](entity Entity) component {
	if *c == nil {
		*c = components{}
	}

	created := newComponent[T](entity)
	(*c)[reflect.TypeFor[T]()] = created

	return created
}

// component is what a world keeps of a component type: the entity the type is, and how its
// columns are made.
type component struct {
	// entity is the entity of the world the type is.
	entity Entity
	// newColumn returns an empty column of the type.
	newColumn func() column
}

// newComponent returns the component of type T, the entity of the world it is.
func newComponent[T any](entity Entity) component {
	return component{
		entity: entity,
		newColumn: func() column {
			return &typedColumn[T]{}
		},
	}
}
