// Package kv implements TitanDB's single-key state machine.
package kv

import "errors"

type Command struct {
	Op    string
	Key   string
	Value string
}
type Result struct {
	Value string
	Found bool
}
type Engine interface{ Do(Command) (Result, error) }

var Invalid = errors.New("invalid operation, key or value")

func (c Command) Validate() error {
	if len(c.Key) == 0 || len(c.Key) > 1024 || len(c.Value) > 65536 {
		return Invalid
	}
	switch c.Op {
	case "SET":
		return nil
	case "DELETE", "GET", "EXISTS":
		if c.Value == "" {
			return nil
		}
	}
	return Invalid
}
