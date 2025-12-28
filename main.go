// ============================================
// PROGRAM MENCARI NILAI TERKECIL DAN TERBESAR
// ============================================
// Tugas Besar - Analisis Kompleksitas Algoritma
// Membandingkan Cara Perulangan (Iteratif) vs Cara Bagi-Bagi (Rekursif)

package main

import (
	"fmt"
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
// Kompleksitas Waktu: O(n)
// Kompleksitas Ruang: O(1)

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
// Kompleksitas Waktu: O(n)
// Kompleksitas Ruang: O(log n)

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

// ============================================
// PROGRAM UTAMA
// ============================================
func main() {
	fmt.Println("")
	fmt.Println("================================================")
	fmt.Println("  PROGRAM MENCARI NILAI TERKECIL DAN TERBESAR")
	fmt.Println("  Perbandingan: Iteratif vs Rekursif")
	fmt.Println("================================================")
	fmt.Println("")

	// Minta user masukkan berapa banyak angka
	var banyakAngka int
	fmt.Print("Masukkan berapa banyak angka: ")
	fmt.Scan(&banyakAngka)

	if banyakAngka <= 0 {
		fmt.Println("Jumlah angka harus lebih dari 0!")
		return
	}

	// Buat array untuk menyimpan angka
	var daftarAngka []int
	daftarAngka = make([]int, banyakAngka)

	// Minta user masukkan angka satu per satu
	fmt.Println("")
	fmt.Println("Masukkan", banyakAngka, "angka:")

	var i int
	for i = 0; i < banyakAngka; i = i + 1 {
		fmt.Print("Angka ke-", i+1, ": ")
		fmt.Scan(&daftarAngka[i])
	}

	// Tampilkan array yang dimasukkan
	fmt.Println("")
	fmt.Println("================================================")
	fmt.Println("  ARRAY YANG DIMASUKKAN")
	fmt.Println("================================================")
	fmt.Println("Array:", daftarAngka)
	fmt.Println("Jumlah elemen:", banyakAngka)

	// ============================================
	// PENGUKURAN WAKTU DENGAN BANYAK PENGULANGAN
	// ============================================
	var jumlahPercobaan int
	jumlahPercobaan = 100000 // 100 ribu kali supaya keliatan

	fmt.Println("")
	fmt.Println("Mengukur waktu dengan", jumlahPercobaan, "kali percobaan...")
	fmt.Println("Mohon tunggu...")

	// ============================================
	// UKUR WAKTU ITERATIF
	// ============================================
	var hasilIteratif Hasil
	var waktuMulaiIteratif time.Time
	waktuMulaiIteratif = time.Now()

	for i = 0; i < jumlahPercobaan; i = i + 1 {
		hasilIteratif = cariDenganPerulangan(daftarAngka)
	}

	var waktuTotalIteratif time.Duration
	waktuTotalIteratif = time.Since(waktuMulaiIteratif)

	// ============================================
	// UKUR WAKTU REKURSIF
	// ============================================
	var hasilRekursif Hasil
	var waktuMulaiRekursif time.Time
	waktuMulaiRekursif = time.Now()

	for i = 0; i < jumlahPercobaan; i = i + 1 {
		hasilRekursif = cariDenganBagiBagiMudah(daftarAngka)
	}

	var waktuTotalRekursif time.Duration
	waktuTotalRekursif = time.Since(waktuMulaiRekursif)

	// ============================================
	// TAMPILKAN HASIL PERBANDINGAN
	// ============================================
	fmt.Println("")
	fmt.Println("================================================")
	fmt.Println("  HASIL PERBANDINGAN")
	fmt.Println("================================================")
	fmt.Println("")

	// Konversi ke microsecond untuk angka yang lebih jelas
	var waktuIteratifMicro int64
	var waktuRekursifMicro int64
	waktuIteratifMicro = waktuTotalIteratif.Microseconds()
	waktuRekursifMicro = waktuTotalRekursif.Microseconds()

	// Hasil Iteratif
	fmt.Println("CARA PERULANGAN (Iteratif):")
	fmt.Println("  Nilai Terkecil      :", hasilIteratif.Terkecil)
	fmt.Println("  Nilai Terbesar      :", hasilIteratif.Terbesar)
	fmt.Println("  Waktu Total         :", waktuIteratifMicro, "microsecond")
	fmt.Println("")

	// Hasil Rekursif
	fmt.Println("CARA BAGI-BAGI (Rekursif):")
	fmt.Println("  Nilai Terkecil      :", hasilRekursif.Terkecil)
	fmt.Println("  Nilai Terbesar      :", hasilRekursif.Terbesar)
	fmt.Println("  Waktu Total         :", waktuRekursifMicro, "microsecond")
	fmt.Println("")

	// ============================================
	// PERBANDINGAN WAKTU
	// ============================================
	fmt.Println("================================================")
	fmt.Println("  PERBANDINGAN WAKTU")
	fmt.Println("================================================")
	fmt.Println("")

	if waktuIteratifMicro < waktuRekursifMicro {
		var selisih int64
		selisih = waktuRekursifMicro - waktuIteratifMicro

		var persen float64
		if waktuIteratifMicro > 0 {
			persen = (float64(selisih) / float64(waktuIteratifMicro)) * 100
		}

		fmt.Println("PEMENANG: Cara PERULANGAN (Iteratif) lebih cepat!")
		fmt.Println("")
		fmt.Println("  Waktu Iteratif :", waktuIteratifMicro, "microsecond")
		fmt.Println("  Waktu Rekursif :", waktuRekursifMicro, "microsecond")
		fmt.Println("  Selisih        :", selisih, "microsecond")
		fmt.Printf("  Rekursif %.2f%% lebih LAMBAT\n", persen)
	} else if waktuRekursifMicro < waktuIteratifMicro {
		var selisih int64
		selisih = waktuIteratifMicro - waktuRekursifMicro

		var persen float64
		if waktuRekursifMicro > 0 {
			persen = (float64(selisih) / float64(waktuRekursifMicro)) * 100
		}

		fmt.Println("PEMENANG: Cara BAGI-BAGI (Rekursif) lebih cepat!")
		fmt.Println("")
		fmt.Println("  Waktu Iteratif :", waktuIteratifMicro, "microsecond")
		fmt.Println("  Waktu Rekursif :", waktuRekursifMicro, "microsecond")
		fmt.Println("  Selisih        :", selisih, "microsecond")
		fmt.Printf("  Iteratif %.2f%% lebih LAMBAT\n", persen)
	} else {
		fmt.Println("HASIL: Kedua cara sama cepatnya!")
		fmt.Println("  Waktu keduanya :", waktuIteratifMicro, "microsecond")
	}

	fmt.Println("")

}