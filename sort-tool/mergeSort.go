package main

import(
	"fmt"
)

type MergeSort struct {
	Values []string
}

func (m *MergeSort) Input(s string) {
	m.Values = append(m.Values, s)
}

func (m *MergeSort) compareStrings(s1, s2 string) int {
	l1 := len(s1)
	l2 := len(s2)

	i := 0
	for i<l1 && i<l2 {
		if s1[i] < s2[i] {
			return -1
		} else if s1[i] > s2[i] {
			return 1
		}
		i++
	}
	
	if l1 < l2 {
		return -1
	} else if l1 > l2 {
		return 1
	}

	return 0
}


func (m *MergeSort) conqure(s1, e1 int, s2, e2 int) {
	i, j := s1, s2

	for i<e1 && j<e2 {
		ans := m.compareStrings(m.Values[i], m.Values[j])
		switch ans {
		case -1:
			i++
		case 1:
			m.Values[i], m.Values[j] = m.Values[j], m.Values[i]
			i++
		case 0:
			i++
			j++
		}
	}
}

/*
due to recursion stack overflow happens
func (m *MergeSort) divide(start int, end int) {
	if start >= end {
		return
	}

	mid := ((start+end) / 2)
	m.divide(start, mid-1)
	m.divide(mid, end)
	m.conqure(start, mid-1, mid, end)
}

*/

func (m *MergeSort) divide(n int) {
	if n <= 1 {
		return
	}
	step := 1
	
	for step < n {
		for i:=0; i<n; i+=2*step {
			mid := min(i+step, n)
			right := min(i+2*step, n)
			if i < mid {
				m.conqure(i, mid, mid, right)
			}
		}
		step *= 2
	}
}

func (m *MergeSort) PrintSortedArray() {
	for _, line := range m.Values {
		fmt.Println(line)
	}
}

func (m *MergeSort) Sort() {
	// m.divide(0, len(m.Values)-1)
	m.divide(len(m.Values))
	m.PrintSortedArray()
}
