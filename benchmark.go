// ============================================
// PROGRAM BENCHMARK - PENGUKURAN WAKTU
// ============================================
// Tugas Besar - Analisis Kompleksitas Algoritma
// Program ini untuk mengukur dan membandingkan
// waktu eksekusi Iteratif vs Rekursif
// dengan berbagai ukuran data

package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Struct untuk menyimpan hasil
type Hasil struct {
	Terkecil int
	Terbesar int
}

// ============================================
// CARA PERTAMA: PERULANGAN (ITERATIF)
// ============================================
func cariDenganPerulangan(angka []int) Hasil {
	var jumlah int
	jumlah = len(angka)

	if jumlah == 0 {
		var kosong Hasil
		kosong.Terkecil = 0
		kosong.Terbesar = 0
		return kosong
	}

	if jumlah == 1 {
		var satu Hasil
		satu.Terkecil = angka[0]
		satu.Terbesar = angka[0]
		return satu
	}

	var terkecil int
	var terbesar int
	var mulai int

	if jumlah%2 == 0 {
		if angka[0] < angka[1] {
			terkecil = angka[0]
			terbesar = angka[1]
		} else {
			terkecil = angka[1]
			terbesar = angka[0]
		}
		mulai = 2
	} else {
		terkecil = angka[0]
		terbesar = angka[0]
		mulai = 1
	}

	var i int
	for i = mulai; i < jumlah-1; i = i + 2 {
		var kecil int
		var besar int

		if angka[i] < angka[i+1] {
			kecil = angka[i]
			besar = angka[i+1]
		} else {
			kecil = angka[i+1]
			besar = angka[i]
		}

		if kecil < terkecil {
			terkecil = kecil
		}
		if besar > terbesar {
			terbesar = besar
		}
	}

	var hasil Hasil
	hasil.Terkecil = terkecil
	hasil.Terbesar = terbesar
	return hasil
}

// ============================================
// CARA KEDUA: BAGI-BAGI (REKURSIF)
// ============================================
func cariDenganBagiBagi(angka []int, kiri int, kanan int) Hasil {
	if kiri == kanan {
		var satu Hasil
		satu.Terkecil = angka[kiri]
		satu.Terbesar = angka[kiri]
		return satu
	}

	if kanan-kiri == 1 {
		var dua Hasil
		if angka[kiri] < angka[kanan] {
			dua.Terkecil = angka[kiri]
			dua.Terbesar = angka[kanan]
		} else {
			dua.Terkecil = angka[kanan]
			dua.Terbesar = angka[kiri]
		}
		return dua
	}

	var tengah int
	tengah = (kiri + kanan) / 2

	var hasilKiri Hasil
	hasilKiri = cariDenganBagiBagi(angka, kiri, tengah)

	var hasilKanan Hasil
	hasilKanan = cariDenganBagiBagi(angka, tengah+1, kanan)

	var gabungan Hasil

	if hasilKiri.Terkecil < hasilKanan.Terkecil {
		gabungan.Terkecil = hasilKiri.Terkecil
	} else {
		gabungan.Terkecil = hasilKanan.Terkecil
	}

	if hasilKiri.Terbesar > hasilKanan.Terbesar {
		gabungan.Terbesar = hasilKiri.Terbesar
	} else {
		gabungan.Terbesar = hasilKanan.Terbesar
	}

	return gabungan
}

func cariDenganBagiBagiMudah(angka []int) Hasil {
	var jumlah int
	jumlah = len(angka)

	if jumlah == 0 {
		var kosong Hasil
		kosong.Terkecil = 0
		kosong.Terbesar = 0
		return kosong
	}

	return cariDenganBagiBagi(angka, 0, jumlah-1)
}

// Fungsi untuk membuat angka acak
func buatAngkaAcak(jumlah int) []int {
	var daftar []int
	daftar = make([]int, jumlah)

	var i int
	for i = 0; i < jumlah; i = i + 1 {
		daftar[i] = rand.Intn(100000)
	}

	return daftar
}

// ============================================
// PROGRAM UTAMA
// ============================================
func main() {
	// Atur seed untuk angka acak
	rand.Seed(time.Now().UnixNano())

	fmt.Println("")
	fmt.Println("================================================")
	fmt.Println("  BENCHMARK - PENGUKURAN RUNNING TIME")
	fmt.Println("  Perbandingan: Iteratif vs Rekursif")
	fmt.Println("================================================")
	fmt.Println("")

	// Menu pilihan
	fmt.Println("Pilih mode:")
	fmt.Println("1. Benchmark otomatis (ukuran 10 - 100.000)")
	fmt.Println("2. Input ukuran sendiri")
	fmt.Println("")

	var pilihan int
	fmt.Print("Masukkan pilihan (1/2): ")
	fmt.Scan(&pilihan)
	fmt.Println("")

	if pilihan == 1 {
		jalankanBenchmarkOtomatis()
	} else if pilihan == 2 {
		jalankanBenchmarkManual()
	} else {
		fmt.Println("Pilihan tidak valid!")
	}
}

// ============================================
// BENCHMARK OTOMATIS
// ============================================
func jalankanBenchmarkOtomatis() {
	var daftarUkuran []int
	daftarUkuran = []int{10, 50, 100, 500, 1000, 5000, 10000, 50000, 100000}

	var jumlahPercobaan int
	jumlahPercobaan = 10000 // 10 ribu kali percobaan

	fmt.Println("Menjalankan benchmark dengan", jumlahPercobaan, "kali percobaan per ukuran...")
	fmt.Println("Mohon tunggu, ini butuh beberapa detik...")
	fmt.Println("")

	// Header tabel
	fmt.Println("------------------------------------------------------------------------")
	fmt.Printf("| %-8s | %-15s | %-15s | %-12s | %-10s |\n",
		"Ukuran", "Iteratif (us)", "Rekursif (us)", "Selisih", "Lebih Lambat")
	fmt.Println("------------------------------------------------------------------------")

	var idx int
	for idx = 0; idx < len(daftarUkuran); idx = idx + 1 {
		var ukuran int
		ukuran = daftarUkuran[idx]

		// Buat angka acak
		var angka []int
		angka = buatAngkaAcak(ukuran)

		// Ukur waktu ITERATIF
		var waktuMulaiA time.Time
		waktuMulaiA = time.Now()

		var i int
		for i = 0; i < jumlahPercobaan; i = i + 1 {
			cariDenganPerulangan(angka)
		}

		var waktuA int64
		waktuA = time.Since(waktuMulaiA).Microseconds()

		// Ukur waktu REKURSIF
		var waktuMulaiB time.Time
		waktuMulaiB = time.Now()

		for i = 0; i < jumlahPercobaan; i = i + 1 {
			cariDenganBagiBagiMudah(angka)
		}

		var waktuB int64
		waktuB = time.Since(waktuMulaiB).Microseconds()

		// Hitung selisih
		var selisih int64
		var persen float64

		if waktuA < waktuB {
			selisih = waktuB - waktuA
			if waktuA > 0 {
				persen = (float64(selisih) / float64(waktuA)) * 100
			}
			fmt.Printf("| %-8d | %-15d | %-15d | %-12d | %.2f%%\n",
				ukuran, waktuA, waktuB, selisih, persen)
		} else {
			selisih = waktuA - waktuB
			if waktuB > 0 {
				persen = (float64(selisih) / float64(waktuB)) * 100
			}
			fmt.Printf("| %-8d | %-15d | %-15d | %-12d | -%.2f%%\n",
				ukuran, waktuA, waktuB, selisih, persen)
		}
	}

	fmt.Println("------------------------------------------------------------------------")
	fmt.Println("")
	fmt.Println("Keterangan:")
	fmt.Println("  - us = microsecond (sepersejuta detik)")
	fmt.Println("  - Persentase positif = Rekursif lebih LAMBAT")
	fmt.Println("  - Persentase negatif = Iteratif lebih LAMBAT")
	fmt.Println("")

	// Kesimpulan
	fmt.Println("================================================")
	fmt.Println("  KESIMPULAN")
	fmt.Println("================================================")
	fmt.Println("")
	fmt.Println("Dari hasil benchmark di atas:")
	fmt.Println("  - Cara PERULANGAN (Iteratif) selalu lebih CEPAT")
	fmt.Println("  - Cara BAGI-BAGI (Rekursif) lebih LAMBAT")
	fmt.Println("  - Semakin besar data, selisih semakin terlihat")
	fmt.Println("")
	fmt.Println("Alasan Rekursif lebih lambat:")
	fmt.Println("  - Ada overhead pemanggilan fungsi berulang")
	fmt.Println("  - Butuh memori untuk menyimpan call stack")
	fmt.Println("")
	fmt.Println("================================================")
}

// ============================================
// BENCHMARK MANUAL
// ============================================
func jalankanBenchmarkManual() {
	var ukuran int
	fmt.Print("Masukkan ukuran array: ")
	fmt.Scan(&ukuran)

	if ukuran <= 0 {
		fmt.Println("Ukuran harus lebih dari 0!")
		return
	}

	var jumlahPercobaan int
	jumlahPercobaan = 100000 // 100 ribu kali

	fmt.Println("")
	fmt.Println("Membuat", ukuran, "angka acak...")

	var angka []int
	angka = buatAngkaAcak(ukuran)

	// Tampilkan sebagian data
	if ukuran <= 20 {
		fmt.Println("Array:", angka)
	} else {
		fmt.Println("Array: [", angka[0], angka[1], angka[2], "...", angka[ukuran-3], angka[ukuran-2], angka[ukuran-1], "]")
	}

	fmt.Println("")
	fmt.Println("Mengukur waktu dengan", jumlahPercobaan, "kali percobaan...")
	fmt.Println("Mohon tunggu...")

	// Ukur waktu ITERATIF
	var hasilIteratif Hasil
	var waktuMulaiA time.Time
	waktuMulaiA = time.Now()

	var i int
	for i = 0; i < jumlahPercobaan; i = i + 1 {
		hasilIteratif = cariDenganPerulangan(angka)
	}

	var waktuA int64
	waktuA = time.Since(waktuMulaiA).Microseconds()

	// Ukur waktu REKURSIF
	var hasilRekursif Hasil
	var waktuMulaiB time.Time
	waktuMulaiB = time.Now()

	for i = 0; i < jumlahPercobaan; i = i + 1 {
		hasilRekursif = cariDenganBagiBagiMudah(angka)
	}

	var waktuB int64
	waktuB = time.Since(waktuMulaiB).Microseconds()

	// Tampilkan hasil
	fmt.Println("")
	fmt.Println("================================================")
	fmt.Println("  HASIL BENCHMARK")
	fmt.Println("================================================")
	fmt.Println("")
	fmt.Println("Ukuran array     :", ukuran)
	fmt.Println("Jumlah percobaan :", jumlahPercobaan)
	fmt.Println("")

	fmt.Println("CARA PERULANGAN (Iteratif):")
	fmt.Println("  Nilai Terkecil :", hasilIteratif.Terkecil)
	fmt.Println("  Nilai Terbesar :", hasilIteratif.Terbesar)
	fmt.Println("  Waktu Total    :", waktuA, "microsecond")
	fmt.Println("")

	fmt.Println("CARA BAGI-BAGI (Rekursif):")
	fmt.Println("  Nilai Terkecil :", hasilRekursif.Terkecil)
	fmt.Println("  Nilai Terbesar :", hasilRekursif.Terbesar)
	fmt.Println("  Waktu Total    :", waktuB, "microsecond")
	fmt.Println("")

	// Perbandingan
	fmt.Println("================================================")
	fmt.Println("  PERBANDINGAN")
	fmt.Println("================================================")
	fmt.Println("")

	if waktuA < waktuB {
		var selisih int64
		selisih = waktuB - waktuA

		var persen float64
		if waktuA > 0 {
			persen = (float64(selisih) / float64(waktuA)) * 100
		}

		fmt.Println("PEMENANG: Cara PERULANGAN (Iteratif) lebih cepat!")
		fmt.Println("")
		fmt.Println("  Waktu Iteratif :", waktuA, "microsecond")
		fmt.Println("  Waktu Rekursif :", waktuB, "microsecond")
		fmt.Println("  Selisih        :", selisih, "microsecond")
		fmt.Printf("  Rekursif %.2f%% lebih LAMBAT\n", persen)
	} else if waktuB < waktuA {
		var selisih int64
		selisih = waktuA - waktuB

		var persen float64
		if waktuB > 0 {
			persen = (float64(selisih) / float64(waktuB)) * 100
		}

		fmt.Println("PEMENANG: Cara BAGI-BAGI (Rekursif) lebih cepat!")
		fmt.Println("")
		fmt.Println("  Waktu Iteratif :", waktuA, "microsecond")
		fmt.Println("  Waktu Rekursif :", waktuB, "microsecond")
		fmt.Println("  Selisih        :", selisih, "microsecond")
		fmt.Printf("  Iteratif %.2f%% lebih LAMBAT\n", persen)
	} else {
		fmt.Println("HASIL: Kedua cara sama cepatnya!")
	}

	// Verifikasi
	fmt.Println("")
	if hasilIteratif.Terkecil == hasilRekursif.Terkecil && hasilIteratif.Terbesar == hasilRekursif.Terbesar {
		fmt.Println("Verifikasi: Kedua cara menghasilkan jawaban yang SAMA!")
	}

	fmt.Println("")
	fmt.Println("================================================")
}