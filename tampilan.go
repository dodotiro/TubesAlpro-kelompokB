package main

import "fmt"

func tampilkanMenu() {
	fmt.Println("\n========================================")
	fmt.Println("     SISTEM PERPUSTAKAAN & DENDA")
	fmt.Println("========================================")
	fmt.Println("Batas pinjam : 7 hari")
	fmt.Println("Denda        : Rp 1000/buku/hari")
	fmt.Println("Maks denda   : Rp 50000/buku")
	fmt.Println("----------------------------------------")
	fmt.Println("1. Input Peminjam Baru")
	fmt.Println("2. Daftar Peminjam")
	fmt.Println("3. Total Denda Peminjam")
	fmt.Println("4. Riwayat Peminjam")
	fmt.Println("5. Cari Peminjam")
	fmt.Println("6. Urutkan Data Peminjam")
	fmt.Println("0. Keluar")
	fmt.Println("----------------------------------------")
}

func statusTeks(terlambat bool) string {
	if terlambat {
		return "Terlambat"
	}
	return "Tepat Waktu"
}

func cetakData(judul string, data arrPeminjam, n int) {
	fmt.Println("\n=== " + judul + " ===")
	if n == 0 {
		fmt.Println("Belum ada data peminjam.")
		return
	}
	fmt.Println("No | ID | Nama | Buku | Pinjam | Terlambat | Denda/Buku | Total Denda | Status")
	for i := 0; i < n; i++ {
		fmt.Printf("%d | %d | %s | %d | %d hari | %d hari | Rp %d | Rp %d | %s\n",
			i+1, data[i].id, data[i].nama, data[i].jumlahBuku, data[i].lamaPinjam,
			data[i].hariTerlambat, data[i].dendaPerBuku, data[i].totalDenda,
			statusTeks(data[i].terlambat))
	}
}

func tampilkanDaftarPeminjam(daftar arrPeminjam, n int) {
	cetakData("DAFTAR PEMINJAM", daftar, n)
}

func tampilkanTotalDenda(daftar arrPeminjam, n int) {
	cetakData("TOTAL DENDA & REKAP KESELURUHAN", daftar, n)
	if n == 0 {
		return
	}

	var terlambat, tepatWaktu, totalDenda int
	for i := 0; i < n; i++ {
		if daftar[i].terlambat {
			terlambat++
		} else {
			tepatWaktu++
		}
		totalDenda = totalDenda + daftar[i].totalDenda
	}

	fmt.Println("\n--- Rekap Keseluruhan ---")
	fmt.Println("Total peminjam        :", n)
	fmt.Println("Peminjam tepat waktu  :", tepatWaktu)
	fmt.Println("Peminjam terlambat    :", terlambat)
	fmt.Println("Total akumulasi denda : Rp", totalDenda)
}

func tampilkanRiwayatPeminjam(riwayat arrPeminjam, n int) {
	cetakData("RIWAYAT PEMINJAM", riwayat, n)
	if n > 0 {
		fmt.Println("Total transaksi tercatat:", n)
	}
}
