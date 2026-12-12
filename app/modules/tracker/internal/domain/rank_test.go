package domain_test

import (
	"errors"
	"testing"

	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
)

func TestValidateRank(t *testing.T) {
	valid := []string{
		"a0", "a1", "az", "b00", "Zz", "Yzz", "a0V", "a0000001", "d0000", "d0001",
	}
	for _, k := range valid {
		if err := domain.ValidateRank(k); err != nil {
			t.Errorf("ValidateRank(%q) = %v, want nil", k, err)
		}
	}

	invalid := []string{
		"",
		"0",
		"a",
		"b0",
		"a00",
		"a0V0",
		"a0!",
		"1.5",
		"A00000000000000000000000000",
	}
	for _, k := range invalid {
		if err := domain.ValidateRank(k); !errors.Is(err, domain.ErrInvalidRank) {
			t.Errorf("ValidateRank(%q) = %v, want %v", k, err, domain.ErrInvalidRank)
		}
	}
}

func TestRankBetweenBasicAndStress(t *testing.T) {
	first, err := domain.RankBetween("", "")
	if err != nil || first != "a0" {
		t.Fatalf("RankBetween('', '') = %q, %v; want 'a0', nil", first, err)
	}

	// Append 200 items: strictly increasing and short.
	prev := first
	for i := range 200 {
		next, err := domain.RankBetween(prev, "")
		if err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
		if err := domain.ValidateRank(next); err != nil {
			t.Fatalf("append %d invalid key %q: %v", i, next, err)
		}
		if !(prev < next) {
			t.Fatalf("append %d: %q not < %q", i, prev, next)
		}
		prev = next
	}

	// Prepend 200 items: strictly decreasing.
	curr := first
	for i := range 200 {
		before, err := domain.RankBetween("", curr)
		if err != nil {
			t.Fatalf("prepend %d: %v", i, err)
		}
		if err := domain.ValidateRank(before); err != nil {
			t.Fatalf("prepend %d invalid key %q: %v", i, before, err)
		}
		if !(before < curr) {
			t.Fatalf("prepend %d: %q not < %q", i, before, curr)
		}
		curr = before
	}

	// 500 consecutive inserts between two neighbours (float64 collides at ~52).
	lo := "a0"
	hi := "a1"
	for i := range 500 {
		mid, err := domain.RankBetween(lo, hi)
		if err != nil {
			t.Fatalf("midpoint %d between %q and %q: %v", i, lo, hi, err)
		}
		if err := domain.ValidateRank(mid); err != nil {
			t.Fatalf("midpoint %d invalid key %q: %v", i, mid, err)
		}
		if !(lo < mid && mid < hi) {
			t.Fatalf("midpoint %d: want %q < %q < %q", i, lo, mid, hi)
		}
		if i%2 == 0 {
			hi = mid
		} else {
			lo = mid
		}
	}

	// Works seamlessly with migrated d0000/d0001 keys.
	mid, err := domain.RankBetween("d0000", "d0001")
	if err != nil || !("d0000" < mid && mid < "d0001") {
		t.Fatalf("migrated midpoint got %q, %v", mid, err)
	}

	// Reversed bounds rejected.
	if _, err := domain.RankBetween("a1", "a0"); !errors.Is(err, domain.ErrInvalidRank) {
		t.Fatalf("reversed bounds err = %v, want %v", err, domain.ErrInvalidRank)
	}
	if _, err := domain.RankBetween("a0", "a0"); !errors.Is(err, domain.ErrInvalidRank) {
		t.Fatalf("equal bounds err = %v, want %v", err, domain.ErrInvalidRank)
	}
}
