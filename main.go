package main

import "fmt"

const pi float32 = 3.14
func hitungLuasLingkaran(r int) float32 {
	return float32(r) * float32(r) * pi
}

func hitungKelilingLingkaran(r int) float32 {
	return 2 * pi * float32(r)
}
func LuasKelilingLingkaran(r int) (out1 float32, out2 float32) {
	out1 = hitungLuasLingkaran(r)
	out2 = hitungKelilingLingkaran(r)
	return out1, out2
}
func main() {
	luas, keliling := LuasKelilingLingkaran(7)
	fmt.Printf("Luas: %f, Keliling: %f", luas, keliling)

}
