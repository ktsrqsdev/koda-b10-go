package ArraySlice

import (
	"fmt"
	"slices"
)

func TampilkanScores() {

	scores1 := []int{50, 75, 66, 20, 32, 90}
	scores2 := []int{66, 50, 75, 20, 32, 90}
	scores3 := []int{50, 75, 20, 32, 90, 66}

	semua := [][]int{scores1, scores2, scores3}

	for i, scores := range semua {
		index := slices.Index(scores, 66)
		posisi := index + 1

		hasil := []int{}
		hasil = append(hasil, scores[:posisi]...)
		hasil = append(hasil, 88)
		hasil = append(hasil, scores[posisi:]...)

		fmt.Printf("=== Slice %d ===\n", i+1)
		fmt.Println("Sebelum:", scores)

		for _, score := range hasil {
			fmt.Println(score)
		}

		fmt.Println("Sesudah:", hasil)
	}
}