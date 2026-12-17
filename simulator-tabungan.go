package main

import "fmt"

func main() {
	const maxBulan int = 600
	ulangProgram := "y"

	for ulangProgram == "y" || ulangProgram == "Y" {
		pilihanMode := 0
		for pilihanMode != 1 && pilihanMode != 2 {
			fmt.Println("\n=== SIMULATOR TABUNGAN & TARGET DANA ===")
			fmt.Println("1. Estimasi Waktu Tercapai Target")
			fmt.Println("2. Estimasi Kebutuhan Setoran Bulanan")
			fmt.Print("Pilih mode (1/2): ")
			fmt.Scan(&pilihanMode)

			if pilihanMode != 1 && pilihanMode != 2 {
				fmt.Println("Error: Pilihan mode harus 1 atau 2. Silakan coba lagi.")
			}
		}

		saldoAwal := -1.0
		for saldoAwal < 0 {
			fmt.Print("Masukkan saldo awal (>= 0): ")
			fmt.Scan(&saldoAwal)

			if saldoAwal < 0 {
				fmt.Println("Error: Saldo awal tidak boleh negatif.")
			}
		}

		targetDana := 0.0
		for targetDana <= saldoAwal {
			fmt.Print("Masukkan target dana (harus lebih besar dari saldo awal): ")
			fmt.Scan(&targetDana)

			if targetDana <= saldoAwal {
				fmt.Println("Error: Target dana harus lebih besar dari saldo awal.")
			}
		}

		bungaPersen := -1.0
		for bungaPersen < 0 {
			fmt.Print("Masukkan bunga per bulan dalam % (>= 0): ")
			fmt.Scan(&bungaPersen)

			if bungaPersen < 0 {
				fmt.Println("Error: Persentase bunga tidak boleh negatif.")
			}
		}

		if pilihanMode == 1 {
			setoranBulanan := 0.0
			for setoranBulanan <= 0 {
				fmt.Print("Masukkan setoran rutin per bulan (> 0): ")
				fmt.Scan(&setoranBulanan)

				if setoranBulanan <= 0 {
					fmt.Println("Error: Setoran bulanan harus lebih dari 0.")
				}
			}

			saldo := saldoAwal
			bulan := 0

			for saldo < targetDana && bulan < maxBulan {
				bulan++
				bungaBulan := saldo * (bungaPersen / 100.0)
				saldo = saldo + bungaBulan + setoranBulanan
				fmt.Printf("Bulan ke-%d | Saldo: %.2f\n", bulan, saldo)
			}

			if saldo >= targetDana {
				fmt.Printf("Target tercapai dalam %d bulan dengan saldo akhir: %.2f\n", bulan, saldo)
			} else {
				fmt.Printf("Batas simulasi %d bulan tercapai. Saldo saat ini: %.2f\n", maxBulan, saldo)
			}
		} else {
			jumlahBulan := 0
			for jumlahBulan <= 0 {
				fmt.Print("Masukkan target lama menabung dalam bulan (> 0): ")
				fmt.Scan(&jumlahBulan)

				if jumlahBulan <= 0 {
					fmt.Println("Error: Jumlah bulan harus lebih dari 0.")
				}
			}

			kebutuhanSetoran := (targetDana - saldoAwal) / float64(jumlahBulan)
			fmt.Printf("Estimasi kebutuhan setoran per bulan (dasar): %.2f\n", kebutuhanSetoran)
		}

		jawabUlang := ""
		for jawabUlang != "y" && jawabUlang != "Y" && jawabUlang != "n" && jawabUlang != "N" {
			fmt.Print("Apakah ingin melakukan simulasi lagi? (y/n): ")
			fmt.Scan(&jawabUlang)

			if jawabUlang != "y" && jawabUlang != "Y" && jawabUlang != "n" && jawabUlang != "N" {
				fmt.Println("Error: Masukkan hanya 'y' atau 'n'.")
			}
		}

		ulangProgram = jawabUlang
	}

	fmt.Println("Program selesai. Terima kasih!")
}
