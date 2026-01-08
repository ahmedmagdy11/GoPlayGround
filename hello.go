package main

import (
	"fmt"
)

type vertex struct {
	x int
	y int
}

func main() {
	v := vertex{1, 2}
	p := &v
	p.x = 2
	fmt.Println("something")

}
