//engine:simulation

package ecs

// id is what a component is known by in the archetypes of a world, which keep their components
// ordered by it: the id of the entity a component type is.
type id uint64
