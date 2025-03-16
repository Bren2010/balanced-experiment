package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
)

func dup(b []byte) []byte {
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

const WordSize = 2

func getWord(value []byte, depth int) byte {
	pos := WordSize * depth
	b, s := pos/8, 8-WordSize-(pos%8)
	mask := (byte(1) << WordSize) - 1

	return (value[b] >> s) & mask
}

type Node interface {
	Size() int
	Value() []byte
}

type EmptyNode struct{}

func (en EmptyNode) Size() int     { return 0 }
func (en EmptyNode) Value() []byte { return make([]byte, 32) }

type LeafNode struct {
	value []byte
}

func (ln LeafNode) Size() int     { return 1 }
func (ln LeafNode) Value() []byte { return dup(ln.value) }

type parentState struct {
	children []Node

	mid         int
	left, right *parentState
}

func (ps *parentState) balance() {
	if len(ps.children) == 0 {
		panic("unexpected number of children")
	} else if len(ps.children) == 1 {
		ps.mid, ps.left, ps.right = 0, nil, nil
		return
	} else if len(ps.children) == 2 {
		ps.mid, ps.left, ps.right = 1, nil, nil
		return
	}

	// Compute total size from all sizes
	total := 0
	sizes := make([]int, 0)
	for _, child := range ps.children {
		size := child.Size()
		total += size
		sizes = append(sizes, size)
	}

	// Integrate
	for i := 1; i < len(sizes); i++ {
		sizes[i] += sizes[i-1]
	}
	// Find midpoint
	mid, _ := slices.BinarySearch(sizes, total/2)
	if mid == 0 {
		mid++
	}

	// // Find midpoint
	// mid, acc := -1, 0
	// for i, size := range sizes {
	// 	if acc > total/2 {
	// 		mid = i
	// 		break
	// 	}
	// 	acc += size
	// }
	// if mid == -1 {
	// 	mid = len(sizes) - 1
	// } else if mid == 0 {
	// 	mid++
	// 	// panic("midpoint can not be zero")
	// }

	if len(sizes) == 4 {
		fmt.Println(sizes, mid)
	}

	// Setup state
	ps.mid = mid
	ps.left = &parentState{children: ps.children[:mid]}
	ps.left.balance()
	ps.right = &parentState{children: ps.children[mid:]}
	ps.right.balance()
}

func (ps *parentState) value() []byte {
	if len(ps.children) == 0 {
		panic("unexpected number of children")
	} else if len(ps.children) == 1 {
		return ps.children[0].Value()
	} else if len(ps.children) == 2 {
		h := sha256.Sum256(
			append(
				append(
					[]byte{0x02, byte(ps.mid)},
					ps.children[0].Value()...,
				),
				ps.children[1].Value()...,
			),
		)
		return h[:]
	}

	h := sha256.Sum256(
		append(
			append(
				[]byte{0x02, byte(ps.mid)},
				ps.left.value()...,
			),
			ps.right.value()...,
		),
	)
	return h[:]
}

type ParentNode struct {
	state *parentState

	size  int
	value []byte
}

func (pn *ParentNode) Size() int     { return pn.size }
func (pn *ParentNode) Value() []byte { return dup(pn.value) }

type Tree struct {
	root Node
}

func NewTree() *Tree {
	return &Tree{root: EmptyNode{}}
}

func (t *Tree) Insert(value []byte) error {
	if len(value) != 32 {
		return errors.New("value is incorrect length")
	}
	root, err := insert(t.root, value, 0)
	if err != nil {
		return err
	}
	t.root = root
	return nil
}

func insert(node Node, value []byte, depth int) (Node, error) {
	switch n := node.(type) {
	case EmptyNode:
		return LeafNode{value}, nil

	case LeafNode:
		// Create a new parent with the existing leaf one level down.
		children := make([]Node, 1<<WordSize)
		for i := range children {
			children[i] = EmptyNode{}
		}
		i := getWord(n.value, depth)
		children[i] = n

		// Add the new value to the tree.
		j := getWord(value, depth)
		if i == j {
			temp, err := insert(children[i], value, depth+1)
			if err != nil {
				return nil, err
			}
			children[i] = temp
		} else {
			children[j] = LeafNode{value}
		}

		pn := &ParentNode{state: &parentState{children: children}}
		pn.state.balance()
		pn.size = 2
		pn.value = pn.state.value()

		return pn, nil

	case *ParentNode:
		children := make([]Node, len(n.state.children))
		copy(children, n.state.children)

		i := getWord(value, depth)
		temp, err := insert(children[i], value, depth+1)
		if err != nil {
			return nil, err
		}
		children[i] = temp

		pn := &ParentNode{state: &parentState{children: children}}
		pn.state.balance()
		pn.size = n.size + 1
		pn.value = pn.state.value()

		return pn, nil

	default:
		return nil, errors.New("unknown node type")
	}
}
