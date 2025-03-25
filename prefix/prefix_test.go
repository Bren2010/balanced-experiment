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

func balanceNode(node Node) {
	switch n := node.(type) {
	case *ParentNode:
		n.state.balance()
		n.value = n.state.value()

		for _, child := range n.state.children {
			balanceNode(child)
		}
	}
}

func TestAverageBalance(t *testing.T) {
	tree := NewTree()

	for i := 0; i < 1<<16; i++ {
		key, value := make([]byte, 32), make([]byte, 32)
		rand.Read(key)

		if err := tree.Insert(key, value); err != nil {
			panic(err)
		}
	}

	printDepths(tree)
	fmt.Println("---")
	balanceNode(tree.root)
	printDepths(tree)
}
