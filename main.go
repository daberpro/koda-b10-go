package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

func hitungLuasLingkaran(r float32) float32 {
	return r * r * 3.14
}

func hitungKelilingLingkaran(r float32) float32 {
	return 2.0 * 3.14 * r
}

func hitungKelilingDanLuas(r float32) (keliling float32, luas float32) {
	keliling = hitungKelilingLingkaran(r)
	luas = hitungLuasLingkaran(r)
	return
}

func segitigaSikuSikuTerbalik(tinggi int) error {
	if tinggi < 3 {
		return errors.New("Tinggi tidak boleh kurang dari 3")
	}

	for t := tinggi; t > 0; t-- {
		var result strings.Builder
		result.WriteString("")
		for i := 0; i < t; i++ {
			result.WriteString("*")
		}
		fmt.Println(result)
	}

	return nil
}

func sisipkanAngka(scores []int) []int {
	indexOf66 := slices.Index(scores, 66)
	leftSlice := make([]int, indexOf66+1)
	rightSlice := scores[indexOf66+1:]
	copy(leftSlice, scores)
	leftSlice = append(leftSlice, 88)
	leftSlice = append(leftSlice, rightSlice...)
	return leftSlice
}

type pendidikan struct {
	Nama    string
	Jurusan string
}

type data struct {
	Nama              string
	Foto              string
	Email             string
	Umur              uint
	NoTelp            string
	StatusPernikahan  bool
	RiwayatPendidikan []pendidikan
}

func main() {

	// scores := []int{50, 75, 20, 32, 90, 66}
	// fmt.Println(sisipkanAngka(scores))

	// 	checkIfNotDigit := regexp.MustCompile(`[0-9]+`)
	//
	// 	scan := bufio.NewScanner(os.Stdin)
	//
	// 	fmt.Println("pilih menu : ")
	// 	fmt.Println("0. Exit ")
	// 	fmt.Println("1. Hitung luas dan keliling lingkaran")
	// 	fmt.Println("2. Membuat segitiga siku - siku terbalik")
	// 	fmt.Print("Masukan input anda: ")
	// 	for scan.Scan() {
	//
	// 		input := scan.Text()
	//
	// 		switch input {
	// 		case "1":
	//
	// 			fmt.Print("Masukan jari - jari: ")
	// 			if scan.Scan() {
	// 				inputJariJari := scan.Text()
	// 				if !checkIfNotDigit.Match([]byte(inputJariJari)) {
	// 					fmt.Println("Harap masukan input yang sesuai!")
	// 					break
	// 				}
	// 				jariJari, _ := strconv.Atoi(inputJariJari)
	// 				keliling, luas := hitungKelilingDanLuas(float32(jariJari))
	// 				fmt.Printf("Jari - jari : %d, luas: %.4f, keliling: %.4f \n", jariJari, keliling, luas)
	// 			}
	//
	// 		case "2":
	//
	// 			fmt.Print("Masukan tinggi segitiga: ")
	// 			if scan.Scan() {
	//
	// 				inputTinggi := scan.Text()
	// 				if !checkIfNotDigit.Match([]byte(inputTinggi)) {
	// 					fmt.Println("Harap masukan input yang sesuai!")
	// 					break
	// 				}
	// 				tinggi, _ := strconv.Atoi(inputTinggi)
	// 				errSegitiga := segitigaSikuSikuTerbalik(tinggi)
	// 				if errSegitiga != nil {
	// 					fmt.Printf("Error: %s", errSegitiga.Error())
	// 					break
	// 				}
	// 			}
	//
	// 		case "0":
	// 			return
	//
	// 		default:
	// 			fmt.Println("Input yang dimasukan salah silahkan masukan input yang sesuai!")
	// 		}
	//
	// 		fmt.Println("pilih menu : ")
	// 		fmt.Println("0. Exit ")
	// 		fmt.Println("1. Hitung luas dan keliling lingkaran")
	// 		fmt.Println("2. Membuat segitiga siku - siku terbalik")
	// 		fmt.Print("Masukan input anda: ")
	//
	// 	}
	//
	// 	if scanErr := scan.Err(); scanErr != nil {
	// 		fmt.Printf("Error: %s", scanErr.Error())
	// 	}

}
