package main

const NMAX int = 1000

type peminjam struct {
	id            int
	nama          string
	jumlahBuku    int
	lamaPinjam    int
	hariTerlambat int
	dendaPerBuku  int
	totalDenda    int
	terlambat     bool
}

type arrPeminjam [NMAX]peminjam
