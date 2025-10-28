package prefix2

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
)

func depthNode(node Node, depth int) []int {
	switch n := node.(type) {
	case LeafNode:
		return []int{depth}
	case *ParentNode:
		return append(depthNode(n.left, depth+1), depthNode(n.right, depth+1)...)
	default:
		panic("unreachable")
	}
}

func fixed(lower, upper []byte) int {
	if lower == nil && upper == nil {
		return 0
	} else if upper == nil { // Lower bound but no upper bound.
		c := 0
		for i := 0; ; i++ {
			if lower[i] == 255 {
				c++
			} else {
				break
			}
		}
		return c
	}

	// Subtract 1 from upper.
	upperMinus1 := make([]byte, len(upper))
	copy(upperMinus1, upper)
	for i := len(upperMinus1) - 1; i >= 0; i-- {
		if upperMinus1[i] == 0 {
			if i == 0 {
				panic("unexpected condition")
			}
			upperMinus1[i] = 0xff
		} else {
			upperMinus1[i] -= 1
			break
		}
	}

	c := 0
	for i := 0; ; i++ {
		l, u := byte(0), byte(0xff)
		if i < len(lower) {
			l = lower[i]
		}
		if i < len(upperMinus1) {
			u = upperMinus1[i]
		}

		if l == u {
			c++
		} else {
			break
		}
	}
	return c
}

func balanceSize(node Node, size int, lower, upper []byte) []int {
	switch n := node.(type) {
	case LeafNode:
		return []int{size}
	case *ParentNode:
		s := size + 1 + len(n.mid) - fixed(lower, upper)
		return append(
			balanceSize(n.left, s, lower, n.mid),
			balanceSize(n.right, s, n.mid, upper)...,
		)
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

func TestTree(t *testing.T) {
	data, err := os.ReadFile("../domains.csv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")

	names := make([]string, 0)
	for _, line := range lines {
		if line == "domain" || line == "" {
			continue
		}
		parts := strings.Split(line, ".")
		slices.Reverse(parts)
		reversed := strings.Join(parts, ".") + "."

		names = append(names, reversed)
	}
	sort.Strings(names)

	tree := NewTree(names)
	fmt.Printf("%x\n", tree.root.Value())
	fmt.Println(string(tree.root.(*ParentNode).mid))
	fmt.Println(string(tree.root.(*ParentNode).left.(*ParentNode).mid))
	fmt.Println(string(tree.root.(*ParentNode).right.(*ParentNode).mid))
	printDepths(tree)

	sizes := balanceSize(tree.root, 0, nil, nil)
	total := 0
	for _, size := range sizes {
		total += size - 1
	}
	fmt.Println(total/len(sizes), len(sizes), len(names))
}
