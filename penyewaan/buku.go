package penyewaan

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrStokTidakCukup   = errors.New("stok tidak cukup")
	ErrJumlahTidakValid = errors.New("jumlah sewa harus lebih dari nol")
)

// Buku menyimpan data dan perilaku umum koleksi yang dapat disewakan.
type Buku struct {
	judul       string
	tarifHarian int64
	stok        int
}

// NewBuku membuat Buku setelah memvalidasi data dasarnya.
func NewBuku(judul string, tarifHarian int64, stok int) (*Buku, error) {
	judul = strings.TrimSpace(judul)

	if judul == "" {
		return nil, errors.New("judul tidak boleh kosong")
	}
	if tarifHarian <= 0 {
		return nil, errors.New("tarif harian harus lebih dari nol")
	}
	if stok < 0 {
		return nil, errors.New("stok tidak boleh negatif")
	}

	return &Buku{
		judul:       judul,
		tarifHarian: tarifHarian,
		stok:        stok,
	}, nil
}

func (b *Buku) Judul() string      { return b.judul }
func (b *Buku) TarifHarian() int64 { return b.tarifHarian }
func (b *Buku) StokTersedia() int  { return b.stok }

// Label menghasilkan nama dasar buku.
func (b *Buku) Label() string {
	return b.judul
}

// Info memanggil Label milik Buku melalui receiver Buku.
func (b *Buku) Info() string {
	return fmt.Sprintf("%s - Rp%d/hari", b.Label(), b.tarifHarian)
}

// Sewa menjaga business rule: jumlah harus positif dan tidak boleh melebihi stok.
func (b *Buku) Sewa(jumlah int) error {
	if jumlah <= 0 {
		return ErrJumlahTidakValid
	}
	if jumlah > b.stok {
		return fmt.Errorf("%w: tersedia %d, diminta %d", ErrStokTidakCukup, b.stok, jumlah)
	}

	b.stok -= jumlah
	return nil
}

// Novel meng-embed Buku. Method dan field yang dipromosikan dapat diakses
// melalui Novel, tetapi Novel bukan subtype Buku.
type Novel struct {
	Buku
	jumlahHalaman int
}

// NewNovel memvalidasi data Novel dan data Buku yang di-embed.
func NewNovel(judul string, tarifHarian int64, stok, jumlahHalaman int) (*Novel, error) {
	if jumlahHalaman <= 0 {
		return nil, errors.New("jumlah halaman harus lebih dari nol")
	}

	buku, err := NewBuku(judul, tarifHarian, stok)
	if err != nil {
		return nil, err
	}

	return &Novel{
		Buku:          *buku,
		jumlahHalaman: jumlahHalaman,
	}, nil
}

func (n *Novel) JumlahHalaman() int { return n.jumlahHalaman }

// Label milik Novel men-shadow Label yang dipromosikan dari Buku.
func (n *Novel) Label() string {
	return fmt.Sprintf("%s (%d halaman)", n.Buku.Judul(), n.jumlahHalaman)
}

// Komik menyimpan Buku sebagai field biasa, bukan embedding.
type Komik struct {
	buku   Buku
	volume int
}

// NewKomik memvalidasi data Komik dan data Buku yang disimpan sebagai field.
func NewKomik(judul string, tarifHarian int64, stok, volume int) (*Komik, error) {
	if volume < 1 {
		return nil, errors.New("volume komik minimal 1")
	}

	buku, err := NewBuku(judul, tarifHarian, stok)
	if err != nil {
		return nil, err
	}

	return &Komik{
		buku:   *buku,
		volume: volume,
	}, nil
}

func (k *Komik) Volume() int { return k.volume }

// Karena Buku adalah field biasa, method berikut perlu diteruskan secara eksplisit.
func (k *Komik) Label() string {
	return k.buku.Label()
}

func (k *Komik) Info() string {
	return k.buku.Info()
}

func (k *Komik) StokTersedia() int {
	return k.buku.StokTersedia()
}

func (k *Komik) Sewa(jumlah int) error {
	return k.buku.Sewa(jumlah)
}
