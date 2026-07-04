package main

import (
	"fmt"
	"math/rand/v2"
)

const enterChoice = "Enter your choice: "

func main() {
	fmt.Println(`Welcome to the Number Guessing Game!
	I'm thinking of a number between 1 and 100.
	You will get the chances to guess the correct number as per the difficult level.
	
	Please select the difficulty level:
	1. Easy (10 chances)
	2. Medium (5 chances)
	3. Hard (3 chances)`)
	var n int
	fmt.Println(enterChoice)
	fmt.Scan(&n)
	switch n {
	case 1:
		fmt.Println("Great! You have selected the Easy difficulty level. Let's start the game!")
		randomno(10)
	case 2:
		fmt.Println("Great! You have selected the Medium difficulty level. Let's start the game!")
		randomno(5)
	case 3:
		fmt.Println("Great! You have selected the Hard difficulty level. Let's start the game!")
		randomno(3)
	default:
		fmt.Println("oh no!!, Wrong Input.")
	}
}

func randomno(chance int) {
	randomnumber := rand.IntN(100) + 1
	var num int
	fmt.Println(enterChoice)
	fmt.Scan(&num)
	for i := 1; i < chance; i++ {
		if num == randomnumber {
			fmt.Printf("Congratulations! You guessed the correct number in %d attempts.", chance)
			break
		} else if num > randomnumber {
			fmt.Printf("Incorrect! The number is less than %d.\n", num)
		} else {
			fmt.Printf("Incorrect! The number is greater than %d.\n", num)
		}
		fmt.Println(enterChoice)
		fmt.Scan(&num)
	}
	fmt.Printf("The correct number is %d\n", randomnumber)
}
