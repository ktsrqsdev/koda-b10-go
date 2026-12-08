package StructIdentity

import "fmt"

func StructIdentity() {
	kautsar := identity{
		nama:             "Kautsar Qaris Septyawan",
		foto:             "./img/foto.jpg",
		email:            "kautsarqs@gmail.com",
		umur:             23,
		nomorTelepon:     "+6285750404880",
		statusPernikahan: false,
		riwayatPendidikan: []pendidikan{
			{nama: "SMKN 1 TEBAS", jurusan: "Rekayasa Perangkat Lunak"},
			{nama: "STMIK Pontianak", jurusan: "Teknik Informatika"},
		},
	}
	
	fmt.Printf("Nama: %s\n", kautsar.nama)
	fmt.Printf("Foto: %s\n", kautsar.foto)
	fmt.Printf("Email: %s\n", kautsar.email)
	fmt.Printf("Umur: %d\n", kautsar.umur)
	fmt.Printf("Nomor Telepon: %s\n", kautsar.nomorTelepon)
	if kautsar.statusPernikahan == false {
		fmt.Printf("Status Pernikahan: Belum Menikah\n")
	} else {
		fmt.Printf("Status Pernikahan: Sudah Menikah\n")
	}
	fmt.Printf("Riwayat Pendidikan 1 di %s jurusan %s \n", kautsar.riwayatPendidikan[0].nama, kautsar.riwayatPendidikan[0].jurusan)
	fmt.Printf("Riwayat Pendidikan 2 di %s jurusan %s \n", kautsar.riwayatPendidikan[1].nama, kautsar.riwayatPendidikan[1].jurusan)
}

type pendidikan struct {
	nama    string
	jurusan string
}

type identity struct {
	nama              string
	foto              string
	email             string
	umur              uint
	nomorTelepon      string
	statusPernikahan  bool
	riwayatPendidikan []pendidikan
}
