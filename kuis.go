package main

import "fmt"

func rataRata(n [5]int) float64 {
	total := 0
	for i := 0; i < 5; i++ {
		total += n[i]
	}
	return float64(total) / 5
}

func jumlahRemedial(n [5]int) int {
	jumlah := 0
	for i := 0; i < 5; i++ {
		if n[i] < 65 {
			jumlah++
		}
	}
	return jumlah
}

func main() {
	n := [5]int{70, 55, 80, 60, 91}

	fmt.Println("Rata-rata:", rataRata(n))
	fmt.Println("Remedial:", jumlahRemedial(n))

	for i := 0; i < 5; i++ {
		if n[i] < 65 {
			fmt.Println("Mahasiswa", i+1, ":", n[i])
		}
	}
}
