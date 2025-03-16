package main

import (
	"crypto/rand"
	"fmt"
)

var nodeCounter = 0

func getNodeId() int {
	id := nodeCounter
	nodeCounter++
	return id
}

func printState(state *parentState, parent *int) {
	// If this node has a parent, set prefix
	prefix := ""
	if parent != nil {
		prefix = fmt.Sprintf("%v -> ", *parent)
	}

	if len(state.children) == 1 {
		printNode(state.children[0], parent)
	} else if len(state.children) == 2 {
		id := getNodeId()
		fmt.Printf("%v%v\n", prefix, id)
		printNode(state.children[0], &id)
		printNode(state.children[1], &id)
	} else {
		id := getNodeId()
		fmt.Printf("%v%v\n", prefix, id)
		printState(state.left, &id)
		printState(state.right, &id)
	}
}

func printNode(n Node, parent *int) {
	// If this node has a parent, set prefix
	prefix := ""
	if parent != nil {
		prefix = fmt.Sprintf("%v -> ", *parent)
	}

	// Output node
	switch n := n.(type) {
	case EmptyNode:
		fmt.Printf("%vEmptyNode%v\n", prefix, getNodeId())

	case LeafNode:
		fmt.Printf("%vLeafNode%v\n", prefix, getNodeId())

	case *ParentNode:
		printState(n.state, parent)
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

func main() {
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
		panic(err)
	}

	value2 := make([]byte, 32)
	copy(value2, value)
	value2[31] ^= 1
	if err := tree.Insert(value2); err != nil {
		panic(err)
	}

	depths := depthNode(tree.root, 0)
	fmt.Println(depths)

	// collated := make(map[int]int)
	// for _, depth := range depthNode(tree.root, 0) {
	// 	collated[depth] += 1
	// }
	// for depth, count := range collated {
	// 	fmt.Printf("%v\t%v\n", depth, count)
	// }

	// fmt.Println(tree.root.Size())

	// fmt.Printf("digraph {\n")
	// printNode(tree.root, nil)
	// fmt.Printf("}\n")
}
