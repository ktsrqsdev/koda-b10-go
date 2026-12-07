package ArraySlice

import "fmt"

func ArraySlice() {
    scores := []int{50, 75, 66, 20, 32, 90}

    data := []int{}

    for _, score := range scores {
        if score != 66 {
            data = append(data, score)
        }
    }

    posisi := 2

    hasil := []int{}

    for i := 0; i <= len(data); i++ {
        if i == posisi {
            hasil = append(hasil, 66)
            hasil = append(hasil, 88)
        }

        if i < len(data) {
            hasil = append(hasil, data[i])
        }
    }

    fmt.Println(hasil)
}