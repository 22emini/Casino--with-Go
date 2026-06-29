package main

import  "fmt"



func GetName() string {
	name := ""
	fmt.Println("Welcome to Tims's Casino")
	fmt.Printf("Enter your Name:")
	_, err := fmt.Scanln(&name)
	if err != nil {
		return ""
	}

	fmt.Printf(" welcome %s, Lets play \n", name)
	return name
}

func GetBet(balance uint) uint {
	var bet uint
	for {
		fmt.Printf("Enter your bet , or 0 to quit (balance = $%d) :", balance)
		_, err := fmt.Scan(&bet)
		if err != nil {
			fmt.Println("Invalid input. Please enter a valid positive number.")
			// Clear the invalid input from the buffer
			var discard string
			fmt.Scanln(&discard)
			continue
		}
		if bet > balance {
			fmt.Println("You cannot bet more than your balance")
		} else {
			break
		}
	}
	return bet
}