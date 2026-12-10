// ============================================================================
// SISTEM PENDATAAN & UPDATE STOK BARANG (Aplikasi CLI)
// Bahasa   : Go (Golang) murni - hanya standard library
// Package  : fmt, os, bufio, strings, strconv
// Fitur    : Login admin, lihat barang, tambah barang, update stok,
//
//	penyimpanan otomatis ke file lokal database_barang.txt
//
// ============================================================================
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ----------------------------------------------------------------------------
// KONSTANTA
// ----------------------------------------------------------------------------
const (
	usernameAdmin = "admin"               // string : username tunggal (hardcoded)
	passwordAdmin = "admin123"            // string : password tunggal (hardcoded)
	maksPercobaan = 3                     // int    : batas percobaan login
	namaFile      = "database_barang.txt" // string : file penyimpanan lokal
	pemisahField  = "|"                   // string : pemisah kolom di dalam file
	batasMenipis  = 3                     // int    : stok 1..3 dianggap "Menipis"
	stokMaks      = 1000000               // int    : batas atas stok (cegah overflow)
	hargaMaks     = 1000000000000.0       // float64: batas atas harga (cegah Inf)
)

// ----------------------------------------------------------------------------
// STRUCT & VARIABEL GLOBAL
// ----------------------------------------------------------------------------

// Barang adalah satu baris data barang di dalam sistem.
type Barang struct {
	Kode  string  // kode unik barang, contoh: BRG001
	Nama  string  // nama barang (boleh lebih dari satu kata)
	Harga float64 // harga satuan dalam rupiah
	Stok  int     // jumlah stok saat ini
}

var (
	daftarBarang []Barang                     // slice penampung seluruh barang (awalnya kosong)
	pembaca      = bufio.NewScanner(os.Stdin) // pembaca input keyboard (satu baris per input)
)

// ----------------------------------------------------------------------------
// FUNGSI BANTU INPUT
// ----------------------------------------------------------------------------

// bacaBaris menampilkan prompt lalu membaca satu baris teks (boleh berspasi).
// Jika input habis (misal Ctrl+D), program ditutup dengan rapi.
func bacaBaris(prompt string) string {
	fmt.Print(prompt)
	if !pembaca.Scan() {
		fmt.Println("\nInput berakhir. Program ditutup. Data yang sudah tersimpan tetap aman.")
		os.Exit(0)
	}
	return strings.TrimSpace(pembaca.Text())
}

// bacaAngka meminta bilangan bulat dalam rentang [minimum, maksimum].
// Diulang terus sampai valid. Nilai kedua = false jika pengguna mengetik BATAL.
func bacaAngka(prompt string, minimum, maksimum int) (int, bool) {
	for {
		teks := bacaBaris(prompt)
		if strings.EqualFold(teks, "batal") {
			return 0, false
		}
		angka, err := strconv.Atoi(teks) // gagal jika berisi huruf/simbol/desimal
		if err != nil {
			fmt.Println("  [!] Input harus berupa bilangan bulat (angka saja, tanpa huruf/titik/koma).")
			continue
		}
		if angka < minimum || angka > maksimum {
			fmt.Printf("  [!] Angka harus di antara %d dan %d.\n", minimum, maksimum)
			continue
		}
		return angka, true
	}
}

// bacaHarga meminta harga (float64) yang harus lebih dari 0.
// Nilai kedua = false jika pengguna mengetik BATAL.
func bacaHarga(prompt string) (float64, bool) {
	for {
		teks := bacaBaris(prompt)
		if strings.EqualFold(teks, "batal") {
			return 0, false
		}
		harga, err := strconv.ParseFloat(teks, 64)
		if err != nil {
			fmt.Println("  [!] Harga harus berupa angka (contoh: 15000 atau 2500.50).")
			continue
		}
		if !(harga > 0) { // ditulis begini agar nilai NaN juga ikut tertolak
			fmt.Println("  [!] Harga harus lebih besar dari 0.")
			continue
		}
		if harga > hargaMaks {
			fmt.Println("  [!] Harga terlalu besar.")
			continue
		}
		return harga, true
	}
}

// ----------------------------------------------------------------------------
// FUNGSI BANTU DATA
// ----------------------------------------------------------------------------

// cariIndeks mencari barang berdasarkan kode (tidak peka huruf besar/kecil).
// Mengembalikan posisi (indeks) di slice, atau -1 jika tidak ditemukan.
func cariIndeks(kode string) int {
	for i := 0; i < len(daftarBarang); i++ {
		if strings.EqualFold(daftarBarang[i].Kode, kode) {
			return i
		}
	}
	return -1
}

// adaStok mengembalikan true jika stok masih lebih dari 0.
func adaStok(stok int) bool {
	return stok > 0
}

// statusStok menentukan keterangan stok secara otomatis.
func statusStok(stok int) string {
	switch {
	case !adaStok(stok): // stok = 0
		return "Habis"
	case stok <= batasMenipis: // stok 1..3
		return "Menipis"
	default: // stok > 3
		return "Tersedia"
	}
}

// formatRupiah mengubah 15000 menjadi "Rp 15.000" (titik sebagai pemisah ribuan).
func formatRupiah(nilai float64) string {
	teks := strconv.FormatFloat(nilai, 'f', 2, 64) // contoh: "15000.50"
	bagian := strings.Split(teks, ".")
	angka, desimal := bagian[0], bagian[1]
	hasil := ""
	for i, digit := range angka {
		if i > 0 && (len(angka)-i)%3 == 0 {
			hasil += "."
		}
		hasil += string(digit)
	}
	if desimal == "00" {
		return "Rp " + hasil
	}
	return "Rp " + hasil + "," + desimal
}

// ----------------------------------------------------------------------------
// PENYIMPANAN LOKAL (FILE)
// ----------------------------------------------------------------------------

// saveData menulis seluruh daftarBarang ke file. Data ditulis dulu ke file
// sementara, baru di-rename, agar file utama tidak rusak jika proses terhenti.
// Format per baris: kode|nama|harga|stok
func saveData() error {
	fileSementara := namaFile + ".tmp"
	file, err := os.Create(fileSementara)
	if err != nil {
		return err
	}
	penulis := bufio.NewWriter(file)
	for _, b := range daftarBarang {
		baris := b.Kode + pemisahField + b.Nama + pemisahField +
			strconv.FormatFloat(b.Harga, 'f', -1, 64) + pemisahField +
			strconv.Itoa(b.Stok)
		if _, err := penulis.WriteString(baris + "\n"); err != nil {
			file.Close()
			return err
		}
	}
	if err := penulis.Flush(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(fileSementara, namaFile)
}

// simpanDenganPesan memanggil saveData lalu menampilkan hasilnya ke layar.
func simpanDenganPesan() {
	if err := saveData(); err != nil {
		fmt.Println("[!] PERINGATAN: data gagal disimpan ke file:", err)
	} else {
		fmt.Println("[OK] Data tersimpan otomatis ke", namaFile)
	}
}

// loadData membaca file database saat program dimulai.
// Jika file belum ada, daftar barang dimulai dari kosong.
func loadData() {
	daftarBarang = []Barang{}
	file, err := os.Open(namaFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("[i] File database belum ada. Memulai dengan data kosong.")
		} else {
			fmt.Println("[!] Gagal membuka file database:", err)
		}
		return
	}
	defer file.Close()

	pembacaFile := bufio.NewScanner(file)
	dilewati := 0 // jumlah baris rusak yang diabaikan
	for pembacaFile.Scan() {
		baris := strings.TrimSpace(pembacaFile.Text())
		if baris == "" {
			continue
		}
		bagian := strings.Split(baris, pemisahField)
		if len(bagian) != 4 {
			dilewati++
			continue
		}
		harga, errHarga := strconv.ParseFloat(bagian[2], 64)
		stok, errStok := strconv.Atoi(bagian[3])
		if errHarga != nil || errStok != nil || !(harga > 0) || stok < 0 {
			dilewati++
			continue
		}
		daftarBarang = append(daftarBarang, Barang{
			Kode: bagian[0], Nama: bagian[1], Harga: harga, Stok: stok,
		})
	}
	fmt.Printf("[i] %d barang berhasil dimuat dari %s.\n", len(daftarBarang), namaFile)
	if dilewati > 0 {
		fmt.Printf("[!] %d baris rusak diabaikan.\n", dilewati)
	}
}

// ----------------------------------------------------------------------------
// LOGIN
// ----------------------------------------------------------------------------

// login memberi maksimal 3 kali percobaan. Mengembalikan true jika berhasil.
func login() bool {
	sudahLogin := false // bool : status login
	percobaan := 0      // int  : jumlah percobaan yang sudah gagal
	fmt.Println("\n--- LOGIN ADMIN ---")
	for percobaan < maksPercobaan && !sudahLogin {
		username := bacaBaris("Username : ")
		password := bacaBaris("Password : ")
		if username == usernameAdmin && password == passwordAdmin {
			sudahLogin = true
		} else {
			percobaan++
			if percobaan < maksPercobaan {
				fmt.Printf("[!] Username/password salah. Sisa percobaan: %d\n\n", maksPercobaan-percobaan)
			}
		}
	}
	return sudahLogin
}

// ----------------------------------------------------------------------------
// MENU 1 : LIHAT DAFTAR BARANG
// ----------------------------------------------------------------------------
func lihatDaftarBarang() {
	fmt.Println("\n=== DAFTAR BARANG ===")
	if len(daftarBarang) == 0 {
		fmt.Println("Belum ada barang yang didata.")
		return
	}

	// Lebar kolom nama menyesuaikan nama terpanjang agar tabel tetap rapi.
	lebarNama := len("Nama Barang")
	for _, b := range daftarBarang {
		if n := len([]rune(b.Nama)); n > lebarNama {
			lebarNama = n
		}
	}
	garis := strings.Repeat("-", 4+2+10+2+lebarNama+2+18+2+6+2+8)

	fmt.Println(garis)
	fmt.Printf("%-4s  %-10s  %-*s  %-18s  %-6s  %-8s\n",
		"No", "Kode", lebarNama, "Nama Barang", "Harga Satuan", "Stok", "Status")
	fmt.Println(garis)
	for i, b := range daftarBarang {
		fmt.Printf("%-4d  %-10s  %-*s  %-18s  %-6d  %-8s\n",
			i+1, b.Kode, lebarNama, b.Nama, formatRupiah(b.Harga), b.Stok, statusStok(b.Stok))
	}
	fmt.Println(garis)
	fmt.Printf("Total jenis barang: %d\n", len(daftarBarang))
}

// ----------------------------------------------------------------------------
// MENU 2 : TAMBAH BARANG BARU
// ----------------------------------------------------------------------------
func tambahBarang() {
	fmt.Println("\n=== TAMBAH BARANG BARU ===")
	fmt.Println("(ketik BATAL pada isian mana pun untuk kembali ke menu)")

	// 1) Kode barang: tidak boleh kosong, tidak boleh berspasi, tidak boleh duplikat.
	var kode string
	for {
		kode = strings.ToUpper(bacaBaris("Kode Barang    : "))
		if kode == "BATAL" {
			fmt.Println("Tambah barang dibatalkan.")
			return
		}
		if kode == "" {
			fmt.Println("  [!] Kode barang tidak boleh kosong.")
			continue
		}
		if strings.ContainsAny(kode, " \t"+pemisahField) {
			fmt.Println("  [!] Kode tidak boleh mengandung spasi atau karakter '|'.")
			continue
		}
		if cariIndeks(kode) != -1 {
			fmt.Printf("  [!] Kode %s sudah terdaftar. Gunakan kode lain.\n", kode)
			continue
		}
		break
	}

	// 2) Nama barang: boleh lebih dari satu kata, tidak boleh kosong.
	var nama string
	for {
		nama = bacaBaris("Nama Barang    : ")
		if strings.EqualFold(nama, "batal") {
			fmt.Println("Tambah barang dibatalkan.")
			return
		}
		if nama == "" {
			fmt.Println("  [!] Nama barang tidak boleh kosong.")
			continue
		}
		if strings.Contains(nama, pemisahField) {
			fmt.Println("  [!] Nama tidak boleh mengandung karakter '|'.")
			continue
		}
		break
	}

	// 3) Harga satuan (float64) > 0 dan 4) stok awal (int) >= 0.
	harga, ok := bacaHarga("Harga Satuan   : ")
	if !ok {
		fmt.Println("Tambah barang dibatalkan.")
		return
	}
	stok, ok := bacaAngka("Stok Awal      : ", 0, stokMaks)
	if !ok {
		fmt.Println("Tambah barang dibatalkan.")
		return
	}

	// 5) Masukkan ke slice lalu langsung simpan ke file.
	daftarBarang = append(daftarBarang, Barang{Kode: kode, Nama: nama, Harga: harga, Stok: stok})
	fmt.Printf("[OK] Barang '%s' (%s) berhasil ditambahkan.\n", nama, kode)
	simpanDenganPesan()
}

// ----------------------------------------------------------------------------
// MENU 3 : UPDATE STOK (TAMBAH / KURANG)
// ----------------------------------------------------------------------------
func updateStok() {
	fmt.Println("\n=== UPDATE STOK BARANG ===")
	if len(daftarBarang) == 0 {
		fmt.Println("Belum ada barang yang didata. Tambahkan barang terlebih dahulu (Menu 2).")
		return
	}

	// 1) Cari barang berdasarkan kode.
	kode := strings.ToUpper(bacaBaris("Kode Barang (BATAL untuk kembali) : "))
	if kode == "BATAL" {
		fmt.Println("Update stok dibatalkan.")
		return
	}
	idx := cariIndeks(kode)
	if idx == -1 {
		fmt.Printf("[!] Barang dengan kode '%s' tidak ditemukan.\n", kode)
		return
	}
	fmt.Printf("Barang ditemukan: %s | Stok saat ini: %d (%s)\n",
		daftarBarang[idx].Nama, daftarBarang[idx].Stok, statusStok(daftarBarang[idx].Stok))

	// 2) Pilih jenis update.
	jenis := ""
	for jenis == "" {
		fmt.Println("\n[1] Tambah Stok (Barang Masuk)")
		fmt.Println("[2] Kurang Stok (Barang Keluar)")
		fmt.Println("[0] Batal")
		pilihan := bacaBaris("Pilih jenis update [0-2] : ")
		switch pilihan {
		case "1", "2":
			jenis = pilihan
		case "0":
			fmt.Println("Update stok dibatalkan.")
			return
		default:
			fmt.Println("  [!] Pilihan tidak valid. Masukkan 0, 1, atau 2.")
		}
	}

	// 3) Hitung stok baru dengan validasi ketat.
	stokLama := daftarBarang[idx].Stok
	if jenis == "1" {
		// --- Tambah stok ---
		jumlah, ok := bacaAngka("Jumlah barang masuk  : ", 1, stokMaks)
		if !ok {
			fmt.Println("Update stok dibatalkan.")
			return
		}
		if stokLama+jumlah > stokMaks {
			fmt.Printf("[!] Total stok melebihi batas maksimum (%d). Update dibatalkan.\n", stokMaks)
			return
		}
		daftarBarang[idx].Stok = stokLama + jumlah
	} else {
		// --- Kurang stok ---
		if !adaStok(stokLama) {
			fmt.Println("[!] Stok sudah habis (0), tidak bisa dikurangi lagi.")
			return
		}
		for {
			jumlah, ok := bacaAngka("Jumlah barang keluar : ", 1, stokMaks)
			if !ok {
				fmt.Println("Update stok dibatalkan.")
				return
			}
			if jumlah > stokLama {
				fmt.Printf("  [!] Stok tidak cukup! Sisa stok saat ini hanya %d.\n", stokLama)
				continue
			}
			daftarBarang[idx].Stok = stokLama - jumlah
			break
		}
	}

	// 4) Tampilkan hasil dan simpan ke file.
	fmt.Printf("[OK] Stok '%s' berubah: %d -> %d (%s)\n",
		daftarBarang[idx].Nama, stokLama, daftarBarang[idx].Stok, statusStok(daftarBarang[idx].Stok))
	simpanDenganPesan()
}

// ----------------------------------------------------------------------------
// MENU UTAMA & FUNGSI main
// ----------------------------------------------------------------------------
func tampilkanMenu() {
	fmt.Println("\n==============================================")
	fmt.Println("   SISTEM PENDATAAN & UPDATE STOK BARANG")
	fmt.Println("==============================================")
	fmt.Println("  1. Lihat Daftar Barang")
	fmt.Println("  2. Tambah Barang Baru")
	fmt.Println("  3. Update Stok (Tambah / Kurang)")
	fmt.Println("  4. Keluar Program")
	fmt.Println("----------------------------------------------")
}

func main() {
	fmt.Println("==============================================")
	fmt.Println("   SISTEM PENDATAAN & UPDATE STOK BARANG")
	fmt.Println("==============================================")

	// Langkah 1: wajib login. Gagal 3 kali -> program berhenti.
	if !login() {
		fmt.Println("\n[X] Login gagal 3 kali. Akun terkunci, program dihentikan.")
		return
	}
	fmt.Println("\n[OK] Login berhasil. Selamat datang, admin!")

	// Langkah 2: baca data terakhir dari file lokal.
	loadData()

	// Langkah 3: perulangan menu utama sampai pengguna memilih Keluar.
	berjalan := true
	for berjalan {
		tampilkanMenu()
		pilihan := bacaBaris("Pilih menu [1-4] : ")
		switch pilihan {
		case "1":
			lihatDaftarBarang()
		case "2":
			tambahBarang()
		case "3":
			updateStok()
		case "4":
			fmt.Println("\nTerima kasih. Program selesai.")
			berjalan = false
		default:
			fmt.Println("[!] Pilihan tidak valid. Masukkan angka 1 sampai 4.")
		}
	}
}
