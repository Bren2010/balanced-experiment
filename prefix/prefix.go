package prefix

import (
	"crypto/sha256"
	"errors"
)

func dup(b []byte) []byte {
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

// WordSize is the midpoint size to use in bits. Must be: 1, 2, 4, or 8. A word
// size of 1 corresponds to an unbalanced prefix tree.
const WordSize = 8

// Node is the interface implemented by all prefix tree nodes.
type Node interface {
	Size() int
	Value() []byte
	innerValue(ws wordSlice) []byte
}

// EmptyNode is a placeholder for a child that does not exist yet.
type EmptyNode struct{}

func (en EmptyNode) Size() int                     { return 0 }
func (en EmptyNode) Value() []byte                 { return en.innerValue(nil) }
func (en EmptyNode) innerValue(_ wordSlice) []byte { return make([]byte, 32) }

// LeafNode is a leaf in the prefix tree, containing a key-value pair.
type LeafNode struct {
	key, value []byte
}

func (ln LeafNode) Size() int { return 1 }

func (ln LeafNode) Value() []byte { return ln.innerValue(nil) }

func (ln LeafNode) innerValue(_ wordSlice) []byte {
	buf := make([]byte, 1+len(ln.key)+len(ln.value))
	buf[0] = 0x01
	copy(buf[1:], ln.key)
	copy(buf[1+len(ln.key):], ln.value)

	h := sha256.Sum256(buf)
	return h[:]
}

// ParentNode represents a parent node of the prefix tree.
type ParentNode struct {
	state *parentState

	size  int
	value []byte
}

func (pn *ParentNode) Size() int     { return pn.size }
func (pn *ParentNode) Value() []byte { return pn.innerValue(nil) }

func (pn *ParentNode) innerValue(ws wordSlice) []byte {
	if pn.value == nil {
		pn.value = pn.state.value(0, ws)
	}
	return dup(pn.value)
}

type midpoint struct {
	weight int // Cost of looking up every search key in the tree.
	val    int
}

// sum returns the sum of `sizes` from indices `i` to `j` inclusive.
func sum(sizes []int, i, j int) int {
	out := 0
	for k := i; k <= j; k++ {
		out += sizes[k]
	}
	return out
}

// optimalTree returns the set of midpoints that would minimize the cost of
// searching the binary tree.
func optimalTree(sizes []int) [][]midpoint {
	n := len(sizes)

	// dp[i][j] = Optimal cost of a binary tree that can be formed from subtrees
	// i to j inclusive.
	dp := make([][]midpoint, n)
	for i := range dp {
		dp[i] = make([]midpoint, n)
	}

	// Fill in values for single node trees.
	for i := 0; i < n; i++ {
		dp[i][i] = midpoint{weight: sizes[i]}
	}

	// Move to considering chains of length l = 2, 3, ...
	for l := 2; l <= n; l++ {
		for i := 0; i <= n-l; i++ {
			j := i + l - 1
			sizeSum := sum(sizes, i, j)

			// If there are only zero or one leaves in the subtree, then the
			// optimal tree is always a straight jump to that leaf.
			if sizeSum < 2 {
				dp[i][j].weight = sizeSum
				continue
			}
			dp[i][j].weight = -1

			// Try making each node in the interval i+1..j root
			for r := i + 1; r <= j; r++ {
				// c = cost if r was the root of the tree
				c := sizeSum
				if r > i+1 {
					c += dp[i][r-1].weight
				}
				if r < j {
					c += dp[r][j].weight
				}

				if dp[i][j].weight == -1 || c < dp[i][j].weight {
					dp[i][j] = midpoint{weight: c, val: r - i}
				}
			}
		}
	}

	return dp
}

// parentState is used for balancing the nodes in a particular subsection of the
// tree corresponding to `WordSize` bits of a search key.
type parentState struct {
	children []Node

	mid         int
	left, right *parentState
}

// fastBalance balances the tree in the trivial way by just putting half of the
// subtrees in the left child and half in the right child.
func (ps *parentState) fastBalance() {
	// Handle degenerate cases: only 0 or 1 leaves among all subtrees
	size := 0
	for _, child := range ps.children {
		size += child.Size()
	}
	if size == 0 {
		ps.children = []Node{EmptyNode{}}
		ps.mid, ps.left, ps.right = 0, nil, nil
		return
	} else if size == 1 {
		idx := -1
		for i, child := range ps.children {
			if child.Size() > 0 {
				idx = i
				break
			}
		}
		ps.children = []Node{ps.children[idx]}
		ps.mid, ps.left, ps.right = 0, nil, nil
		return
	}

	// Handle degenerate case: only 1 subtree remains
	if len(ps.children) == 1 {
		ps.mid, ps.left, ps.right = 0, nil, nil
		return
	}

	// Set prescribed midpoint, balance left and right children recursively
	mid := len(ps.children) / 2

	ps.mid = mid
	ps.left = &parentState{children: ps.children[:mid]}
	ps.left.fastBalance()
	ps.right = &parentState{children: ps.children[mid:]}
	ps.right.fastBalance()
}

// balance uses an optimization algorithm to find the "best" binary search
// tree and then organizes the subtrees according to that.
func (ps *parentState) balance() {
	// Collect the size of each subtree into a slice
	sizes := make([]int, 0)
	for _, child := range ps.children {
		sizes = append(sizes, child.Size())
	}
	if sum(sizes, 0, len(sizes)-1) <= 100 {
		ps.fastBalance()
		return
	}

	ps.innerBalance(optimalTree(sizes), 0)
}

func (ps *parentState) innerBalance(tree [][]midpoint, offset int) {
	root := tree[offset][offset+len(ps.children)-1]

	// Handle degenerate cases: only 0 or 1 leaves among all subtrees
	if root.weight == 0 {
		ps.children = []Node{EmptyNode{}}
		ps.mid, ps.left, ps.right = 0, nil, nil
		return
	} else if root.weight == 1 {
		idx := -1
		for i, child := range ps.children {
			if child.Size() > 0 {
				idx = i
				break
			}
		}
		ps.children = []Node{ps.children[idx]}
		ps.mid, ps.left, ps.right = 0, nil, nil
		return
	}

	// Handle degenerate case: only 1 subtree remains
	if len(ps.children) == 1 {
		ps.mid, ps.left, ps.right = 0, nil, nil
		return
	}

	// Set prescribed midpoint, balance left and right children recursively
	ps.mid = root.val
	ps.left = &parentState{children: ps.children[:root.val]}
	ps.left.innerBalance(tree, offset)
	ps.right = &parentState{children: ps.children[root.val:]}
	ps.right.innerBalance(tree, offset+root.val)
}

// value returns the hash of the parent node represented by ps.
func (ps *parentState) value(offset int, ws wordSlice) []byte {
	if len(ps.children) == 1 {
		return ps.children[0].innerValue(ws)
	}

	mid := ws.midpoint(offset + ps.mid)
	left := ps.left.value(offset, ws)
	right := ps.right.value(offset+ps.mid, ws)

	buf := make([]byte, 2+len(left)+len(right))
	buf[0] = 0x02
	buf[1] = mid
	copy(buf[2:], left)
	copy(buf[2+len(left):], right)

	h := sha256.Sum256(buf)
	return h[:]
}

// search populates the SearchResult `sr` with the midpoints and copath values
// of a search for subtree `i`.
func (ps *parentState) search(i int, sr *SearchResult, offset int, ws wordSlice) {
	if len(ps.children) == 1 {
		return
	}
	sr.Midpoints = append(sr.Midpoints, ws.midpoint(offset+ps.mid))
	if i < ps.mid {
		sr.Copath = append(sr.Copath, ps.right.value(offset+ps.mid, ws))
		ps.left.search(i, sr, offset, ws)
	} else {
		sr.Copath = append(sr.Copath, ps.left.value(offset, ws))
		ps.right.search(i-ps.mid, sr, offset+ps.mid, ws)
	}
}

// getWord breaks `value` into sections of `WordSize` bits and returns the
// requested one.
func getWord(value []byte, depth int) byte {
	pos := WordSize * depth
	b, s := pos/8, 8-WordSize-(pos%8)
	mask := byte((int(1) << WordSize) - 1)

	if b >= len(value) {
		return 0
	}
	return (value[b] >> s) & mask
}

// wordSlice contains the fully-specified words of a search key.
type wordSlice []byte

// midpoint returns the midpoint byte corresponding to a `parentState.mid` equal
// to `offset`.
func (ws wordSlice) midpoint(offset int) byte {
	depth := len(ws)
	words := 8 / WordSize
	pos := depth % words

	out := byte(0)
	for i := 0; i < words; i++ {
		out = out << WordSize
		if i < pos {
			out += ws[depth-pos+i]
		} else if i == pos {
			out += byte(offset)
		}
	}
	return out
}

func insert(node Node, leaf LeafNode, ws wordSlice) Node {
	switch n := node.(type) {
	case EmptyNode:
		return leaf

	case LeafNode:
		// Create a new parent with the existing leaf one level down.
		children := make([]Node, 1<<WordSize)
		for i := range children {
			children[i] = EmptyNode{}
		}
		i := getWord(n.key, len(ws))
		children[i] = n

		// Add the new value to the tree.
		j := getWord(leaf.key, len(ws))
		children[j] = insert(children[j], leaf, append(ws, j))

		pn := &ParentNode{state: &parentState{children: children}}
		pn.state.fastBalance()
		pn.size = 2

		return pn

	case *ParentNode:
		children := make([]Node, 1<<WordSize)
		if len(children) != len(n.state.children) {
			panic("unexpected condition")
		}
		copy(children, n.state.children)

		i := getWord(leaf.key, len(ws))
		children[i] = insert(children[i], leaf, append(ws, i))

		pn := &ParentNode{state: &parentState{children: children}}
		pn.state.fastBalance()
		pn.size = n.size + 1

		return pn

	default:
		panic("unknown node type")
	}
}

func search(key []byte, sr *SearchResult, node Node, ws wordSlice) {
	switch n := node.(type) {
	case EmptyNode:
		sr.Leaf = n
		return

	case LeafNode:
		sr.Leaf = n
		return

	case *ParentNode:
		i := getWord(key, len(ws))
		n.state.search(int(i), sr, 0, ws)
		search(key, sr, n.state.children[i], append(ws, i))
	}
}

// Tree represents the current state of a prefix tree.
type Tree struct {
	root Node
}

func NewTree() *Tree {
	return &Tree{root: EmptyNode{}}
}

// Insert adds a new key-value pair to the prefix tree.
func (t *Tree) Insert(key, value []byte) error {
	if len(value) != 32 {
		return errors.New("value is incorrect length")
	}
	t.root = insert(t.root, LeafNode{key: key, value: value}, nil)
	return nil
}

type SearchResult struct {
	Midpoints []byte
	Copath    [][]byte
	Leaf      Node
}

// Search returns a search proof for a given key.
func (t *Tree) Search(key []byte) (*SearchResult, error) {
	sr := &SearchResult{}
	search(key, sr, t.root, nil)
	return sr, nil
}
