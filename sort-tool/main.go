package main

import(
	"os"
)

func main() {
	var args = os.Args[1:]
	process(args)
}

func process(args []string) {
	i := 0
	switch args[i] {
	case "-u":
		var algo SortAlgos = &MergeSort{Values: []string{}}
		var reader SimpleReader = SimpleReader{}
		reader.simpleReadFile(algo, args[i+1])
		algo.Sort()
	default:
		var algo SortAlgos = &MergeSort{Values: []string{}}
		var reader SimpleReader = SimpleReader{}
		reader.simpleReadFile(algo, args[i])
		algo.Sort()
	}
}

type SortAlgos interface{
	Input(string)
	Sort()
}


func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
