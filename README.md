Minesweeper

- Saat mulai, masukkan:
  - Ukuran grid (n) → papan n x n
  - Jumlah mine (m) → harus lebih kecil dari n²
- Input langkah pakai format: row, col
  - Contoh: 2, 3
  - Indeks mulai dari 0 sampai n-1
- Simbol di papan:
  - # = belum dibuka
  - - = mine (muncul ketika game berakhir/reveal semua)
  - 0–8 = jumlah mine di 8 kotak tetangga
- Aturan:
  - Membuka sel mine → kalah
  - Semua sel non-mine terbuka → menang
- Jika sel yang dibuka bernilai 0, area kosong yang saling terhubung serta angka di tepinya akan terbuka otomatis (flood-fill).
- Ketik q kapan saja untuk keluar.
