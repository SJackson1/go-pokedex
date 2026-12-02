package pokecache

import (
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	example := NewCache(3 * time.Second)
	example.Add("one",[]byte("one"))
	example.Add("two", []byte("two"))
	example.Add("four", []byte("four"))
	example.Add("four", []byte("4"))
	_, exists := example.Get("one")
	if exists == false {
		t.Errorf("does not exist")
	}
	_, exists = example.Get("two")
	if exists == false {
		t.Errorf("does not exist")
	}
	_, exists = example.Get("three")
	if exists == true {
		t.Errorf("not returning correct value")
	}
	_, exists = example.Get("two")
	if exists == false {
		t.Errorf("not reading correct value")
	}
	data, exists := example.Get("four")
	if string(data) != "4" {
		t.Errorf("not overwriting data")
	}

	time.Sleep(5 * time.Second)
	_, exists = example.Get("two")
	if exists == true {
		t.Errorf("has not reaped")
	}
}
