//engine:simulation

package ecs

// command is a change of a world: made at once, or queued while a query is ranged and made when
// the outermost range ends, a command of an entity deleted since left out.
type command interface {
	// apply makes the change.
	apply(w *World)
}

// queue is a queue of commands of one type.
type queue interface {
	// clear takes every command out.
	clear()
}

// commands is the commands of a world asked while a query is ranged, in the order asked, each
// kept in the queue of its type, reused from one range to the next.
type commands struct {
	// list is the commands queued, in the order asked, each pointing into its queue.
	list []command
	// queues is the queue of each type of command, in the order first pushed.
	queues []queue
}

// push appends the command to the queue of its type and to the list, pointing into the queue, so
// a command is kept as a value of its type and the list allocates nothing once grown.
func (c *commands) push[C any, P commandPointer[C]](cmd C) {
	c.list = append(c.list, P(c.queue[C]().push(cmd)))
}

// pushPair appends the command of a pair of the target, made only where the target is still alive
// when its turn comes.
func (c *commands) pushPair[C any, P commandPointer[C]](target Entity, cmd C) {
	c.push(pairCommand[C, P]{target: target, command: cmd})
}

// flush makes the commands queued, in the order asked, and takes them out, of the list and of the
// queues.
func (c *commands) flush(w *World) {
	for _, cmd := range c.list {
		cmd.apply(w)
	}

	clear(c.list)
	c.list = c.list[:0]

	for _, q := range c.queues {
		q.clear()
	}
}

// queue returns the queue of the commands of type C, made the first time. A world has a handful of
// types of command, so they are searched in turn, each a comparison of a type.
func (c *commands) queue[C any]() *commandQueue[C] {
	for _, q := range c.queues {
		if found, ok := q.(*commandQueue[C]); ok {
			return found
		}
	}

	created := &commandQueue[C]{}
	c.queues = append(c.queues, created)

	return created
}

// commandPointer is a pointer to a command of type C, which the list of the commands holds.
type commandPointer[C any] interface {
	*C
	command
}

// commandQueue is the commands of type C queued, in the order asked.
type commandQueue[C any] []C

// push appends the command and returns where it is kept, until the queue grows.
func (q *commandQueue[C]) push(cmd C) *C {
	*q = append(*q, cmd)

	return &(*q)[len(*q)-1]
}

func (q *commandQueue[C]) clear() {
	clear(*q)
	*q = (*q)[:0]
}

// deleteCommand ends an entity.
type deleteCommand struct {
	entity Entity
}

func (c *deleteCommand) apply(w *World) {
	if !w.isDeletable(c.entity) {
		return
	}

	w.delete(c.entity)
}

// addCommand gives an entity the components of a mapping it lacks at their zero value.
type addCommand struct {
	entity  Entity
	mapping *mapping
}

func (a *addCommand) apply(w *World) {
	if !w.Contains(a.entity) {
		return
	}

	a.mapping.add(a.entity)
}

// setCommand gives an entity a component of type T of a value, replacing the one it has.
type setCommand[T any] struct {
	entity    Entity
	value     T
	component component
}

func (s *setCommand[T]) apply(w *World) {
	if !w.Contains(s.entity) {
		return
	}

	w.set(s.entity, s.component, s.value)
}

// removeCommand takes the components of a mapping off an entity.
type removeCommand struct {
	entity  Entity
	mapping *mapping
}

func (r *removeCommand) apply(w *World) {
	if !w.Contains(r.entity) {
		return
	}

	r.mapping.remove(r.entity)
}

// deleteBatchCommand ends the entities of a batch.
type deleteBatchCommand struct {
	batch Batch
}

func (d *deleteBatchCommand) apply(w *World) {
	w.deleteBatch(d.batch)
}

// removeBatchCommand takes the components of a mapping off the entities of a batch.
type removeBatchCommand struct {
	batch   Batch
	mapping *mapping
}

func (r *removeBatchCommand) apply(*World) {
	r.mapping.removeBatch(r.batch)
}

// pairCommand is a command of a pair, made only where its target is alive when its turn comes: a
// pair outlives no target, and the slot of a target ended holds an entity the pair does not name.
type pairCommand[C any, P commandPointer[C]] struct {
	target  Entity
	command C
}

func (p *pairCommand[C, P]) apply(w *World) {
	if !w.Contains(p.target) {
		return
	}

	P(&p.command).apply(w)
}
