package main

// Menyimpan data wilayah di Jawa Barat.
type Wilayah struct {
	Nama     string
	Penduduk float64
	Luas     float64
}

var daftarWilayah = []Wilayah{
	{"Bogor", 5721620, 2991.78},
	{"Sukabumi", 2852110, 4163.82},
	{"Cianjur", 2610320, 3631.97},
	{"Bandung", 3783210, 1740.84},
	{"Garut", 2748700, 3101.13},
	{"Tasikmalaya", 1933810, 2706.97},
	{"Ciamis", 1266330, 1595.94},
	{"Kuningan", 1225490, 1193.45},
	{"Cirebon", 2413810, 1073.77},
	{"Majalengka", 1363760, 1331.55},
	{"Sumedang", 1195530, 1566.20},
	{"Indramayu", 1932520, 2076.27},
	{"Subang", 1675520, 2168.91},
	{"Purwakarta", 1062970, 993.09},
	{"Karawang", 2581250, 1916.06},
	{"Bekasi", 3303020, 1255.00},
	{"Bandung Barat", 1907820, 1283.44},
	{"Pangandaran", 436490, 1128.12},
	{"Kota Bogor", 1083780, 111.37},
	{"Kota Sukabumi", 370680, 48.31},
	{"Kota Bandung", 2548780, 166.59},
	{"Kota Cirebon", 347540, 39.40},
	{"Kota Bekasi", 2648270, 213.04},
	{"Kota Depok", 2167960, 199.91},
	{"Kota Cimahi", 606380, 42.43},
	{"Kota Tasikmalaya", 759370, 182.96},
	{"Kota Banjar", 211960, 131.01},
}

// Menghitung kepadatan penduduk suatu wilayah.
func hitungKepadatan(w Wilayah) float64 {
	return w.Penduduk / w.Luas
}
