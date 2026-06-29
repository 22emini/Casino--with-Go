package main

import "fmt"




func checkWin(spin [][]string, multipliers map[string]uint) []uint {
	lines := []uint{}
	for _, row := range spin {
		win := true
		checkSymbol := row[0]
		for _, symbol := range row[1:] {
			if checkSymbol != symbol {
				win = false
				break
			}
		}
		if win {
			lines = append(lines, multipliers[checkSymbol])
		} else {
			lines = append(lines, 0)
		}
	}
	return lines
}

func main() {

	symbols := map[string]uint{
		"A": 4,
		"B": 7,
		"C": 15,
		"D": 20,
	}
	multipliers := map[string]uint{
		"A": 20,
		"B": 15,
		"C": 10,
		"D": 15,
	}

	symbolArr := GenerateSymbolArray(symbols)
	
	var balance uint = 200

	GetName()
	for balance > 0 {
		bet := GetBet(balance)
		if bet == 0 {
			break
		}
		balance -= bet
		spin := GetSpin(symbolArr, 3, 3)
		PrintSpin(spin)
		winningLines := checkWin(spin, multipliers)

		winCount := 0
		var totalWin uint = 0
		for _, win := range winningLines {
			if win > 0 {
				winCount++
				totalWin += win
			}
		}
		fmt.Printf("you win %d lines \n", winCount)
		if totalWin > 0 {
			actualWin := totalWin * bet
			balance += actualWin
			fmt.Printf("You won $%d!\n", actualWin)
		}
	}
	fmt.Printf("you leave with $%d. \n", balance)
}
