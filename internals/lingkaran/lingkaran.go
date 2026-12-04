package lingkaran

func HitungLuasLingkaran(r float32) float32 {
	return r * r * 3.14
}

func HitungKelilingLingkaran(r float32) float32 {
	return 2.0 * 3.14 * r
}

func HitungKelilingDanLuas(r float32) (keliling float32, luas float32) {
	keliling = HitungKelilingLingkaran(r)
	luas = HitungLuasLingkaran(r)
	return
}
