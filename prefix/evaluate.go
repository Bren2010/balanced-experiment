package prefix

import (
	"crypto/sha256"
	"errors"
)

// EvaluateResult takes a SearchResult as input and returns the root prefix tree
// hash that would be expected.
func EvaluateResult(key []byte, sr *SearchResult) ([]byte, error) {
	if len(sr.Midpoints) != len(sr.Copath) {
		return nil, errors.New("number of midpoints and copath values must match")
	} else if sr.Leaf == nil {
		return nil, errors.New("no leaf value provided")
	}
	n := len(sr.Midpoints)

	// True if this step in the search path is to go left.
	left := make([]bool, 0, n)
	// The position of the next unspecified byte.
	pos := 0
	// Upper and lower bounds for the possible values of the next unspecified byte.
	lower, upper := byte(0), byte(255)

	// Determine if each step in search moves left or right.
	for i := 0; i < n; i++ {
		mid := sr.Midpoints[i]
		if mid <= lower || mid > upper {
			return nil, errors.New("invalid midpoint")
		}
		if key[pos] < mid {
			left = append(left, true)
			upper = mid - 1
		} else {
			left = append(left, false)
			lower = mid
		}
		if lower == upper {
			pos += 1
			lower, upper = 0, 255
		}
	}

	// Compute leaf hash.
	h := sr.Leaf.Value()

	// Compute root hash.
	for i := n - 1; i >= 0; i-- {
		copath := sr.Copath[i]
		if len(copath) != 32 {
			return nil, errors.New("copath value is unexpected size")
		}
		l, r := h, copath
		if !left[i] {
			l, r = r, l
		}

		buf := make([]byte, 2+len(l)+len(r))
		buf[0] = 0x02
		buf[1] = sr.Midpoints[i]
		copy(buf[2:], l)
		copy(buf[2+len(l):], r)

		temp := sha256.Sum256(buf)
		h = temp[:]
	}

	return h, nil
}
