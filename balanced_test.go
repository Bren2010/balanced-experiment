package main

import (
	"crypto/rand"
	"fmt"
	"strings"
	"testing"
)

func printState(state *parentState, depth int) {
	prefix := strings.Repeat("\t", depth)

	if len(state.children) == 1 {
		printNode(state.children[0], depth)
	} else if len(state.children) == 2 {
		printNode(state.children[0], depth+1)
		fmt.Printf("%v%v\n", prefix, state.mid)
		printNode(state.children[1], depth+1)
	} else {
		printState(state.left, depth+1)
		fmt.Printf("%v%v\n", prefix, state.mid)
		printState(state.right, depth+1)
	}
}

func printNode(n Node, depth int) {
	prefix := strings.Repeat("\t", depth)

	switch n := n.(type) {
	case EmptyNode:
		fmt.Printf("%vEmptyNode\n", prefix)

	case LeafNode:
		fmt.Printf("%vLeafNode: %x\n", prefix, n.value)

	case *ParentNode:
		printState(n.state, depth)
	}
}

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

func TestTree(t *testing.T) {
	tree := NewTree()

	// for i := 0; i < 1<<16; i++ {
	// 	value := make([]byte, 32)
	// 	rand.Read(value)

	// 	if err := tree.Insert(value); err != nil {
	// 		t.Fatal(err)
	// 	}
	// }
	value := make([]byte, 32)
	rand.Read(value)
	if err := tree.Insert(value); err != nil {
		t.Fatal(err)
	}

	value2 := make([]byte, 32)
	copy(value2, value)
	value2[31] ^= 1
	if err := tree.Insert(value2); err != nil {
		t.Fatal(err)
	}

	depths := depthNode(tree.root, 0)
	fmt.Println(len(depths))

	collated := make(map[int]int)
	for _, depth := range depthNode(tree.root, 0) {
		collated[depth] += 1
	}
	for depth, count := range collated {
		fmt.Printf("%v\t%v\n", depth, count)
	}

	fmt.Println(tree.root.Size())
}
