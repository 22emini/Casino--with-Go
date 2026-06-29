# Casino with Go (Slot Machine Game)

A simple, interactive terminal-based slot machine game written in Go.

## Game Rules

1. **Starting Balance:** Every player starts with a balance of `$200`.
2. **Placing Bets:** On each turn, you can choose how much to bet up to your current balance.
   - Enter `0` to quit the game and cash out.
3. **Symbols and Multipliers:**
   - **A** (Count: 4, Multiplier: 20x)
   - **B** (Count: 7, Multiplier: 15x)
   - **C** (Count: 15, Multiplier: 10x)
   - **D** (Count: 20, Multiplier: 15x)
4. **Winning:** The slot machine spins a 3x3 grid. If any row contains three identical symbols, you win that line. Your payout is the sum of the line multipliers multiplied by your bet amount.

---

## Project Structure

- **[main.go](main.go)**: Houses the main game loop, initialization settings, win verification (`checkWin`), and balance tracking.
- **[spin.go](spin.go)**: Handles generation of the symbols array, random numbers, and grid generation (`GetSpin` and `PrintSpin`).
- **[utils.go](utils.go)**: Handles name input and robust numeric bet input (handling errors and clearing standard input buffer to prevent infinite loops).
- **[go.mod](go.mod)**: Standard Go module initialization file.

---

## How to Run

Since the Go module is initialized (`casino`), you can run the entire program using:

```bash
go run .
```

Alternatively, you can run it by compiling the source files explicitly:

```bash
go run main.go utils.go spin.go
```

## Features and Bug Fixes Included

- **Safe Scanner Inputs**: Fixed a standard terminal issue in Go where entering non-numeric characters for bets caused infinite loops.
- **Cleaned Package Architecture**: Standardized capital-cased function exports between files and removed redundant helper functions.
