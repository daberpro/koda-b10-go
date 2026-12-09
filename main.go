package main

// func main() {
//
// 	checkIfNotDigit := regexp.MustCompile(`[0-9]+`)
//
// 	scan := bufio.NewScanner(os.Stdin)
//
// 	fmt.Println("pilih menu : ")
// 	fmt.Println("0. Exit ")
// 	fmt.Println("1. Hitung luas dan keliling lingkaran")
// 	fmt.Println("2. Membuat segitiga siku - siku terbalik")
// 	fmt.Println("3. Simple user struct")
// 	fmt.Println("4. Simple user from users")
// 	fmt.Println("5. Panic handling using recover")
// 	fmt.Println("6. Struct method")
// 	fmt.Println("7. Interface checkout")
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
// 				keliling, luas := lingkaran.HitungKelilingDanLuas(float32(jariJari))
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
// 				errSegitiga := segitiga.SegitigaSikuSikuTerbalik(tinggi)
// 				if errSegitiga != nil {
// 					fmt.Printf("Error: %s", errSegitiga.Error())
// 					break
// 				}
// 			}
//
// 		case "3":
//
// 			user := structure.Data{
// 				Nama:             "Ari susanto",
// 				Foto:             "foto.jpg",
// 				Email:            "ari.susanto.dev@gmail.com",
// 				Umur:             20,
// 				NoTelp:           "0888888888",
// 				StatusPernikahan: false,
// 				RiwayatPendidikan: []structure.Pendidikan{
// 					{Nama: "SMA 01 SKD", Jurusan: "MIPA"},
// 					{Nama: "STMIK PTK", Jurusan: "TI"},
// 				},
// 			}
// 			fmt.Printf("Nama: %s\nFoto: %s\nEmail: %s\nUmur: %d\nNoTelp: %s\nStatusPernikahan: %v\n", user.Nama, user.Foto, user.Email, user.Umur, user.NoTelp, user.StatusPernikahan)
// 			fmt.Println("Pendidikan: ")
// 			for _, p := range user.RiwayatPendidikan {
// 				fmt.Printf("Nama sekolah: %s, Jurusan: %s\n", p.Nama, p.Jurusan)
// 			}
// 		case "4":
// 			users := []string{"John", "Jack", "Starla", "Johny deep", "alex smith", "granda smith"}
// 			for _, usr := range users {
// 				fmt.Printf("User name: %s\n", usr)
// 			}
// 			fmt.Print("\nSearch user by name: ")
// 			if scan.Scan() {
// 				user := scan.Text()
// 				result := searching.SearchUserFromUsers(users, user)
//
// 				fmt.Println("Match user by name: ")
// 				for _, usrFiltered := range result {
// 					fmt.Printf("User name: %s\n", usrFiltered)
// 				}
// 			}
// 		case "5":
//
// 			fmt.Print("Masukan file path relative: ")
// 			if scan.Scan() {
// 				errRead := panichandle.ReadFile(scan.Text())
// 				if errRead != nil {
// 					fmt.Println(errRead.Error())
// 				}
// 			}
// 		case "6":
//
// 			var person *person.Person = person.NewPerson("Ari", "Depok, Jawa Barat", "+62888888888")
// 			person.Greet()
// 			person.SetName("Andi")
// 			person.Greet()
//
// 		case "7":
//
// 			m1 := checkout.NewBank()
// 			m2 := checkout.NewOnline()
// 			m3 := checkout.NewFake()
//
// 			prices := []int{10, 25, 31, 42}
// 			checkout.Checkout(m1, prices)
// 			checkout.Checkout(m2, prices)
// 			checkout.Checkout(m3, prices)
//
// 			fmt.Println("========== Fake ============")
// 			m3.PrintTotals()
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
// 		fmt.Println("3. Simple user struct")
// 		fmt.Println("4. Simple user from users")
// 		fmt.Println("5. Panic handling using recover")
// 		fmt.Println("6. Struct method")
// 		fmt.Println("7. Interface checkout")
//
// 		fmt.Print("Masukan input anda: ")
//
// 	}
//
// 	if scanErr := scan.Err(); scanErr != nil {
// 		fmt.Printf("Error: %s", scanErr.Error())
// 	}
//
// }

func main() {

	// 	messages := []whiteboard.Message{
	// 		whiteboard.NewMessage("John", "Don't forget buy milk"),
	// 		whiteboard.NewMessage("Yosheron", "the strawberry cake is mine"),
	// 		whiteboard.NewMessage("Jheason", "whos eat my nugget!"),
	// 	}
	//
	// 	cmessage := make(chan whiteboard.Message)
	// 	go whiteboard.SendMessage(messages, cmessage)
	// 	whiteboard.WhiteBoard(cmessage)

	// cint := make(chan int)
	// go Producer(cint)
	// Consumer(cint)

	// dailylife.BeginRoutine()
	// coroutine.MainCoro()
}
