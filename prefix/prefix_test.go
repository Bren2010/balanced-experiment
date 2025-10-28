package prefix

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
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

func balanceNode(node Node, ws wordSlice) {
	switch n := node.(type) {
	case *ParentNode:
		n.state.balance()
		n.value = n.state.value(0, ws)

		for i, child := range n.state.children {
			balanceNode(child, append(ws, byte(i)))
		}
	}
}

func TestAverageBalance(t *testing.T) {
	tree := NewTree()

	for i := 0; i < 1<<14; i++ {
		key, value := make([]byte, 32), make([]byte, 32)
		rand.Read(key)
		if err := tree.Insert(key, value); err != nil {
			t.Fatal(err)
		}
	}

	balanceNode(tree.root, nil)
	printDepths(tree)
}

func TestWorstBalance(t *testing.T) {
	tree := NewTree()

	key1, value1 := make([]byte, 32), make([]byte, 32)
	rand.Read(key1)
	if err := tree.Insert(key1, value1); err != nil {
		t.Fatal(err)
	}

	key2, value2 := make([]byte, 32), make([]byte, 32)
	copy(key2, key1)
	key2[31] ^= 1
	if err := tree.Insert(key2, value2); err != nil {
		t.Fatal(err)
	}

	balanceNode(tree.root, nil)
	printDepths(tree)
}

func TestSearch(t *testing.T) {
	tree := NewTree()

	for i := 0; i < 1<<8; i++ {
		key, value := make([]byte, 32), make([]byte, 32)
		rand.Read(key)
		if err := tree.Insert(key, value); err != nil {
			t.Fatal(err)
		}
	}

	key, value := make([]byte, 32), make([]byte, 32)
	rand.Read(key)
	rand.Read(value)
	if err := tree.Insert(key, value); err != nil {
		t.Fatal(err)
	}
	root := tree.root.Value()

	sr, err := tree.Search(key)
	if err != nil {
		t.Fatal(err)
	} else if !bytes.Equal(key, sr.Leaf.(LeafNode).key) {
		t.Fatal("expected leaf not returned")
	} else if !bytes.Equal(value, sr.Leaf.(LeafNode).value) {
		t.Fatal("expected leaf not returned")
	}
	cand, err := EvaluateResult(key, sr)
	if err != nil {
		t.Fatal(err)
	} else if !bytes.Equal(root, cand) {
		t.Fatal("root comparison failed")
	}
}

func TestTopMillion(t *testing.T) {
	data, err := os.ReadFile("../domains.csv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")

	tree := NewTree()

	for _, line := range lines {
		if line == "domain" || line == "" {
			continue
		}
		parts := strings.Split(line, ".")
		slices.Reverse(parts)
		reversed := strings.Join(parts, ".") + "."

		value := make([]byte, 32)
		if err := tree.Insert([]byte(reversed), value); err != nil {
			t.Fatal(err)
		}
	}
	fmt.Println("done")
	fmt.Printf("%x\n", tree.root.Value())
	balanceNode(tree.root, nil)
	fmt.Println("balanced")
	printDepths(tree)
	fmt.Printf("%x\n", tree.root.Value())
}
