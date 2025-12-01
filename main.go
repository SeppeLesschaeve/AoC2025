package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func positiveMod(a, b int) int {
	return (a%b + b) % b
} //TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>
	s := "gopher"
	fmt.Printf("Hello and welcome, %s!\n", s)
	b, err := os.ReadFile("input01.txt")
	if err != nil {
		panic(err)
	}
	str := string(b)
	commands := strings.Split(str, "\n")
	pos1 := 50
	pos2 := 50
	zeroes := 0
	clicks := 0
	for _, command := range commands {
		i, err := strconv.Atoi(command[1:])
		if err != nil {
			panic(err)
		}
		if command[0] == 'L' {
			pos1 -= i
		} else if command[0] == 'R' {
			pos1 += i
		}
		for range i {
			if command[0] == 'L' {
				pos2++
			} else if command[0] == 'R' {
				pos2--
			}
			if pos2 == 100 {
				pos2 = 0
			} else if pos2 < 0 {
				pos2 = 99
			}
			if pos2 == 0 {
				clicks++
			}
		}
		pos1 = positiveMod(pos1, 100)
		if pos1 == 0 {
			zeroes++
		}
	}
	fmt.Println(pos1)
	fmt.Println(zeroes)
	fmt.Println(clicks)
}
