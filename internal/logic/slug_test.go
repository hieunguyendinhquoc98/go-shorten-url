package logic

import (
	"testing"
)

func TestBase62Fixed(t *testing.T) {
	got := base62Fixed(0, 4)
	if got != "0000" {
		t.Fatalf("expected 0000, got %s", got)
	}
	got = base62Fixed(62, 2) // 62 -> 1*62 +0
	if got != "10" {
		t.Fatalf("expected 10, got %s", got)
	}
}

func TestPow62(t *testing.T) {
	if pow62(1) != 62 {
		t.Fatalf("pow62(1) != 62")
	}
	if pow62(2) != 62*62 {
		t.Fatalf("pow62(2) != 62^2")
	}
}

func TestMakeSlugFixedLenDeterministic(t *testing.T) {
	key := uint64(123456)
	first := makeSlugFixedLen(10, key, 6)
	second := makeSlugFixedLen(10, key, 6)
	if first != second {
		t.Fatalf("expected deterministic slug, %s vs %s", first, second)
	}
}
