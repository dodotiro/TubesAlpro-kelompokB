package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func bacaBaris(scanner *bufio.Scanner, teks *string) bool {
	if !scanner.Scan() {
		return false
	}
	*teks = strings.TrimSpace(scanner.Text())
	return true
}

func bacaTeks(scanner *bufio.Scanner, teks *string) bool {
	if !bacaBaris(scanner, teks) {
		return false
	}
	for *teks == "" {
		fmt.Print("Input tidak boleh kosong, ulangi: ")
		if !bacaBaris(scanner, teks) {
			return false
		}
	}
	return true
}

func bacaAngka(scanner *bufio.Scanner, maks int, angka *int) bool {
	var teks string
	for {
		if !bacaBaris(scanner, &teks) {
			return false
		}
		nilai, err := strconv.Atoi(teks)
		if err == nil && nilai > 0 && nilai <= maks {
			*angka = nilai
			return true
		}
		fmt.Printf("Masukkan angka 1 sampai %d: ", maks)
	}
}

func bacaPilihan(scanner *bufio.Scanner) int {
	var teks string
	if !bacaBaris(scanner, &teks) {
		return 0
	}
	pilihan, err := strconv.Atoi(teks)
	if err != nil {
		return -1
	}
	return pilihan
}

func inputPeminjam(scanner *bufio.Scanner, daftar *arrPeminjam, riwayat *arrPeminjam, n *int) {
	fmt.Println("\n=== INPUT PEMINJAM BARU ===")
	if *n >= NMAX {
		fmt.Println("Data peminjam sudah penuh.")
		return
	}

	maks := NMAX - *n
	if maks > 100 {
		maks = 100
	}
	var jumlahInput int
	fmt.Printf("Jumlah peminjam yang ingin diinput (1-%d): ", maks)
	if !bacaAngka(scanner, maks, &jumlahInput) {
		return
	}

	for i := 1; i <= jumlahInput; i++ {
		var nama string
		var jumlahBuku, lamaPinjam int
		var hariTerlambat, dendaBuku, totalDenda int
		var terlambat bool

		fmt.Printf("\nData Peminjam ke-%d\n", i)
		fmt.Print("Nama peminjam      : ")
		if !bacaTeks(scanner, &nama) {
			return
		}
		fmt.Print("Jumlah buku        : ")
		if !bacaAngka(scanner, 100, &jumlahBuku) {
			return
		}
		fmt.Print("Lama pinjam (hari) : ")
		if !bacaAngka(scanner, 3650, &lamaPinjam) {
			return
		}

		if lamaPinjam > 7 {
			hariTerlambat = lamaPinjam - 7
			terlambat = true
		}
		dendaBuku = hariTerlambat * 1000
		if dendaBuku > 50000 {
			dendaBuku = 50000
		}
		totalDenda = dendaBuku * jumlahBuku

		daftar[*n].id = *n + 1
		daftar[*n].nama = nama
		daftar[*n].jumlahBuku = jumlahBuku
		daftar[*n].lamaPinjam = lamaPinjam
		daftar[*n].hariTerlambat = hariTerlambat
		daftar[*n].dendaPerBuku = dendaBuku
		daftar[*n].totalDenda = totalDenda
		daftar[*n].terlambat = terlambat
		riwayat[*n] = daftar[*n]
		*n++

		fmt.Println("Status:", statusTeks(terlambat), "| Terlambat:", hariTerlambat, "hari | Denda/buku: Rp", dendaBuku, "| Total denda: Rp", totalDenda)
	}
}

func cariPeminjam(scanner *bufio.Scanner, daftar arrPeminjam, n int) {
	fmt.Println("\n=== CARI PEMINJAM ===")
	if n == 0 {
		fmt.Println("Belum ada data peminjam.")
		return
	}

	var kataKunci string
	fmt.Print("Masukkan nama peminjam yang dicari: ")
	if !bacaTeks(scanner, &kataKunci) {
		return
	}
	kataKunci = strings.ToLower(kataKunci)

	var hasil arrPeminjam
	var nHasil int
	for i := 0; i < n; i++ {
		if strings.Contains(strings.ToLower(daftar[i].nama), kataKunci) {
			hasil[nHasil] = daftar[i]
			nHasil++
		}
	}

	if nHasil == 0 {
		fmt.Println("Peminjam tidak ditemukan.")
	} else {
		cetakData("HASIL PENCARIAN PEMINJAM", hasil, nHasil)
	}
}

func urutkanPeminjam(daftar *arrPeminjam, n int) {
	fmt.Println("\n=== URUTKAN DATA PEMINJAM ===")
	if n == 0 {
		fmt.Println("Belum ada data peminjam.")
		return
	}

	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1-i; j++ {
			perluTukar := false
			if daftar[j].totalDenda < daftar[j+1].totalDenda {
				perluTukar = true
			} else if daftar[j].totalDenda == daftar[j+1].totalDenda && daftar[j].hariTerlambat < daftar[j+1].hariTerlambat {
				perluTukar = true
			}

			if perluTukar {
				temp := daftar[j]
				daftar[j] = daftar[j+1]
				daftar[j+1] = temp
			}
		}
	}

	cetakData("DAFTAR PEMINJAM (TERURUT DARI DENDA TERBESAR)", *daftar, n)
}
