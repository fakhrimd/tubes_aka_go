package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"time"
)

// File halaman website dimasukkan ke dalam program saat proses build.
//
//go:embed static/index.html
var indexHTML []byte

const maxN int = 256

type benchReq struct {
	Sizes  []int  `json:"sizes"`
	Mode   string `json:"mode"`
}

type baris struct {
	N          int      `json:"n"`
	IteratifMs *float64 `json:"iteratif_ms"`
	RekursifMs *float64 `json:"rekursif_ms"`
}

type dataWilayah struct {
	Wilayah   string  `json:"wilayah"`
	Penduduk  float64 `json:"penduduk"`
	Luas      float64 `json:"luas"`
	Kepadatan float64 `json:"kepadatan"`
}

// Mengirimkan data dalam bentuk JSON.
func tulisJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// Mengukur waktu rata-rata sebuah perkalian matriks.
// Timer Windows kurang teliti untuk waktu yang sangat singkat, sehingga perkalian
// dijalankan berulang sampai total waktunya cukup lama (minimal 100 ms),
// lalu total waktu dibagi jumlah pengulangan.
func ukurRataRata(jalankan func() Matriks) (float64, Matriks) {
	var hasil Matriks
	var jumlah int
	var i int
	var mulai time.Time
	var total time.Duration
	var waktu float64

	jumlah = 1

	for {
		mulai = time.Now()
		for i = 0; i < jumlah; i++ {
			hasil = jalankan()
		}
		total = time.Since(mulai)

		if total >= 100*time.Millisecond || jumlah >= 1048576 {
			waktu = float64(total.Nanoseconds()) / 1000000 / float64(jumlah)
			return waktu, hasil
		}

		jumlah = jumlah * 2
	}
}

// Mengukur waktu proses algoritma iteratif.
func ukurIteratif(A, B Matriks) (float64, Matriks) {
	return ukurRataRata(func() Matriks { return kaliIteratif(A, B) })
}

// Mengukur waktu proses algoritma rekursif Strassen.
func ukurRekursif(A, B Matriks) (float64, Matriks) {
	return ukurRataRata(func() Matriks { return kaliStrassen(A, B) })
}

// Menampilkan halaman utama website.
func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(indexHTML)
}

// Mengirimkan data wilayah Jawa Barat ke website.
func handleData(w http.ResponseWriter, r *http.Request) {
	var daftarData []dataWilayah
	var i int
	var kepadatan float64

	daftarData = make([]dataWilayah, len(daftarWilayah))

	for i = 0; i < len(daftarWilayah); i++ {
		kepadatan = hitungKepadatan(daftarWilayah[i])
		kepadatan = math.Round(kepadatan*100) / 100

		daftarData[i].Wilayah = daftarWilayah[i].Nama
		daftarData[i].Penduduk = daftarWilayah[i].Penduduk
		daftarData[i].Luas = daftarWilayah[i].Luas
		daftarData[i].Kepadatan = kepadatan
	}

	tulisJSON(w, http.StatusOK, daftarData)
}

// Memproses permintaan perbandingan algoritma dari website.
func handleBenchmark(w http.ResponseWriter, r *http.Request) {
	var request benchReq
	var daftarUkuran []int
	var hasil []baris
	var ukuranSudahAda bool
	var i, j, temp int
	var n int
	var data Matriks

	if r.Method != http.MethodPost {
		tulisJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "gunakan POST"})
		return
	}

	request.Mode = "keduanya"

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		tulisJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON tidak valid"})
		return
	}

	if request.Mode != "iteratif" && request.Mode != "rekursif" {
		request.Mode = "keduanya"
	}

	// Memasukkan ukuran yang belum pernah dimasukkan.
	daftarUkuran = make([]int, 0)
	for i = 0; i < len(request.Sizes); i++ {
		n = request.Sizes[i]
		ukuranSudahAda = false

		for j = 0; j < len(daftarUkuran); j++ {
			if daftarUkuran[j] == n {
				ukuranSudahAda = true
			}
		}

		if !ukuranSudahAda {
			daftarUkuran = append(daftarUkuran, n)
		}
	}

	// Mengurutkan ukuran input dari kecil ke besar.
	for i = 0; i < len(daftarUkuran)-1; i++ {
		for j = 0; j < len(daftarUkuran)-i-1; j++ {
			if daftarUkuran[j] > daftarUkuran[j+1] {
				temp = daftarUkuran[j]
				daftarUkuran[j] = daftarUkuran[j+1]
				daftarUkuran[j+1] = temp
			}
		}
	}

	if len(daftarUkuran) == 0 {
		tulisJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Ukuran input harus 1..%d", maxN)})
		return
	}

	for i = 0; i < len(daftarUkuran); i++ {
		if daftarUkuran[i] < 1 || daftarUkuran[i] > maxN {
			tulisJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Ukuran input harus 1..%d", maxN)})
			return
		}
	}

	hasil = make([]baris, 0)

	for i = 0; i < len(daftarUkuran); i++ {
		n = daftarUkuran[i]
		data = bangunMatriks(n)

		// Dideklarasikan di dalam loop agar setiap baris punya variabel sendiri.
		var waktuIteratif, waktuRekursif float64
		var barisHasil baris
		barisHasil.N = n

		if request.Mode != "rekursif" {
			waktuIteratif, _ = ukurIteratif(data, data)
			barisHasil.IteratifMs = &waktuIteratif
		}

		if request.Mode != "iteratif" {
			waktuRekursif, _ = ukurRekursif(data, data)
			barisHasil.RekursifMs = &waktuRekursif
		}

		hasil = append(hasil, barisHasil)
	}

	jawaban := map[string]interface{}{
		"mode":   request.Mode,
		"hasil":  hasil,
	}
	tulisJSON(w, http.StatusOK, jawaban)
}

func main() {
	var port string

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/api/data", handleData)
	http.HandleFunc("/api/benchmark", handleBenchmark)

	port = os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server berjalan di http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
