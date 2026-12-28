# Program Perpustakaan & Perhitungan Denda

Program Go untuk mencatat peminjaman buku, menghitung keterlambatan dan denda, menampilkan daftar dan riwayat peminjam, mencari data peminjam, serta mengurutkan data berdasarkan denda terbesar.

## Aturan Program

| Ketentuan | Nilai |
| :--- | :--- |
| Kapasitas data | `NMAX = 1000` peminjam |
| Batas peminjaman | 7 hari |
| Denda | Rp 1.000 / buku / hari, dihitung mulai hari ke-8 (`lamaPinjam - 7`) |
| Maksimum denda per buku | Rp 50.000 |
| Total denda | `dendaPerBuku * jumlahBuku` |
| Batas jumlah peminjam sekali input | 1 sampai 100 (atau sisa kapasitas array) |
| Batas jumlah buku | 1 sampai 100 |
| Batas lama pinjam | 1 sampai 3650 hari |

## Struktur File

- `main.go` : inisialisasi `scanner`, array `daftar`, array `riwayat`, variabel `n`, dan perulangan menu utama.
- `tipe.go` : konstanta `NMAX`, struct `peminjam`, dan tipe array `arrPeminjam`.
- `proses.go` : fungsi input (`bacaBaris`, `bacaTeks`, `bacaAngka`, `bacaPilihan`), `inputPeminjam`, `cariPeminjam`, dan `urutkanPeminjam`.
- `tampilan.go` : `tampilkanMenu`, `statusTeks`, `cetakData`, `tampilkanDaftarPeminjam`, `tampilkanTotalDenda`, dan `tampilkanRiwayatPeminjam`.

## Tipe Data (`tipe.go`)

```go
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
```

- `peminjam` menyimpan semua informasi satu transaksi peminjaman.
- `arrPeminjam` adalah array statis berisi maksimal 1000 `peminjam`.
- Banyaknya data yang terisi dicatat di variabel `n`. Data valid berada di indeks `0` sampai `n-1`.

## Alur Utama (`main.go`)

1. Program membuat `scanner := bufio.NewScanner(os.Stdin)` untuk membaca input per baris.
2. Program menyiapkan `daftar` dan `riwayat` bertipe `arrPeminjam`, serta `n` bernilai awal 0.
3. Program masuk ke perulangan `for` tanpa kondisi berhenti.
4. Setiap perulangan memanggil `tampilkanMenu()`, lalu membaca pilihan menu dengan `bacaPilihan(scanner)`.
5. `switch pilihan` menjalankan fungsi sesuai menu yang dipilih.
6. Menu `0` mencetak "Keluar dari program." lalu `return` sehingga perulangan berhenti.

Fungsi yang mengubah data (`inputPeminjam`, `urutkanPeminjam`) dipanggil dengan alamat memori (`&daftar`, `&riwayat`, `&n`), sedangkan fungsi yang hanya membaca data (`tampilkanDaftarPeminjam`, `tampilkanTotalDenda`, `tampilkanRiwayatPeminjam`, `cariPeminjam`) dipanggil dengan nilai biasa.

## Fungsi Bantu Input (`proses.go`)

- `bacaBaris(scanner, &teks) bool`
  Membaca satu baris dengan `scanner.Scan()`, menyimpan hasilnya ke `teks` setelah `strings.TrimSpace`. Mengembalikan `false` jika input sudah habis.

- `bacaTeks(scanner, &teks) bool`
  Memanggil `bacaBaris`. Jika hasilnya kosong, program meminta input ulang sampai tidak kosong. Dipakai untuk membaca nama peminjam dan kata kunci pencarian.

- `bacaAngka(scanner, maks, &angka) bool`
  Membaca satu baris lalu mengubahnya menjadi angka dengan `strconv.Atoi`. Nilai diterima jika tidak error dan berada di rentang `1` sampai `maks`. Jika tidak valid, program menampilkan pesan dan mengulang pembacaan.

- `bacaPilihan(scanner) int`
  Membaca pilihan menu lalu mengubahnya ke angka. Jika bukan angka mengembalikan `-1` sehingga masuk ke `default` ("Pilihan tidak valid."). Jika input habis mengembalikan `0` sehingga program keluar.

## Penjelasan Setiap Menu

### Menu 1: Input Peminjam Baru

Fungsi: `inputPeminjam(scanner, &daftar, &riwayat, &n)`

Langkah di dalam fungsi:

1. Mengecek apakah `*n >= NMAX`. Jika sudah penuh, program menampilkan "Data peminjam sudah penuh." lalu kembali ke menu.
2. Menghitung batas input: `maks = NMAX - *n`, lalu jika `maks > 100` maka `maks = 100`.
3. Meminta jumlah peminjam yang akan diinput dan memvalidasinya dengan `bacaAngka(scanner, maks, &jumlahInput)`.
4. Melakukan perulangan `for i := 1; i <= jumlahInput; i++`. Untuk setiap peminjam:
   - Membaca `nama` dengan `bacaTeks`.
   - Membaca `jumlahBuku` dengan `bacaAngka` (maks 100).
   - Membaca `lamaPinjam` dengan `bacaAngka` (maks 3650).
   - Menghitung keterlambatan:
     - Jika `lamaPinjam > 7`, maka `hariTerlambat = lamaPinjam - 7` dan `terlambat = true`.
     - Jika tidak, `hariTerlambat = 0` dan `terlambat = false`.
   - Menghitung `dendaBuku = hariTerlambat * 1000`. Jika melebihi 50000, `dendaBuku` diubah menjadi 50000.
   - Menghitung `totalDenda = dendaBuku * jumlahBuku`.
   - Mengisi field `daftar[*n]` satu per satu: `id` diisi `*n + 1`, lalu `nama`, `jumlahBuku`, `lamaPinjam`, `hariTerlambat`, `dendaPerBuku`, `totalDenda`, dan `terlambat`.
   - Menyalin data ke riwayat: `riwayat[*n] = daftar[*n]`.
   - Menambah jumlah data: `*n++`.
   - Menampilkan ringkasan status, hari terlambat, denda per buku, dan total denda.

Contoh: 2 buku dipinjam 10 hari.

- Terlambat = 10 - 7 = 3 hari.
- Denda per buku = 3 x Rp 1.000 = Rp 3.000.
- Total denda = Rp 3.000 x 2 = Rp 6.000.

Contoh batas maksimum: 2 buku dipinjam 70 hari.

- Terlambat = 70 - 7 = 63 hari.
- Denda per buku = 63 x Rp 1.000 = Rp 63.000, dibatasi menjadi Rp 50.000.
- Total denda = Rp 50.000 x 2 = Rp 100.000.

### Menu 2: Daftar Peminjam

Fungsi: `tampilkanDaftarPeminjam(daftar, n)` lalu `cetakData("DAFTAR PEMINJAM", daftar, n)`

- Jika `n == 0`, menampilkan "Belum ada data peminjam."
- Jika ada data, mencetak header kolom: No, ID, Nama, Buku, Pinjam, Terlambat, Denda/Buku, Total Denda, Status.
- Melakukan perulangan `for i := 0; i < n; i++` dan mencetak satu baris per peminjam memakai `fmt.Printf`.
- Urutan data sesuai urutan input.

### Menu 3: Total Denda Peminjam (Rekap Keseluruhan)

Fungsi: `tampilkanTotalDenda(daftar, n)`

Langkah di dalam fungsi:

1. Memanggil `cetakData("TOTAL DENDA & REKAP KESELURUHAN", daftar, n)` untuk menampilkan rincian semua peminjam.
2. Jika `n == 0`, fungsi berhenti (`return`).
3. Menyiapkan penghitung `terlambat`, `tepatWaktu`, dan `totalDenda` bernilai 0.
4. Melakukan perulangan `for i := 0; i < n; i++`:
   - Jika `daftar[i].terlambat` bernilai `true`, `terlambat++`.
   - Jika tidak, `tepatWaktu++`.
   - Menjumlahkan denda: `totalDenda = totalDenda + daftar[i].totalDenda`.
5. Menampilkan rekap: total peminjam (`n`), jumlah peminjam tepat waktu, jumlah peminjam terlambat, dan total akumulasi denda.

### Menu 4: Riwayat Peminjam

Fungsi: `tampilkanRiwayatPeminjam(riwayat, n)` lalu `cetakData("RIWAYAT PEMINJAM", riwayat, n)`

- Array `riwayat` diisi salinan data pada saat input (Menu 1), terpisah dari array `daftar`.
- Menu 6 (urutkan) hanya mengubah array `daftar`, sehingga urutan `riwayat` selalu tetap sesuai urutan input.
- Jika `n > 0`, ditampilkan juga "Total transaksi tercatat: n".

### Menu 5: Cari Peminjam

Fungsi: `cariPeminjam(scanner, daftar, n)`

Langkah di dalam fungsi:

1. Jika `n == 0`, menampilkan "Belum ada data peminjam." lalu kembali.
2. Membaca kata kunci dengan `bacaTeks`, lalu mengubahnya menjadi huruf kecil memakai `strings.ToLower`.
3. Menyiapkan array `hasil` bertipe `arrPeminjam` dan penghitung `nHasil = 0`.
4. Melakukan sequential search dengan perulangan `for i := 0; i < n; i++`:
   - Membandingkan `strings.ToLower(daftar[i].nama)` dengan kata kunci memakai `strings.Contains` (pencarian sebagian nama, tidak peka huruf besar/kecil).
   - Jika cocok, data disalin ke `hasil[nHasil]` lalu `nHasil++`.
5. Jika `nHasil == 0`, menampilkan "Peminjam tidak ditemukan."
6. Jika ada hasil, memanggil `cetakData("HASIL PENCARIAN PEMINJAM", hasil, nHasil)`.

### Menu 6: Urutkan Data Peminjam

Fungsi: `urutkanPeminjam(&daftar, n)`

Langkah di dalam fungsi:

1. Jika `n == 0`, menampilkan "Belum ada data peminjam." lalu kembali.
2. Mengurutkan array `daftar` dengan bubble sort (descending):
   - Perulangan luar `for i := 0; i < n-1; i++`.
   - Perulangan dalam `for j := 0; j < n-1-i; j++`.
   - Menentukan `perluTukar`:
     - Bernilai `true` jika `daftar[j].totalDenda < daftar[j+1].totalDenda`.
     - Bernilai `true` juga jika `totalDenda` sama tetapi `daftar[j].hariTerlambat < daftar[j+1].hariTerlambat`.
   - Jika `perluTukar`, menukar posisi memakai variabel bantuan `temp`:
     - `temp := daftar[j]`
     - `daftar[j] = daftar[j+1]`
     - `daftar[j+1] = temp`
3. Setelah terurut, memanggil `cetakData("DAFTAR PEMINJAM (TERURUT DARI DENDA TERBESAR)", *daftar, n)`.
4. Karena parameter berupa pointer `*arrPeminjam`, perubahan urutan ikut mengubah array `daftar` di `main`.

### Menu 0: Keluar

- Program mencetak "Keluar dari program." lalu `return` dari `main`, sehingga perulangan menu berhenti.
- Jika input habis (EOF), `bacaPilihan` mengembalikan `0` sehingga program juga keluar.

## Fungsi Tampilan (`tampilan.go`)

- `tampilkanMenu()`
  Mencetak judul, aturan singkat (batas pinjam, denda, maks denda), dan daftar menu 1 sampai 6 serta 0.

- `statusTeks(terlambat bool) string`
  Mengembalikan string "Terlambat" jika `terlambat` bernilai `true`, atau "Tepat Waktu" jika `false`.

- `cetakData(judul string, data arrPeminjam, n int)`
  Mencetak judul, menampilkan pesan jika `n == 0`, lalu mencetak header dan seluruh data dengan perulangan `for i := 0; i < n; i++`. Dipakai oleh Menu 2, 3, 4, 5, dan hasil Menu 6 agar format tampilan sama.

## Konsep Penting untuk Presentasi

- **Array statis dan `n`**: ukuran array tetap `NMAX = 1000`, sedangkan `n` mencatat banyaknya data terisi sehingga perulangan hanya sampai `n`.
- **Pointer**: array yang dikirim ke fungsi akan disalin jika tanpa pointer. Karena itu `inputPeminjam` dan `urutkanPeminjam` memakai pointer (`*arrPeminjam`, `*int`) agar perubahan data di dalam fungsi memengaruhi data di `main`.
- **`daftar` dan `riwayat` dipisah**: `daftar` dipakai untuk tampilan dan pengurutan, `riwayat` menyimpan urutan asli input.
- **Sequential search**: memeriksa data dari indeks 0 sampai `n-1` satu per satu.
- **Bubble sort**: membandingkan dua elemen bersebelahan dan menukarnya jika urutannya salah. Kompleksitasnya O(n²).
- **Validasi input**: `bacaTeks` menolak input kosong, `bacaAngka` menolak input bukan angka atau di luar batas, dan `bacaPilihan` menangani pilihan menu yang tidak valid.

## Cara Menjalankan

Jalankan dari dalam folder `tubes`:

```bash
go run .
go build -o perpustakaan.exe .
```
#   T u b e s A l p r o - k e l o m p o k B  
 #   T u b e s A l p r o - k e l o m p o k B  
 