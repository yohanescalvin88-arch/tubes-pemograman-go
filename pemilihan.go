package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

func inputTeks(pesan string) string {
	fmt.Print(pesan)
	for {
		teks, _ := reader.ReadString('\n')
		teks = strings.TrimSpace(teks)
		if teks != "" {
			return teks
		}
	}
}

func inputKandidat() ([]string, []string) {
	var n int
	fmt.Print("Mau berapa kandidat? (bebas, >0): ")
	fmt.Scan(&n)
	for n <= 0 {
		fmt.Println("Harus lebih dari 0!")
		fmt.Print("Mau berapa kandidat? : ")
		fmt.Scan(&n)
	}

	kandidat := make([]string, n)
	visiMisi := make([]string, n)
	for i := 0; i < n; i++ {
		kandidat[i] = inputTeks(fmt.Sprintf("Kandidat %d: ", i+1))
		visiMisi[i] = inputTeks("Visi misi " + kandidat[i] + ": ")
	}

	for {
		fmt.Println("\n--- Daftar Kandidat Saat Ini ---")
		for i, k := range kandidat {
			fmt.Printf("%d. %s\n", i+1, k)
			fmt.Printf("   Visi misi: %s\n", visiMisi[i])
		}
		fmt.Print("Apakah nama dan visi misi sudah benar? (y/n): ")
		var konfirmasi string
		fmt.Scan(&konfirmasi)
		konfirmasi = strings.ToLower(konfirmasi)

		if konfirmasi == "y" || konfirmasi == "ya" {
			break
		}

		var nomor int
		fmt.Printf("Mau koreksi nomor berapa (1-%d, 0 untuk tambah kandidat baru): ", n)
		fmt.Scan(&nomor)

		if nomor == 0 {
			namaBaru := inputTeks("Masukkan nama kandidat baru: ")
			visiBaru := inputTeks("Visi misi " + namaBaru + ": ")
			kandidat = append(kandidat, namaBaru)
			visiMisi = append(visiMisi, visiBaru)
			n = len(kandidat)
			fmt.Println("Kandidat baru berhasil ditambah!")
		} else if nomor >= 1 && nomor <= n {
			var ubah int
			fmt.Println("Mau ubah apa?")
			fmt.Println("1. Nama saja")
			fmt.Println("2. Visi misi saja")
			fmt.Println("3. Nama dan visi misi")
			fmt.Print("Pilih (1-3): ")
			fmt.Scan(&ubah)

			if ubah == 1 {
				kandidat[nomor-1] = inputTeks(fmt.Sprintf("Masukkan nama baru untuk kandidat %d: ", nomor))
				fmt.Println("Nama berhasil dikoreksi!")
			} else if ubah == 2 {
				visiMisi[nomor-1] = inputTeks("Visi misi baru: ")
				fmt.Println("Visi misi berhasil dikoreksi!")
			} else if ubah == 3 {
				kandidat[nomor-1] = inputTeks(fmt.Sprintf("Masukkan nama baru untuk kandidat %d: ", nomor))
				visiMisi[nomor-1] = inputTeks("Visi misi baru: ")
				fmt.Println("Nama dan visi misi berhasil dikoreksi!")
			} else {
				fmt.Println("Pilihan tidak valid!")
			}
		} else {
			fmt.Println("Nomor tidak valid!")
		}
	}
	return kandidat, visiMisi
}

func inputJumlahPemilih() int {
	var jumlah int
	fmt.Print("\nMasukkan jumlah pemilih: ")
	fmt.Scan(&jumlah)
	for jumlah <= 0 {
		fmt.Print("Harus >0, masukkan lagi: ")
		fmt.Scan(&jumlah)
	}
	return jumlah
}

func prosesPemungutanSuara(jumlah int, kandidat []string, visiMisi []string) []int {
	suara := make([]int, len(kandidat))

	if len(kandidat) == 1 {
		fmt.Printf("\nHanya ada 1 kandidat (%s), %d suara otomatis untuk dia.\n", kandidat[0], jumlah)
		suara[0] = jumlah
		return suara
	}

	for i := 1; i <= jumlah; i++ {
		var pilih int
		fmt.Printf("\nPemilih ke-%d\n", i)
		for idx, nama := range kandidat {
			fmt.Printf("  %d. %s\n", idx+1, nama)
			fmt.Printf("     Visi misi: %s\n", visiMisi[idx])
		}
		fmt.Printf("Pilih (1-%d): ", len(kandidat))
		fmt.Scan(&pilih)

		for pilih < 1 || pilih > len(kandidat) {
			fmt.Printf("Tidak valid! Pilih 1-%d: ", len(kandidat))
			fmt.Scan(&pilih)
		}
		suara[pilih-1]++
		fmt.Printf("-> Suara untuk %s diterima\n", kandidat[pilih-1])
	}
	return suara
}

func tampilRekap(kandidat []string, suara []int, total int) {
	fmt.Println("\n=== REKAP HASIL ===")
	fmt.Printf("Total pemilih: %d\n", total)
	for i := 0; i < len(kandidat); i++ {
		persen := 0.0
		if total > 0 {
			persen = float64(suara[i]) / float64(total) * 100
		}
		fmt.Printf("%d. %s: %d suara (%.2f%%)\n", i+1, kandidat[i], suara[i], persen)
	}
}

func tentukanPemenang(kandidat []string, suara []int) []int {
	fmt.Println("\n=== HASIL AKHIR ===")
	if len(kandidat) == 1 {
		fmt.Printf("Pemenang otomatis: %s\n", kandidat[0])
		return nil
	}

	max := suara[0]
	for _, s := range suara {
		if s > max {
			max = s
		}
	}

	var pemenang []string
	var indexSeri []int
	for i, s := range suara {
		if s == max {
			pemenang = append(pemenang, kandidat[i])
			indexSeri = append(indexSeri, i)
		}
	}

	if len(pemenang) == 1 {
		fmt.Printf("Pemenang: %s dengan %d suara\n", pemenang[0], max)
		return nil
	} else {
		fmt.Println("HASIL SERI!")
		fmt.Printf("Seri antara: %s\n", strings.Join(pemenang, ", "))
		fmt.Printf("Masing-masing %d suara\n", max)
		return indexSeri
	}
}

func main() {
	fmt.Println("=== SIMULASI PEMILIHAN KETUA KELAS ===")
	kandidat, visiMisi := inputKandidat()
	jumlah := inputJumlahPemilih()

	putaran := 1
	maksPutaran := 3
	for {
		if putaran > 1 {
			fmt.Printf("\n=== PUTARAN KE-%d ===\n", putaran)
			fmt.Println("Kandidat yang tersisa")
			fmt.Printf("Jumlah pemilih masih sama (%d orang)? (y/n): ", jumlah)
			var sama string
			fmt.Scan(&sama)
			sama = strings.ToLower(sama)
			if sama == "n" || sama == "tidak" {
				jumlah = inputJumlahPemilih()
			}
		}

		suara := prosesPemungutanSuara(jumlah, kandidat, visiMisi)
		tampilRekap(kandidat, suara, jumlah)
		seri := tentukanPemenang(kandidat, suara)

		if seri == nil {
			break
		}

		if putaran >= maksPutaran {
			fmt.Printf("\nSudah %d putaran masih seri juga.\n", maksPutaran)
			fmt.Println("Silakan tentukan pemenangnya lewat musyawarah.")
			break
		}

		var kandidatBaru []string
		var visiBaru []string
		for _, idx := range seri {
			kandidatBaru = append(kandidatBaru, kandidat[idx])
			visiBaru = append(visiBaru, visiMisi[idx])
		}
		kandidat = kandidatBaru
		visiMisi = visiBaru
		putaran++
	}
}
