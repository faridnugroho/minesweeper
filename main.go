package main

import (
	"fmt"
	"os"

	"minesweeper/internal/board"
	"minesweeper/internal/game"
	inputio "minesweeper/internal/io"
	"minesweeper/internal/ui"
)

func main() {
	fmt.Println("=== Minesweeper (Console) ===")
	fmt.Print("Ketik 'q' kapan saja untuk keluar.\n\n")

	// Minta ukuran papan
	n, err := inputio.AskInt("Ukuran grid (n): ", 2, 50)
	if err != nil {
		if err.Error() == "quit" {
			fmt.Println("Keluar.")
			return
		}
		fail(err)
	}

	// Minta jumlah mine
	maxMines := n*n - 1
	m, err := inputio.AskInt(fmt.Sprintf("Jumlah mine (1..%d): ", maxMines), 1, maxMines)
	if err != nil {
		if err.Error() == "quit" {
			fmt.Println("Keluar.")
			return
		}
		fail(err)
	}

	// Inisialisasi board & game
	b, err := board.New(n, m)
	if err != nil {
		fail(err)
	}
	g := game.New(b)

	// Loop permainan
	for !g.Over {
		ui.PrintBoard(b, false)

		r, c, err := inputio.ReadMove(n)
		if err != nil {
			if err.Error() == "quit" {
				fmt.Println("Keluar.")
				return
			}
			fail(err)
		}

		hitMine, already := g.Reveal(r, c)
		if already {
			fmt.Print("Sel tersebut sudah terbuka. Pilih sel lain.\n\n")
			continue
		}
		if hitMine {
			fmt.Println("\n💥 BOOM! Kamu membuka mine.")
			ui.PrintBoard(b, true)
			fmt.Println("Game Over. Coba lagi!")
			return
		}
	}

	// Menang
	if g.Win {
		ui.PrintBoard(b, true)
		fmt.Println("🎉 Selamat! Kamu membuka semua sel non-mine.")
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "Error:", err)
	os.Exit(1)
}
