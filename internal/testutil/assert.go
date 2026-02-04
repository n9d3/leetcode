package testutil

import (
	"reflect"
	"testing"
)

func AssertEqual[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got = %#v, want = %#v", got, want)
	}
}

func AssertTrue(t *testing.T, cond bool) {
	t.Helper()
	if !cond {
		t.Fatal("expected true, got false")
	}
}

func AssertFalse(t *testing.T, cond bool) {
	t.Helper()
	if cond {
		t.Fatal("expected false, got true")
	}
}
