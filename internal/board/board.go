package board

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

// Cell mewakili satu kotak di papan
type Cell struct {
	HasMine  bool // ada mine?
	Revealed bool // sudah dibuka?
	Adjacent int  // jumlah mine di 8 tetangga (0..8), -1 kalau mine
}

// Board mewakili papan Minesweeper
type Board struct {
	Size  int
	Mines int
	Grid  [][]Cell
}

// New membuat papan n x n dengan m mine (acak tanpa duplikasi)
func New(size, mines int) (*Board, error) {
	if size <= 1 {
		return nil, errors.New("size harus > 1")
	}
	if mines <= 0 {
		return nil, errors.New("jumlah mine harus > 0")
	}
	if mines >= size*size {
		return nil, errors.New("jumlah mine harus < n^2")
	}

	b := &Board{
		Size:  size,
		Mines: mines,
		Grid:  make([][]Cell, size),
	}
	for i := 0; i < size; i++ {
		b.Grid[i] = make([]Cell, size)
	}

	b.placeMines()
	b.computeAdjacency()
	return b, nil
}

// InBounds cek koordinat masih di dalam papan
func (b *Board) InBounds(r, c int) bool {
	return r >= 0 && r < b.Size && c >= 0 && c < b.Size
}

// sebar mine acak tanpa duplikasi
func (b *Board) placeMines() {
	rand.Seed(time.Now().UnixNano())

	total := b.Size * b.Size
	used := make(map[int]struct{}, b.Mines)

	for len(used) < b.Mines {
		idx := rand.Intn(total)
		if _, ok := used[idx]; ok {
			continue
		}
		used[idx] = struct{}{}
		r := idx / b.Size
		c := idx % b.Size
		b.Grid[r][c].HasMine = true
	}
}

// helper iterasi 8 tetangga
func (b *Board) ForNeighbors(r, c int, fn func(nr, nc int)) {
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			nr, nc := r+dr, c+dc
			if b.InBounds(nr, nc) {
				fn(nr, nc)
			}
		}
	}
}

// hitung angka tetangga untuk tiap sel non-mine
func (b *Board) computeAdjacency() {
	for r := 0; r < b.Size; r++ {
		for c := 0; c < b.Size; c++ {
			if b.Grid[r][c].HasMine {
				b.Grid[r][c].Adjacent = -1
				continue
			}
			count := 0
			b.ForNeighbors(r, c, func(nr, nc int) {
				if b.Grid[nr][nc].HasMine {
					count++
				}
			})
			b.Grid[r][c].Adjacent = count
		}
	}
}

// String (opsional) untuk debug agar kelihatan posisi mine & angka
func (b *Board) String() string {
	s := ""
	for r := 0; r < b.Size; r++ {
		for c := 0; c < b.Size; c++ {
			if b.Grid[r][c].HasMine {
				s += "* "
			} else {
				s += fmt.Sprintf("%d ", b.Grid[r][c].Adjacent)
			}
		}
		s += "\n"
	}
	return s
}
