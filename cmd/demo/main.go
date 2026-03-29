package main

import "fmt"

func main() {

	m := map[string]string{
		"a": "b",
	}

	for k := range m {
		fmt.Println(k)
	}

}
