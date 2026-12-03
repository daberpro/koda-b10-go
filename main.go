package main

import (
	"fmt"
)

func hitungLuasLingkaran(r uint32) float32 {
	return float32(r*r) * 3.14
}

func hitungKelilingLingkaran(r uint32) float32 {
	return 2.0 * 3.14 * float32(r)
}

func hitungKelilingDanLuas(r uint32) (keliling float32, luas float32) {
	keliling = hitungKelilingLingkaran(r)
	luas = hitungLuasLingkaran(r)
	return
}

func main() {
	const jariJari uint32 = 4
	keliling, luas := hitungKelilingDanLuas(jariJari)
	fmt.Printf("Jari - jari : %d, luas: %.4f, keliling: %.4f", jariJari, keliling, luas)
}
