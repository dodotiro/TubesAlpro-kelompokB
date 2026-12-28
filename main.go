package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var daftar, riwayat arrPeminjam
	var n int

	for {
		tampilkanMenu()
		fmt.Print("Pilih menu (0-6): ")
		pilihan := bacaPilihan(scanner)

		switch pilihan {
		case 1:
			inputPeminjam(scanner, &daftar, &riwayat, &n)
		case 2:
			tampilkanDaftarPeminjam(daftar, n)
		case 3:
			tampilkanTotalDenda(daftar, n)
		case 4:
			tampilkanRiwayatPeminjam(riwayat, n)
		case 5:
			cariPeminjam(scanner, daftar, n)
		case 6:
			urutkanPeminjam(&daftar, n)
		case 0:
			fmt.Println("Keluar dari program.")
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
