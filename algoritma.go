package main

// Matriks digunakan untuk menyimpan data perkalian matriks.
type Matriks [][]float64

// Membuat matriks baru dengan ukuran n x n.
func matriksBaru(n int) Matriks {
	var matriks Matriks
	matriks = make([][]float64, n)

	for i := 0; i < n; i++ {
		matriks[i] = make([]float64, n)
	}

	return matriks
}

// Membuat matriks berdasarkan kepadatan penduduk setiap wilayah.
func bangunMatriks(n int) Matriks {
	var dataKepadatan []float64
	var hasil Matriks
	var jumlahWilayah int

	jumlahWilayah = len(daftarWilayah)
	dataKepadatan = make([]float64, n)

	for i := 0; i < n; i++ {
		indeks := i % jumlahWilayah
		skala := 1 + 0.01*float64(i/jumlahWilayah)
		dataKepadatan[i] = hitungKepadatan(daftarWilayah[indeks]) / 1000 * skala
	}

	hasil = matriksBaru(n)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			hasil[i][j] = (dataKepadatan[i] + dataKepadatan[j]) / 2
		}
	}

	return hasil
}

// Perkalian matriks dengan tiga perulangan.
func kaliIteratif(A, B Matriks) Matriks {
	var C Matriks
	var n, i, j, k int
	var jumlah float64

	n = len(A)
	C = matriksBaru(n)

	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			jumlah = 0
			for k = 0; k < n; k++ {
				jumlah = jumlah + A[i][k]*B[k][j]
			}
			C[i][j] = jumlah
		}
	}

	return C
}

// Menjumlahkan dua matriks.
func tambah(A, B Matriks) Matriks {
	var C Matriks
	var n, i, j int

	n = len(A)
	C = matriksBaru(n)

	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			C[i][j] = A[i][j] + B[i][j]
		}
	}

	return C
}

// Mengurangkan dua matriks.
func kurang(A, B Matriks) Matriks {
	var C Matriks
	var n, i, j int

	n = len(A)
	C = matriksBaru(n)

	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			C[i][j] = A[i][j] - B[i][j]
		}
	}

	return C
}

// Perkalian matriks menggunakan algoritma rekursif Strassen (divide and conquer).
// Seluruh proses ditulis sendiri: pemecahan blok, tambah, kurang, dan rekursinya.
// Ukuran matriks harus pangkat dua (penyesuaiannya dilakukan di kaliStrassen).
func strassen(A, B Matriks) Matriks {
	n := len(A)

	// Base case: matriks 1 x 1, cukup satu perkalian skalar (operasi dasar Strassen).
	if n == 1 {
		C := matriksBaru(1)
		C[0][0] = A[0][0] * B[0][0]
		return C
	}

	// Divide: pecah A dan B menjadi 4 kuadran berukuran (n/2) x (n/2).
	h := n / 2
	A11, A12, A21, A22 := matriksBaru(h), matriksBaru(h), matriksBaru(h), matriksBaru(h)
	B11, B12, B21, B22 := matriksBaru(h), matriksBaru(h), matriksBaru(h), matriksBaru(h)
	for i := 0; i < h; i++ {
		copy(A11[i], A[i][:h])
		copy(A12[i], A[i][h:])
		copy(A21[i], A[i+h][:h])
		copy(A22[i], A[i+h][h:])
		copy(B11[i], B[i][:h])
		copy(B12[i], B[i][h:])
		copy(B21[i], B[i+h][:h])
		copy(B22[i], B[i+h][h:])
	}

	// Conquer: 7 perkalian rekursif Strassen (M1 .. M7), bukan 8.
	M1 := strassen(tambah(A11, A22), tambah(B11, B22))
	M2 := strassen(tambah(A21, A22), B11)
	M3 := strassen(A11, kurang(B12, B22))
	M4 := strassen(A22, kurang(B21, B11))
	M5 := strassen(tambah(A11, A12), B22)
	M6 := strassen(kurang(A21, A11), tambah(B11, B12))
	M7 := strassen(kurang(A12, A22), tambah(B21, B22))

	// Combine: susun 4 kuadran hasil, lalu gabungkan menjadi matriks n x n.
	C11 := tambah(kurang(tambah(M1, M4), M5), M7)
	C12 := tambah(M3, M5)
	C21 := tambah(M2, M4)
	C22 := tambah(tambah(kurang(M1, M2), M3), M6)

	C := matriksBaru(n)
	for i := 0; i < h; i++ {
		copy(C[i][:h], C11[i])
		copy(C[i][h:], C12[i])
		copy(C[i+h][:h], C21[i])
		copy(C[i+h][h:], C22[i])
	}

	return C
}

// Menyesuaikan ukuran matriks menjadi pangkat dua sebelum Strassen dijalankan.
func kaliStrassen(A, B Matriks) Matriks {
	var n, ukuran, i, j int
	var PA, PB, PC, C Matriks

	n = len(A)
	ukuran = 1

	for ukuran < n {
		ukuran = ukuran * 2
	}

	PA = matriksBaru(ukuran)
	PB = matriksBaru(ukuran)

	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			PA[i][j] = A[i][j]
			PB[i][j] = B[i][j]
		}
	}

	PC = strassen(PA, PB)
	C = matriksBaru(n)

	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			C[i][j] = PC[i][j]
		}
	}

	return C
}
