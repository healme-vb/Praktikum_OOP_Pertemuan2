package penyewaan_test

import (
	"errors"
	"testing"

	"praktikum/penyewaan"
)

func TestSewaBusinessRules(t *testing.T) {
	t.Run("jumlah 0 ditolak dan stok tidak berubah", func(t *testing.T) {
		b, err := penyewaan.NewBuku("Laskar Pelangi", 5000, 4)
		if err != nil {
			t.Fatalf("NewBuku gagal: %v", err)
		}

		err = b.Sewa(0)
		if !errors.Is(err, penyewaan.ErrJumlahTidakValid) {
			t.Fatalf("expected ErrJumlahTidakValid, got %v", err)
		}
		if b.StokTersedia() != 4 {
			t.Fatalf("stok berubah: expected 4, got %d", b.StokTersedia())
		}
	})

	t.Run("jumlah negatif ditolak dan stok tidak berubah", func(t *testing.T) {
		b, err := penyewaan.NewBuku("Laskar Pelangi", 5000, 4)
		if err != nil {
			t.Fatalf("NewBuku gagal: %v", err)
		}

		err = b.Sewa(-2)
		if !errors.Is(err, penyewaan.ErrJumlahTidakValid) {
			t.Fatalf("expected ErrJumlahTidakValid, got %v", err)
		}
		if b.StokTersedia() != 4 {
			t.Fatalf("stok berubah: expected 4, got %d", b.StokTersedia())
		}
	})

	t.Run("jumlah melebihi stok ditolak dan stok tidak berubah", func(t *testing.T) {
		b, err := penyewaan.NewBuku("Laskar Pelangi", 5000, 4)
		if err != nil {
			t.Fatalf("NewBuku gagal: %v", err)
		}

		err = b.Sewa(5)
		if !errors.Is(err, penyewaan.ErrStokTidakCukup) {
			t.Fatalf("expected ErrStokTidakCukup, got %v", err)
		}
		if b.StokTersedia() != 4 {
			t.Fatalf("stok berubah: expected 4, got %d", b.StokTersedia())
		}
	})

	t.Run("jumlah tersedia berhasil dan stok berkurang", func(t *testing.T) {
		b, err := penyewaan.NewBuku("Laskar Pelangi", 5000, 4)
		if err != nil {
			t.Fatalf("NewBuku gagal: %v", err)
		}

		if err := b.Sewa(2); err != nil {
			t.Fatalf("Sewa(2) seharusnya berhasil, got %v", err)
		}
		if b.StokTersedia() != 2 {
			t.Fatalf("expected stok 2, got %d", b.StokTersedia())
		}

		// Batas tepat sama dengan sisa stok.
		if err := b.Sewa(2); err != nil {
			t.Fatalf("Sewa(2) hingga stok habis seharusnya berhasil, got %v", err)
		}
		if b.StokTersedia() != 0 {
			t.Fatalf("expected stok 0, got %d", b.StokTersedia())
		}
	})

	t.Run("stok Novel tidak berubah saat penyewaan ditolak", func(t *testing.T) {
		n, err := penyewaan.NewNovel("Laut Bercerita", 5000, 3, 379)
		if err != nil {
			t.Fatalf("NewNovel gagal: %v", err)
		}

		if err := n.Sewa(0); !errors.Is(err, penyewaan.ErrJumlahTidakValid) {
			t.Fatalf("expected ErrJumlahTidakValid, got %v", err)
		}
		if err := n.Sewa(-1); !errors.Is(err, penyewaan.ErrJumlahTidakValid) {
			t.Fatalf("expected ErrJumlahTidakValid, got %v", err)
		}
		if err := n.Sewa(4); !errors.Is(err, penyewaan.ErrStokTidakCukup) {
			t.Fatalf("expected ErrStokTidakCukup, got %v", err)
		}
		if n.StokTersedia() != 3 {
			t.Fatalf("stok Novel berubah: expected 3, got %d", n.StokTersedia())
		}
	})

	t.Run("stok Komik tidak berubah saat penyewaan ditolak", func(t *testing.T) {
		k, err := penyewaan.NewKomik("One Piece", 4000, 6, 108)
		if err != nil {
			t.Fatalf("NewKomik gagal: %v", err)
		}

		if err := k.Sewa(0); !errors.Is(err, penyewaan.ErrJumlahTidakValid) {
			t.Fatalf("expected ErrJumlahTidakValid, got %v", err)
		}
		if err := k.Sewa(-3); !errors.Is(err, penyewaan.ErrJumlahTidakValid) {
			t.Fatalf("expected ErrJumlahTidakValid, got %v", err)
		}
		if err := k.Sewa(10); !errors.Is(err, penyewaan.ErrStokTidakCukup) {
			t.Fatalf("expected ErrStokTidakCukup, got %v", err)
		}
		if k.StokTersedia() != 6 {
			t.Fatalf("stok Komik berubah: expected 6, got %d", k.StokTersedia())
		}
	})
}

func TestConstructorValidations(t *testing.T) {
	t.Run("NewBuku", func(t *testing.T) {
		cases := []struct {
			name        string
			judul       string
			tarifHarian int64
			stok        int
			wantErr     bool
		}{
			{name: "judul kosong", judul: "", tarifHarian: 5000, stok: 2, wantErr: true},
			{name: "judul hanya spasi", judul: "   ", tarifHarian: 5000, stok: 2, wantErr: true},
			{name: "tarif nol", judul: "Buku A", tarifHarian: 0, stok: 2, wantErr: true},
			{name: "tarif negatif", judul: "Buku A", tarifHarian: -1000, stok: 2, wantErr: true},
			{name: "stok negatif", judul: "Buku A", tarifHarian: 5000, stok: -1, wantErr: true},
			{name: "valid dengan stok nol", judul: "Buku A", tarifHarian: 5000, stok: 0, wantErr: false},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				b, err := penyewaan.NewBuku(tc.judul, tc.tarifHarian, tc.stok)
				if tc.wantErr {
					if err == nil {
						t.Fatalf("expected error, got nil")
					}
					if b != nil {
						t.Fatalf("expected nil Buku on error, got %+v", b)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if b == nil {
					t.Fatalf("expected non-nil Buku")
				}
			})
		}
	})

	t.Run("NewNovel", func(t *testing.T) {
		cases := []struct {
			name          string
			judul         string
			tarifHarian   int64
			stok          int
			jumlahHalaman int
			wantErr       bool
		}{
			{name: "jumlah halaman nol", judul: "Novel A", tarifHarian: 5000, stok: 2, jumlahHalaman: 0, wantErr: true},
			{name: "jumlah halaman negatif", judul: "Novel A", tarifHarian: 5000, stok: 2, jumlahHalaman: -50, wantErr: true},
			{name: "judul kosong diteruskan dari NewBuku", judul: "  ", tarifHarian: 5000, stok: 2, jumlahHalaman: 200, wantErr: true},
			{name: "valid", judul: "Novel A", tarifHarian: 5000, stok: 2, jumlahHalaman: 200, wantErr: false},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				n, err := penyewaan.NewNovel(tc.judul, tc.tarifHarian, tc.stok, tc.jumlahHalaman)
				if tc.wantErr {
					if err == nil {
						t.Fatalf("expected error, got nil")
					}
					if n != nil {
						t.Fatalf("expected nil Novel on error, got %+v", n)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if n == nil {
					t.Fatalf("expected non-nil Novel")
				}
			})
		}
	})

	t.Run("NewKomik", func(t *testing.T) {
		cases := []struct {
			name        string
			judul       string
			tarifHarian int64
			stok        int
			volume      int
			wantErr     bool
		}{
			{name: "volume nol", judul: "Komik A", tarifHarian: 4000, stok: 3, volume: 0, wantErr: true},
			{name: "volume negatif", judul: "Komik A", tarifHarian: 4000, stok: 3, volume: -1, wantErr: true},
			{name: "tarif tidak valid diteruskan dari NewBuku", judul: "Komik A", tarifHarian: 0, stok: 3, volume: 1, wantErr: true},
			{name: "valid", judul: "Komik A", tarifHarian: 4000, stok: 3, volume: 1, wantErr: false},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				k, err := penyewaan.NewKomik(tc.judul, tc.tarifHarian, tc.stok, tc.volume)
				if tc.wantErr {
					if err == nil {
						t.Fatalf("expected error, got nil")
					}
					if k != nil {
						t.Fatalf("expected nil Komik on error, got %+v", k)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if k == nil {
					t.Fatalf("expected non-nil Komik")
				}
			})
		}
	})
}
