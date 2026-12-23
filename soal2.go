package main

import "fmt"

func totalToko(t [3]int) int {
	total := 0
	for i := 0; i < 3; i++ {
		total += t[i]
	}
	return total
}

func main() {
	jual := [3][3]int{
		{5, 7, 6},
		{8, 4, 9},
		{3, 11, 5},
	}

	terbesar := 0
	pemenang := 0

	for i := 0; i < 3; i++ {
		total := totalToko(jual[i])

		fmt.Println("Total toko", i+1, ":", total)

		if total < 20 {
			fmt.Println("Perlu Evaluasi")
		} else {
			fmt.Println("Baik")
		}

		if total > terbesar {
			terbesar = total
			pemenang = i + 1
		}
	}

	fmt.Println("Pemenang: Toko", pemenang)
}
