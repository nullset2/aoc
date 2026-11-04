package main

import (
	"encoding/json"
	"fmt"

	"github.com/nullset2/aoc/aoc"
)

var G = 0.0

func traverseJSON(data interface{}, indent string) {
	switch v := data.(type) {
	case map[string]interface{}:
		for _, value := range v {
			traverseJSON(value, indent+"    ")
		}
	case []interface{}:
		for _, value := range v {
			traverseJSON(value, indent+"    ")
		}
	case float64:
		fmt.Printf("%sNumber: %f\n", indent, v)
		G += v
	}
}

func main() {
	var dat map[string]interface{}
	bytes := aoc.MustReadFile("input.txt")
	if err := json.Unmarshal(bytes, &dat); err != nil {
		panic(err)
	}
	traverseJSON(dat, "")
	fmt.Println(G)
}
