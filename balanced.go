package main

import (
	"crypto/sha256"
	"errors"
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
	mask := byte((int(1) << WordSize) - 1)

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

type cursor struct {
	// Total number of node traversal that would be required to lookup every
	// value in the tree.
	weight int
	// The middle point / root node of the tree.
	mid int
}

func sum(sizes []int, i, j int) int {
	out := 0
	for k := i; k <= j; k++ {
		out += sizes[i]
	}
	return out
}

func optimalTree(sizes []int) [][]cursor {
	n := len(sizes)

	// dp[i][j] = Optimal cost of binary search tree that can be formed from
	// subtrees i to j inclusive.
	dp := make([][]cursor, n)
	for i := range dp {
		dp[i] = make([]cursor, n)
	}

	// Fill in values for single node trees.
	for i := 0; i < n; i++ {
		dp[i][i] = cursor{weight: sizes[i]}
	}

	// Move to considering chains of length l = 2, 3, ...
	for l := 2; l <= n; l++ {
		for i := 0; i < n-l; i++ {
			j := i + l - 1
			dp[i][j] = cursor{weight: -1}
			sizeSum := sum(sizes, i, j)

			// Try making all keys in interval i..j as root
			for r := i; r <= j; r++ {
				// c = cost when r becomes root of the subtree
				c := sizeSum
				if r > i {
					c += dp[i][r-1].weight
				}
				if r < j {
					c += dp[r+1][j].weight
				}
				if dp[i][j].weight == -1 || c < dp[i][j].weight {
					dp[i][j] = cursor{weight: c, mid: r}
				}
			}
		}
	}

	return dp
}

type parentState struct {
	children []Node

	mid         int
	left, right *parentState
}

func (ps *parentState) balance() {
	// Collect the size of each subtree into a slice
	sizes := make([]int, 0)
	for _, child := range ps.children {
		sizes = append(sizes, child.Size())
	}

	// Determine the optimal tree structure
	tree := optimalTree(sizes)

	// Balance recursively
	ps.innerBalance(tree)
}

func (ps *parentState) innerBalance(tree [][]cursor) {
	root := tree[0][len(ps.children)-1]

	// Handle degenerate cases: 0 or 1 values remain in tree
	if root.weight == 0 {
		ps.children = []Node{EmptyNode{}}
		ps.mid, ps.left, ps.right = 0, nil, nil
		return
	} else if root.weight == 1 {
		// Find specific subtree with the last remaining value
		idx := -1
		for i, child := range ps.children {
			if child.Size() > 0 {
				idx = i
				break
			}
		}
		if idx == -1 {
			panic("unreachable")
		}
		// Make only child
		ps.children = []Node{ps.children[idx]}
		ps.mid, ps.left, ps.right = 0, nil, nil
		return
	}

	// Handle degenerate cases: 0, 1, or 2 children in subtree
	if len(ps.children) == 0 {
		panic("unexpected number of children")
	} else if len(ps.children) == 1 {
		ps.mid, ps.left, ps.right = 0, nil, nil
		return
	} else if len(ps.children) == 2 {
		ps.mid, ps.left, ps.right = 1, nil, nil
		return
	}

	// Setup state
	ps.mid = root.mid
	ps.left = &parentState{children: ps.children[:root.mid]}
	ps.left.innerBalance(tree[:root.mid])
	ps.right = &parentState{children: ps.children[root.mid:]}
	ps.right.innerBalance(tree[root.mid:])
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
		children := make([]Node, 1<<WordSize)
		if len(n.state.children) == 1 {
			for i := range children {
				children[i] = EmptyNode{}
			}
			// n.state.children[0] could be a LeafNode or an EmptyNode; we need
			// to make sure we carry over LeafNodes to the new ParentNode.
			switch leaf := n.state.children[0].(type) {
			case EmptyNode:
				// Do nothing.
			case LeafNode:
				j := getWord(leaf.value, depth)
				children[j] = leaf
			default:
				panic("unexpected condition")
			}
		} else if len(n.state.children) == len(children) {
			copy(children, n.state.children)
		} else {
			panic("unexpected condition")
		}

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
