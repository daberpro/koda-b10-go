package structure

type Pendidikan struct {
	Nama    string
	Jurusan string
}

type Data struct {
	Nama              string
	Foto              string
	Email             string
	Umur              uint
	NoTelp            string
	StatusPernikahan  bool
	RiwayatPendidikan []Pendidikan
}
