package game

import "minesweeper/internal/board"

type Game struct {
	Board    *board.Board
	Revealed int  // jumlah sel non-mine yang sudah terbuka
	Over     bool // game selesai?
	Win      bool // menang?
}

func New(b *board.Board) *Game {
	return &Game{Board: b}
}

// Reveal membuka sel (r,c).
// return:
// - hitMine: true kalau kena mine (kalah)
// - already: true kalau sel sudah terbuka sebelumnya
func (g *Game) Reveal(r, c int) (hitMine bool, already bool) {
	if !g.Board.InBounds(r, c) {
		return false, false
	}

	cell := &g.Board.Grid[r][c]
	if cell.Revealed {
		return false, true
	}
	if cell.HasMine {
		cell.Revealed = true
		g.Over = true
		g.Win = false
		return true, false
	}

	// Flood fill area kosong (Adjacent == 0), atau buka single cell
	g.floodReveal(r, c)

	// Cek kemenangan
	totalNonMine := g.Board.Size*g.Board.Size - g.Board.Mines
	if g.Revealed == totalNonMine {
		g.Over = true
		g.Win = true
	}

	return false, false
}

type node struct{ r, c int }

func (g *Game) floodReveal(sr, sc int) {
	size := g.Board.Size
	visited := make([][]bool, size)
	for i := range visited {
		visited[i] = make([]bool, size)
	}

	q := []node{{sr, sc}}
	visited[sr][sc] = true

	for len(q) > 0 {
		cur := q[0]
		q = q[1:]

		cell := &g.Board.Grid[cur.r][cur.c]
		if !cell.Revealed {
			cell.Revealed = true
			if !cell.HasMine {
				g.Revealed++
			}
		}

		// Kalau angka 0, extend ke tetangga non-mine
		if !cell.HasMine && cell.Adjacent == 0 {
			g.Board.ForNeighbors(cur.r, cur.c, func(nr, nc int) {
				if visited[nr][nc] {
					return
				}
				n := &g.Board.Grid[nr][nc]
				if n.HasMine {
					return
				}
				visited[nr][nc] = true
				q = append(q, node{nr, nc})
			})
		}
	}
}
