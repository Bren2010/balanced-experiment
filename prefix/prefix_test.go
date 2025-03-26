package prefix

import (
	"crypto/rand"
	"fmt"
	"sort"
	"testing"
)

func depthState(state *parentState, depth int) []int {
	if len(state.children) == 1 {
		return depthNode(state.children[0], depth)
	} else if len(state.children) == 2 {
		return append(
			depthNode(state.children[0], depth+1),
			depthNode(state.children[1], depth+1)...,
		)
	} else {
		return append(
			depthState(state.left, depth+1),
			depthState(state.right, depth+1)...,
		)
	}
}

func depthNode(node Node, depth int) []int {
	switch n := node.(type) {
	case EmptyNode:
		return nil
	case LeafNode:
		return []int{depth}
	case *ParentNode:
		return depthState(n.state, depth)
	default:
		panic("unreachable")
	}
}

func printDepths(tree *Tree) {
	collated := make(map[int]int)
	for _, depth := range depthNode(tree.root, 0) {
		collated[depth] += 1
	}

	depths := make([]int, 0)
	for depth := range collated {
		depths = append(depths, depth)
	}
	sort.Ints(depths)

	for _, depth := range depths {
		fmt.Printf("%v\t%v\n", depth, collated[depth])
	}
}

func balanceNode(node Node, offset byte, depth int) {
	switch n := node.(type) {
	case *ParentNode:
		n.state.balance()
		n.value = n.state.value(offset)

		for i, child := range n.state.children {
			shift := 8 - WordSize*((depth+1)%(8/WordSize))
			if shift == 8 {
				balanceNode(child, 0, depth+1)
			} else {
				balanceNode(child, offset+byte(i<<shift), depth+1)
			}
		}
	}
}

func TestAverageBalance(t *testing.T) {
	tree := NewTree()

	for i := 0; i < 1<<14; i++ {
		key, value := make([]byte, 32), make([]byte, 32)
		rand.Read(key)

		if err := tree.Insert(key, value); err != nil {
			panic(err)
		}
	}

	balanceNode(tree.root, 0, 0)
	printDepths(tree)
}

func TestWorstBalance(t *testing.T) {
	tree := NewTree()

	key1, value1 := make([]byte, 32), make([]byte, 32)
	rand.Read(key1)
	if err := tree.Insert(key1, value1); err != nil {
		panic(err)
	}

	key2, value2 := make([]byte, 32), make([]byte, 32)
	copy(key2, key1)
	key2[31] ^= 1
	if err := tree.Insert(key2, value2); err != nil {
		panic(err)
	}

	balanceNode(tree.root, 0, 0)
	printDepths(tree)
}
