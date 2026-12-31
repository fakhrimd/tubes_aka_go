# Tubes AKA - Topik 62: Perkalian Matriks (Iteratif vs Strassen) - Backend Go

## Menjalankan
1. Buka folder ini (yang langsung berisi main.go dan go.mod) di VS Code.
2. Di terminal VS Code:  go run .
3. Buka http://localhost:8080 di browser.

## Struktur
- data.go        data BPS Jawa Barat 2025
- algoritma.go   pembentukan matriks, perkalian iteratif, Strassen rekursif
- main.go        server HTTP + API (/api/data, /api/benchmark)
- static/index.html  antarmuka web (di-embed ke program)
