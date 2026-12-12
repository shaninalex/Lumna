package domain

import "strings"

const (
	rankDigits          = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	rankBase            = len(rankDigits)
	smallestRankInteger = "A00000000000000000000000000"

	// DefaultRank is the initial fractional-indexing key when no neighbours exist.
	DefaultRank = "a0"
)

// ValidateRank reports whether key is a valid base-62 fractional-indexing key.
func ValidateRank(key string) error {
	if key == "" || key == smallestRankInteger {
		return ErrInvalidRank
	}
	intPart, ok := rankIntegerPart(key)
	if !ok {
		return ErrInvalidRank
	}
	frac := key[len(intPart):]
	if len(frac) > 0 && frac[len(frac)-1] == rankDigits[0] {
		return ErrInvalidRank
	}
	for i := 0; i < len(frac); i++ {
		if strings.IndexByte(rankDigits, frac[i]) < 0 {
			return ErrInvalidRank
		}
	}
	return nil
}

// RankBetween generates a valid fractional-indexing key strictly between a and b.
// An empty a means "before b", an empty b means "after a", and both empty returns DefaultRank.
func RankBetween(a, b string) (string, error) {
	if a != "" {
		if err := ValidateRank(a); err != nil {
			return "", err
		}
	}
	if b != "" {
		if err := ValidateRank(b); err != nil {
			return "", err
		}
	}
	if a != "" && b != "" && a >= b {
		return "", ErrInvalidRank
	}

	if a == "" {
		if b == "" {
			return DefaultRank, nil
		}
		ib, _ := rankIntegerPart(b)
		fb := b[len(ib):]
		if ib == smallestRankInteger {
			return ib + rankMidpoint("", fb), nil
		}
		if ib < b {
			return ib, nil
		}
		res, ok := decrementRankInteger(ib)
		if !ok {
			return "", ErrInvalidRank
		}
		return res, nil
	}

	if b == "" {
		ia, _ := rankIntegerPart(a)
		fa := a[len(ia):]
		i, ok := incrementRankInteger(ia)
		if !ok {
			return ia + rankMidpoint(fa, ""), nil
		}
		return i, nil
	}

	ia, _ := rankIntegerPart(a)
	fa := a[len(ia):]
	ib, _ := rankIntegerPart(b)
	fb := b[len(ib):]

	if ia == ib {
		return ia + rankMidpoint(fa, fb), nil
	}

	i, ok := incrementRankInteger(ia)
	if !ok {
		return "", ErrInvalidRank
	}
	if i < b {
		return i, nil
	}
	return ia + rankMidpoint(fa, ""), nil
}

func rankIntegerLength(head byte) (int, bool) {
	switch {
	case head >= 'a' && head <= 'z':
		return int(head-'a') + 2, true
	case head >= 'A' && head <= 'Z':
		return int('Z'-head) + 2, true
	default:
		return 0, false
	}
}

func rankIntegerPart(key string) (string, bool) {
	if len(key) == 0 {
		return "", false
	}
	n, ok := rankIntegerLength(key[0])
	if !ok || len(key) < n {
		return "", false
	}
	for i := 1; i < n; i++ {
		if strings.IndexByte(rankDigits, key[i]) < 0 {
			return "", false
		}
	}
	return key[:n], true
}

func incrementRankInteger(x string) (string, bool) {
	head := x[0]
	digs := []byte(x[1:])
	carry := true

	for i := len(digs) - 1; carry && i >= 0; i-- {
		d := strings.IndexByte(rankDigits, digs[i]) + 1
		if d == rankBase {
			digs[i] = rankDigits[0]
		} else {
			digs[i] = rankDigits[d]
			carry = false
		}
	}
	if !carry {
		return string(head) + string(digs), true
	}

	switch head {
	case 'Z':
		return DefaultRank, true
	case 'z':
		return "", false
	}

	h := head + 1
	if h > 'a' {
		digs = append(digs, rankDigits[0])
	} else {
		digs = digs[:len(digs)-1]
	}
	return string(h) + string(digs), true
}

func decrementRankInteger(x string) (string, bool) {
	head := x[0]
	digs := []byte(x[1:])
	borrow := true

	for i := len(digs) - 1; borrow && i >= 0; i-- {
		d := strings.IndexByte(rankDigits, digs[i]) - 1
		if d < 0 {
			digs[i] = rankDigits[rankBase-1]
		} else {
			digs[i] = rankDigits[d]
			borrow = false
		}
	}
	if !borrow {
		return string(head) + string(digs), true
	}

	switch head {
	case 'a':
		return "Zz", true
	case 'A':
		return "", false
	}

	h := head - 1
	if h < 'Z' {
		digs = append(digs, rankDigits[rankBase-1])
	} else {
		digs = digs[:len(digs)-1]
	}
	return string(h) + string(digs), true
}

func rankMidpoint(a, b string) string {
	if b != "" {
		n := 0
		for {
			var ca byte = rankDigits[0]
			if n < len(a) {
				ca = a[n]
			}
			if n < len(b) && ca == b[n] {
				n++
				continue
			}
			break
		}
		if n > 0 {
			nextA := ""
			if n < len(a) {
				nextA = a[n:]
			}
			return b[:n] + rankMidpoint(nextA, b[n:])
		}
	}

	digitA := 0
	if len(a) > 0 {
		digitA = strings.IndexByte(rankDigits, a[0])
	}
	digitB := rankBase
	if len(b) > 0 {
		digitB = strings.IndexByte(rankDigits, b[0])
	}

	if digitB-digitA > 1 {
		mid := (digitA + digitB + 1) / 2
		return string(rankDigits[mid])
	}

	if len(b) > 1 {
		return b[:1]
	}

	nextA := ""
	if len(a) > 1 {
		nextA = a[1:]
	}
	return string(rankDigits[digitA]) + rankMidpoint(nextA, "")
}
