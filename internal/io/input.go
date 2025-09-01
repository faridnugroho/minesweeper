package io

import (
	stdio "bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var reader = stdio.NewReader(os.Stdin)

// Minta bilangan bulat dalam rentang [min..max]. Ketik 'q' untuk keluar.
func AskInt(prompt string, min, max int) (int, error) {
	for {
		fmt.Print(prompt)
		line, err := reader.ReadString('\n')
		if err != nil {
			return 0, err
		}
		line = strings.TrimSpace(line)
		if line == "q" || line == "Q" {
			return 0, errors.New("quit")
		}
		v, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("Masukan harus berupa bilangan bulat.")
			continue
		}
		if v < min || v > max {
			fmt.Printf("Nilai harus di antara %d dan %d.\n", min, max)
			continue
		}
		return v, nil
	}
}

// Baca koordinat langkah pemain: "row, col". Ketik 'q' untuk keluar.
func ReadMove(size int) (int, int, error) {
	for {
		fmt.Printf("Pilih sel (row, col) [0..%d] atau 'q' untuk keluar: ", size-1)
		line, err := reader.ReadString('\n')
		if err != nil {
			return 0, 0, err
		}
		line = strings.TrimSpace(line)
		if line == "q" || line == "Q" {
			return 0, 0, errors.New("quit")
		}

		parts := strings.Split(line, ",")
		if len(parts) != 2 {
			fmt.Println("Format harus: row, col (contoh: 2, 3).")
			continue
		}

		rStr := strings.TrimSpace(parts[0])
		cStr := strings.TrimSpace(parts[1])

		r, err1 := strconv.Atoi(rStr)
		c, err2 := strconv.Atoi(cStr)
		if err1 != nil || err2 != nil {
			fmt.Println("row dan col harus berupa bilangan bulat.")
			continue
		}
		if r < 0 || r >= size || c < 0 || c >= size {
			fmt.Printf("Koordinat di luar batas. Gunakan 0..%d.\n", size-1)
			continue
		}
		return r, c, nil
	}
}
