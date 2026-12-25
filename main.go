package main

import "fmt"

func wrap(s string) string {

	s = "[" + s + "]"

	return s
}

func main() {

	msg := "hi"

	for i := 0; i < 3; i++ {
		msg = wrap(msg)
	}

	fmt.Println(msg)
}
