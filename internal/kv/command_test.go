package kv

import "testing"

func TestContract(t *testing.T) {
	if (Command{Op: "GET"}).Validate() == nil || (Command{Op: "SET", Key: "a"}).Validate() != nil {
		t.Fatal("key validation")
	}
}
