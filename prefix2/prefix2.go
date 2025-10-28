package prefix2

import (
	"crypto/sha256"
	"fmt"
	"sort"
)

// Node is the interface implemented by all prefix tree nodes.
type Node interface {
	Size() int
	Value() []byte
}

// LeafNode is a leaf in the prefix tree.
type LeafNode struct {
	name string
}

func (ln LeafNode) Size() int { return 1 }
func (ln LeafNode) Value() []byte {
	buf := make([]byte, 1+len(ln.name))
	buf[0] = 0x01
	copy(buf[1:], []byte(ln.name))

	h := sha256.Sum256(buf)
	return h[:]
}

// ParentNode represents a parent node of the prefix tree.
type ParentNode struct {
	mid         []byte
	left, right Node
}

func (pn ParentNode) Size() int { return pn.left.Size() + pn.right.Size() }
func (pn ParentNode) Value() []byte {
	left, right := pn.left.Value(), pn.right.Value()

	buf := make([]byte, 2+len(pn.mid)+len(left)+len(right))
	buf[0] = 0x02
	buf[1] = byte(len(pn.mid))
	copy(buf[2:], pn.mid)
	copy(buf[2+len(pn.mid):], left)
	copy(buf[2+len(pn.mid)+len(left):], right)

	h := sha256.Sum256(buf)
	return h[:]
}

func getWord(name string, i int) byte {
	if i < len(name) {
		return name[i]
	}
	return 0
}

func isBalanced(x, y int) bool {
	if x > y {
		x, y = y, x
	}
	return 2*x > y
}

func chooseMidpoint(names []string) ([]byte, int) {
	if len(names) < 2 {
		panic("not enough names provided")
	}

	// Find the two middle names.
	n := len(names)
	left, right := names[(n/2)-1], names[n/2]
	if left == right {
		panic("names can not be equal")
	}

	// Find the shortest prefix that can separate the two middle names.
	prefix := make([]byte, 0)
	for i := 0; ; i++ {
		lword, rword := getWord(left, i), getWord(right, i)
		if lword == rword {
			prefix = append(prefix, lword)
		} else {
			prefix = append(prefix, rword)
			break
		}
	}

	// Iteratively see how much shorter we can make the prefix without the tree
	// becoming unacceptably unbalanced.
	for {
		if len(prefix) == 1 {
			break
		}
		shortened := make([]byte, len(prefix)-1)
		copy(shortened, prefix)

		i := sort.SearchStrings(names, string(shortened))
		if string(shortened) == "com." && len(names) == 1004379 {
			fmt.Println("BRENDAN", i)
		}

		if !isBalanced(i, len(names)-i) {
			break
		}
		prefix = shortened
	}

	return prefix, sort.SearchStrings(names, string(prefix))
}

func buildNode(names []string) Node {
	if len(names) == 1 {
		return LeafNode{name: names[0]}
	}
	mid, pos := chooseMidpoint(names)
	return &ParentNode{
		mid:   mid,
		left:  buildNode(names[:pos]),
		right: buildNode(names[pos:]),
	}
}

type Tree struct {
	root Node
}

func NewTree(names []string) *Tree {
	return &Tree{root: buildNode(names)}
}
