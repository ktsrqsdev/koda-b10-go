package main

import "fmt"

func hitungLuasLingkaran(r int, phi float32) float32 {
	return float32(r) * float32(r) * phi
}

func hitungKelilingLingkaran(r int, phi float32) float32 {
	return 2 * phi * float32(r)
}
func LuasKelilingLingkaran() (out1 float32, out2 float32) {
	out1 = hitungLuasLingkaran(2, 3.14)
	out2 = hitungKelilingLingkaran(7, 3.14)
	return out1, out2
}
func main() {
	luas, keliling := LuasKelilingLingkaran()
	fmt.Printf("Luas: %f, Keliling: %f", luas, keliling)

}
