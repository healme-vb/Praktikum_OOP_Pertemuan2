package main

import (
	"fmt"
	"log"

	"praktikum/penyewaan"
)

func cetakStok(b *penyewaan.Buku) {
	fmt.Printf("Stok %q: %d\n", b.Judul(), b.StokTersedia())
}

func main() {
	novel, err := penyewaan.NewNovel("Laut Bercerita", 5000, 4, 379)
	if err != nil {
		log.Fatal(err)
	}

	komik, err := penyewaan.NewKomik("One Piece", 4000, 6, 108)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== Informasi Novel (embedding) ===")
	fmt.Println("Label:", novel.Label())
	fmt.Println("Info :", novel.Info())

	fmt.Println("\n=== Informasi Komik (field biasa) ===")
	fmt.Println("Label:", komik.Label())
	fmt.Println("Info :", komik.Info())

	fmt.Println("\n=== Eksperimen stok ===")
	// Langkah C nomor 3: akses struct yang di-embed secara eksplisit.
	cetakStok(&novel.Buku)

	// Langkah C nomor 2 (sengaja tidak aktif karena akan membuat program gagal compile):
	// cetakStok(novel)

	fmt.Println("\n=== Business rule penyewaan ===")
	if err := novel.Sewa(2); err != nil {
		fmt.Println("Penyewaan gagal:", err)
	} else {
		fmt.Println("Berhasil menyewa 2 novel.")
	}
	cetakStok(&novel.Buku)

	// Contoh business rule: permintaan melebihi stok harus ditolak.
	if err := komik.Sewa(10); err != nil {
		fmt.Println("Penyewaan komik ditolak:", err)
	}
}
