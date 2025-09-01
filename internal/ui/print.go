package ui

import (
	"fmt"
	"minesweeper/internal/board"
)

// Jika revealAll = true, tampilkan seluruh isi papan (tanpa '#').
func PrintBoard(b *board.Board, revealAll bool) {
	// header kolom
	fmt.Print("    ")
	for c := 0; c < b.Size; c++ {
		fmt.Printf("%2d ", c)
	}
	fmt.Println()

	// garis atas
	fmt.Print("    ")
	for c := 0; c < b.Size; c++ {
		fmt.Print("---")
	}
	fmt.Println()

	for r := 0; r < b.Size; r++ {
		fmt.Printf("%2d |", r)
		for c := 0; c < b.Size; c++ {
			cell := b.Grid[r][c]
			ch := "#"

			if revealAll {
				if cell.HasMine {
					ch = "*"
				} else {
					ch = fmt.Sprintf("%d", cell.Adjacent)
				}
			} else if cell.Revealed {
				if cell.HasMine {
					ch = "*"
				} else {
					ch = fmt.Sprintf("%d", cell.Adjacent)
				}
			}

			fmt.Printf(" %s ", ch)
		}
		fmt.Println()
	}
	fmt.Println()
}
