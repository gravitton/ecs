package main

import (
	"fmt"
	"hash"
	"reflect"
)

// capture is a visitor that keeps a copy of every value it is given, in turn.
type capture struct {
	values []reflect.Value
}

func (c *capture) Visit(pointer any) {
	value := reflect.ValueOf(pointer).Elem()
	kept := reflect.New(value.Type()).Elem()
	if value.Kind() == reflect.Slice {
		kept.Set(reflect.AppendSlice(reflect.MakeSlice(value.Type(), 0, value.Len()), value))
	} else {
		kept.Set(value)
	}

	c.values = append(c.values, kept)
}

// restore is a visitor that puts the values of a capture back, in the order it was given them.
type restore struct {
	capture *capture
	next    int
}

func (r *restore) Visit(pointer any) {
	value := reflect.ValueOf(pointer).Elem()
	kept := r.capture.values[r.next]
	r.next++
	if value.Kind() == reflect.Slice {
		value.Set(reflect.AppendSlice(value.Slice(0, 0), kept))
	} else {
		value.Set(kept)
	}
}

// hasher is a visitor that hashes the values it is given, printed.
type hasher struct {
	hash hash.Hash64
}

func (h hasher) Visit(pointer any) {
	fmt.Fprint(h.hash, reflect.ValueOf(pointer).Elem())
}
