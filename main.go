package main

import (
	"crypto/rand"
	"fmt"
	"sort"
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
		fmt.Printf("%v [label=\"%b\"]\n", id, state.mid)
		fmt.Printf("%v%v\n", prefix, id)
		printNode(state.children[0], &id)
		printNode(state.children[1], &id)
	} else {
		id := getNodeId()
		fmt.Printf("%v [label=\"%b\"]", id, state.mid)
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
		id := getNodeId()
		fmt.Printf("%v [label=\"empty\"]\n", id)
		fmt.Printf("%v%v\n", prefix, id)

	case LeafNode:
		id := getNodeId()
		fmt.Printf("%v [label=\"%08b\"]\n", id, n.value[:1])
		fmt.Printf("%v%v\n", prefix, id)

	case *ParentNode:
		printState(n.state, parent)
	}
}

func printTree(tree *Tree) {
	fmt.Println("digraph {")
	printNode(tree.root, nil)
	fmt.Println("}")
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

func main() {
	tree := NewTree()

	// for i := 0; i < 1<<16; i++ {
	// 	value := make([]byte, 32)
	// 	rand.Read(value)

	// 	if err := tree.Insert(value); err != nil {
	// 		panic(err)
	// 	}
	// }
	// printDepths(tree)
	// fmt.Println("---")
	// balanceNode(tree.root)
	// printDepths(tree)

	value := make([]byte, 32)
	rand.Read(value)
	if err := tree.Insert(value); err != nil {
		panic(err)
	}

	value2 := make([]byte, 32)
	rand.Read(value2)
	if err := tree.Insert(value2); err != nil {
		panic(err)
	}

	printDepths(tree)
	fmt.Println("--")
	balanceNode(tree.root)
	printDepths(tree)
	printTree(tree)
}
