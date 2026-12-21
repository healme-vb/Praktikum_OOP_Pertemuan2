# Praktikum OOP Go - Pertemuan 2
## Studi kasus: Sistem Penyewaan Novel dan Komik

Project ini dibuat dari awal dengan Go dan standard library. Desainnya memperagakan dua bentuk komposisi:
- `Novel` meng-embed `Buku`.
- `Komik` menyimpan `Buku` sebagai field biasa bernama `buku`.

## 1. Struktur folder

```text
praktikum/
├── go.mod
├── compose.yaml
├── main.go
├── README.md
└── penyewaan/
    ├── buku.go
    └── buku_test.go
```

## 2. Business rule

Method `Buku.Sewa(jumlah int) error` menjaga aturan:
1. Jumlah yang disewa harus lebih dari nol.
2. Jumlah yang disewa tidak boleh melebihi stok tersedia.
3. Jika valid, stok dikurangi sesuai jumlah sewa.

Validasi data awal juga dilakukan oleh `NewBuku`, `NewNovel`, dan `NewKomik`.

## 3. Langkah A - Perbandingan desain

### A. Struct embedding

`Novel` memiliki deklarasi `Buku` tanpa nama field tambahan:

```go
type Novel struct {
    Buku
    jumlahHalaman int
}
```

Method yang diekspor milik `Buku`, seperti `Judul()`, `TarifHarian()`, `StokTersedia()`, `Label()`, `Info()`, dan `Sewa(jumlah int) error`, dipromosikan sehingga dapat dipanggil melalui `novel.Info()` atau `novel.Sewa(2)`. Embedded field `Buku` sendiri dapat diakses secara eksplisit dari luar package melalui `novel.Buku` (misalnya `&novel.Buku`), tetapi field-field internal di dalamnya (`judul`, `tarifHarian`, `stok`) tetap unexported sehingga enkapsulasi data `Buku` tetap terjaga dan dari luar package hanya method yang diekspor yang dapat dipanggil.

Kelebihan:
- Kode lebih ringkas karena method dari `Buku` dipromosikan.
- Cocok ketika tipe luar memang ingin mengekspos perilaku komponen yang disematkan.

Risiko:
- API tipe luar dapat menjadi lebih luas dari yang direncanakan.
- Nama method yang sama pada `Novel` akan men-shadow method yang dipromosikan.
- Embedding tidak menjadikan `Novel` sebagai subtype `Buku`.

### B. Field biasa (komposisi eksplisit)

`Komik` menyimpan `Buku` sebagai field bernama:

```go
type Komik struct {
    buku Buku
    volume int
}
```

Method dipanggil melalui field, misalnya `komik.buku.Info()` dari dalam package. Dari luar package, field `buku` tidak diekspor, sehingga pemanggil menggunakan method forwarding seperti `komik.Info()` yang meneruskan panggilan ke `k.buku.Info()`.

Kelebihan:
- API `Komik` dapat dikendalikan secara eksplisit.
- Detail internal `Buku` disembunyikan.
- Tidak ada promosi method yang tidak disengaja.

Risiko:
- Perlu menulis forwarding method untuk setiap perilaku yang ingin tersedia dari luar.

### C. Perbedaan dengan inheritance Java

Embedding bukan inheritance dan tidak membentuk hubungan subtype. Di Java, objek subclass dapat diperlakukan sebagai instance superclass dan method override mendukung dynamic dispatch. Pada Go, `*Novel` tidak otomatis dapat diberikan ke parameter bertipe `*Buku`. Polimorfisme Go umumnya dibuat melalui interface yang dipenuhi secara implisit.

## 4. Langkah B - Implementasi

Implementasi akhir yang tersedia di workspace menerapkan kedua bentuk komposisi secara berdampingan:
- `Buku` memiliki field unexported (`judul`, `tarifHarian`, `stok`), getter (`Judul()`, `TarifHarian()`, `StokTersedia()`), method `Label()` dan `Info()`, serta `Sewa(jumlah int) error`.
- `Novel` meng-embed `Buku` dan mempunyai `Label()` sendiri yang menambahkan jumlah halaman.
- `Komik` memakai field biasa unexported (`buku Buku`) dan memiliki forwarding method `Label()`, `Info()`, `StokTersedia()`, serta `Sewa(jumlah int) error`.
- Constructor (`NewBuku`, `NewNovel`, `NewKomik`) menolak data yang tidak valid.

## 5. Langkah C - Eksperimen embedding bukan inheritance

Jalankan program:

```bash
docker compose run --rm app go run .
```

### C.1 Tebakan dan hasil

- Tebakan saya: Tebakan awal tidak terdokumentasi.
- Hasil setelah dijalankan: `novel.Label()` menampilkan judul beserta jumlah halaman, sedangkan `novel.Info()` tidak menampilkan jumlah halaman (hanya menampilkan judul dasar dan tarif harian).
- Kesimpulan: method `Info()` yang dipromosikan tetap berjalan dengan receiver `*Buku`. Pemanggilan `b.Label()` di dalam method tersebut mengarah ke `Buku.Label()`, bukan ke `Novel.Label()`.

### C.2 Membuktikan tipe tidak otomatis menjadi subtype

Untuk membuktikan bahwa struct embedding tidak membentuk hubungan subtype, pada `main.go` dilakukan percobaan pemanggilan berikut:

```go
cetakStok(novel)
```

Lalu jalankan:

```bash
docker compose run --rm app go run .
```

Hasilnya, kompilasi gagal dengan pesan error aktual berikut:

```text
# praktikum
./main.go:35:11: cannot use novel (variable of type *penyewaan.Novel) as *penyewaan.Buku value in argument to cetakStok

**Mengapa C.2 gagal?**  
Fungsi `cetakStok` membutuhkan argumen bertipe `*penyewaan.Buku`, sedangkan variabel `novel` (hasil dari `penyewaan.NewNovel(...)`) bertipe `*penyewaan.Novel`. Di Go, meng-embed `Buku` di dalam `Novel` bukan inheritance dan tidak menjadikan `Novel` sebagai subtype `Buku`. Keduanya tetap dua tipe yang berbeda, sehingga `*penyewaan.Novel` tidak dapat dikirim langsung ke parameter `*penyewaan.Buku`.

### C.3 Perbaikan dengan akses eksplisit

Setelah pesan error C.2 dicatat, pemanggilan di `main.go` diperbaiki dengan mengakses field embedded `Buku` secara eksplisit:

```go
cetakStok(&novel.Buku)
```

**Mengapa C.3 berhasil?**  
Karena `Buku` di-embed sebagai field exported bertipe value di dalam `Novel`, ekspresi `novel.Buku` merujuk langsung ke struct `penyewaan.Buku` yang berada di dalam `novel`. Mengambil alamatnya dengan `&novel.Buku` menghasilkan nilai bertipe `*penyewaan.Buku`, tepat sesuai dengan tipe parameter fungsi `cetakStok(b *penyewaan.Buku)`. Dengan demikian, fungsi `cetakStok` tidak perlu diubah.

Pada kode akhir di `main.go`, baris percobaan `cetakStok(novel)` tetap disimpan sebagai komentar agar program dapat dikompilasi. Setelah perbaikan tersebut, program berhasil dijalankan kembali menggunakan Docker Compose:

```bash
docker compose run --rm app go run .
```

## 6. Langkah D - Field biasa pada Komik

Pada desain akhir di workspace, `Komik` menyimpan `Buku` sebagai field biasa unexported (`buku Buku`), sehingga method dari `Buku` tidak dipromosikan. Dokumentasi ini tidak mengklaim bahwa `Komik` pernah dibuat dengan embedding lalu direfactor menjadi field biasa, karena tidak ada riwayat perubahan (seperti riwayat Git) yang membuktikan refactoring tersebut.

Agar pemanggilan dari `main.go` tetap dapat dilakukan, `Komik` menulis forwarding method secara eksplisit:
- `Label()`
- `Info()`
- `StokTersedia()`
- `Sewa(jumlah int) error`

Method `Judul()` dan `TarifHarian()` tidak diteruskan pada `Komik`, sedangkan `Volume()` adalah method milik `Komik` sendiri. Field biasa lebih tepat ketika tipe luar ingin membatasi API yang diekspos atau ketika komponen internal hanya menjadi detail implementasi.

## 7. Diagram Mermaid

```mermaid
classDiagram
    class Buku {
        -string judul
        -int64 tarifHarian
        -int stok
        +NewBuku(judul string, tarifHarian int64, stok int) (*Buku, error)
        +Judul() string
        +TarifHarian() int64
        +StokTersedia() int
        +Label() string
        +Info() string
        +Sewa(jumlah int) error
    }

    class Novel {
        +Buku
        -int jumlahHalaman
        +NewNovel(judul string, tarifHarian int64, stok int, jumlahHalaman int) (*Novel, error)
        +JumlahHalaman() int
        +Label() string
    }

    class Komik {
        -Buku buku
        -int volume
        +NewKomik(judul string, tarifHarian int64, stok int, volume int) (*Komik, error)
        +Volume() int
        +Label() string
        +Info() string
        +StokTersedia() int
        +Sewa(jumlah int) error
    }

    Novel *-- Buku : embedding (anonymous field, method promotion)
    Komik *-- Buku : komposisi biasa (named field unexported, forwarding eksplisit)
```

Catatan diagram:
- Pada `Novel`, `+Buku` adalah *embedded (anonymous) field* bertipe value `Buku` (bukan named field `Buku Buku`). Method exported milik `*Buku` dipromosikan ke `*Novel`, sedangkan `Novel.Label()` men-shadow `Buku.Label()`.
- Pada `Komik`, `-Buku buku` adalah named field unexported biasa. Tidak ada promosi method, sehingga `Komik` menyediakan forwarding method eksplisit (`Label()`, `Info()`, `StokTersedia()`, dan `Sewa(jumlah int) error`). Method `Judul()` dan `TarifHarian()` tidak diteruskan pada `Komik`.
- `NewBuku`, `NewNovel`, dan `NewKomik` adalah fungsi constructor level-package di `package penyewaan`, bukan method receiver pada struct.
- Sentinel error level-package `ErrStokTidakCukup` dan `ErrJumlahTidakValid` didefinisikan di `penyewaan/buku.go` dan digunakan oleh `Buku.Sewa(jumlah int) error`.

## 8. Paragraf pilihan desain

Pada project ini, `Komik` menggunakan field biasa untuk menyimpan `Buku` karena saya ingin mengendalikan method apa saja yang dapat diakses dari luar package. Dengan cara ini, detail `Buku` tetap tersembunyi dan `Komik` hanya menyediakan method yang memang diperlukan. Kekurangannya adalah saya harus menulis forwarding method secara eksplisit. Menurut saya, cara ini lebih sesuai ketika suatu struct hanya membutuhkan fungsi dari struct lain tanpa ingin mempromosikan seluruh method-nya.

**Ringkasan pilihan desain akhir:** Project ini menggunakan **struct embedding pada `Novel`** (`Buku`) untuk mempromosikan perilaku `Buku` secara ringkas sambil men-shadow `Label()` dan tetap menjaga enkapsulasi field unexported milik `Buku`, serta menggunakan **komposisi field biasa pada `Komik`** (`buku Buku`) untuk membatasi API yang diekspos melalui forwarding method eksplisit tanpa promosi method otomatis.

## 9. Pertanyaan pemahaman

1. **Apa yang dipromosikan saat embedding?**  
   Field dan method dari tipe yang di-embed dapat dipromosikan ke method set dan selector tipe luar, mengikuti aturan visibility dan method set Go.

2. **Mengapa `Info()` pada Novel tidak memakai `Label()` milik Novel?**  
   Karena `Info()` yang dipromosikan memiliki receiver `*Buku`. Pemanggilan `b.Label()` terikat pada receiver tersebut. `Novel.Label()` men-shadow method yang dipromosikan, bukan override dengan dynamic dispatch seperti Java.

3. **Mengapa Novel tidak bisa dikirim ke fungsi yang meminta Buku?**  
   Karena embedding tidak membentuk hubungan subtype. `*Novel` dan `*Buku` adalah dua tipe pointer yang berbeda. Komponen embedded harus diakses secara eksplisit melalui `&novel.Buku`.

4. **Kapan memilih field biasa?**  
   Saat ingin membatasi API yang diekspos, menyembunyikan detail implementasi, atau meneruskan hanya perilaku tertentu melalui forwarding method.

## 10. Pengujian unit test

Pengujian unit test disimpan secara terpisah di `penyewaan/buku_test.go` menggunakan `package penyewaan_test` dan standard library Go (`errors`, `testing`).

Jalankan pengujian dengan perintah:

```bash
docker compose run --rm app go test -v ./...
```

Cakupan pengujian:
- **Business rule penyewaan (`TestSewaBusinessRules`):**
  - Penyewaan jumlah `0` ditolak (`ErrJumlahTidakValid`) dan stok tidak berubah.
  - Penyewaan jumlah negatif ditolak (`ErrJumlahTidakValid`) dan stok tidak berubah.
  - Penyewaan melebihi stok ditolak (`ErrStokTidakCukup`) dan stok tidak berubah.
  - Penyewaan dengan jumlah tersedia berhasil dan stok berkurang (termasuk batas hingga stok menjadi `0`).
  - Stok `Novel` (embedding) dan `Komik` (field biasa dengan forwarding) tidak berubah saat penyewaan ditolak.
- **Validasi constructor (`TestConstructorValidations`):**
  - `NewBuku`: menolak judul kosong, judul hanya spasi, tarif `0`, tarif negatif, dan stok negatif; menerima data valid termasuk stok `0`.
  - `NewNovel`: menolak jumlah halaman `0`, jumlah halaman negatif, dan meneruskan error judul kosong dari `NewBuku`; menerima data valid.
  - `NewKomik`: menolak volume `0`, volume negatif, dan meneruskan error tarif tidak valid dari `NewBuku`; menerima data valid.

**Hasil aktual:** Seluruh test case pada `praktikum/penyewaan` **PASS** (exit code `0`):
- Eksekusi awal setelah `buku_test.go` dibuat: `ok praktikum/penyewaan 0.008s` (6 subtest `TestSewaBusinessRules` dan 14 subtest `TestConstructorValidations` seluruhnya `PASS`).
- Eksekusi ulang saat audit final: `ok praktikum/penyewaan (cached)` (seluruh test tetap `PASS`).
- Package `praktikum` (`main.go`) dilaporkan `? praktikum [no test files]`.

## 11. Prompt AI yang digunakan

> *Catatan transparansi:* Empat entri pertama (`Prompt Langkah A`, `Prompt Langkah B`, `Prompt Langkah D`, dan `Prompt diagram`) merupakan teks yang sudah tercantum sebelumnya di dokumen ini; workspace tidak memiliki riwayat eksternal untuk memverifikasi proses pengiriman awalnya. Prompt audit dan revisi dokumentasi di bagian bawah dicatat sesuai teks permintaan yang benar-benar digunakan selama sesi pengerjaan dokumentasi ini.

### Prompt Langkah A

Saya mahasiswa yang sedang belajar OOP memakai Go. Jangan tulis kode dulu.

Di Java saya akan menulis `class Novel extends Buku` dan `class Komik extends Buku`. Go tidak punya inheritance. Jelaskan dua cara menyusun desain ini di Go:
1. struct embedding
2. field biasa (komposisi eksplisit)

Untuk tiap cara, jelaskan bagaimana method milik Buku dipanggil dari luar, kelebihannya, dan risikonya. Lalu jelaskan satu hal yang bisa dilakukan inheritance di Java tetapi tidak bisa dilakukan embedding di Go.

### Prompt Langkah B

Buat implementasi Go untuk sistem penyewaan Novel dan Komik memakai module `praktikum` dan standard library saja. `Buku` memiliki judul, tarif harian, stok, method `Label() string`, method `Info() string` yang memanggil `Label()`, serta method `Sewa(jumlah int) error` untuk menjaga business rule stok. Tambahkan `Novel` yang meng-embed `Buku` dan memiliki jumlah halaman, serta `Komik` yang menyimpan `Buku` sebagai field biasa dan memiliki volume. Buat constructor yang menolak data tidak valid. `Novel` memiliki method `Label()` sendiri yang menambahkan jumlah halaman. `Komik` harus memiliki forwarding method yang diperlukan agar dapat digunakan dari `main.go`. Buat `main.go` yang mencetak `Label()` dan `Info()` untuk satu Novel dan satu Komik. Jangan mengklaim program sudah dijalankan jika belum diuji.

### Prompt Langkah D

Ubah hanya `Komik` supaya menyimpan `Buku` sebagai field biasa, bukan embedding. Tunjukkan method apa saja yang harus ditulis ulang agar `main.go` tetap berjalan, dan jelaskan kapan cara ini lebih baik daripada embedding.

*Catatan: tidak ada riwayat Git atau bukti perubahan di workspace yang menunjukkan `Komik` pernah dibuat menggunakan embedding lalu direfactor menjadi field biasa. Pada kode akhir yang tersedia, `Komik` sudah menggunakan field biasa bernama `buku`.*

### Prompt diagram

Buat diagram class dalam format Mermaid dari kode akhir. Bedakan hubungan embedding dan hubungan field biasa. Pastikan setiap struct, field, dan method sesuai dengan kode.

### Prompt audit awal

Saya sedang mengerjakan tugas Praktikum OOP Go Pertemuan 2 dengan studi kasus Sistem Penyewaan Novel dan Komik.

Pelajari seluruh file dalam workspace ini, termasuk:
- main.go
- penyewaan/buku.go
- go.mod
- compose.yaml
- README.md

Lakukan audit berdasarkan instruksi Praktikum OOP Go Pertemuan 2.

Periksa:
1. Penerapan struct embedding pada Novel.
2. Penerapan komposisi field biasa pada Komik.
3. Method Label() dan Info().
4. Business rule pada method Sewa().
5. Validasi constructor.
6. Kesesuaian eksperimen Langkah C nomor 1, 2, dan 3.
7. Kesesuaian diagram Mermaid dengan kode.

Jangan mengubah, menambah, atau menghapus file apa pun.

Berikan laporan audit yang berisi:
- Bagian yang sudah benar.
- Bagian yang belum selesai.
- Kesalahan teknis jika ditemukan.
- Rekomendasi tindakan selanjutnya.

Jangan mengarang hasil pengujian. Saya ingin penjelasan berdasarkan kode yang benar-benar tersedia.

### Prompt pembaruan README (Langkah C dan diagram)

Lakukan pembaruan dokumentasi README.md berdasarkan hasil eksperimen aktual Praktikum OOP Go Pertemuan 2.

Perubahan yang harus dilakukan:

1. Lengkapi dokumentasi Langkah C.2 menggunakan pesan error aktual berikut:

cannot use novel (variable of type *penyewaan.Novel) as *penyewaan.Buku value in argument to cetakStok

2. Tambahkan subbagian Langkah C.3 yang menjelaskan perbaikan menggunakan:

cetakStok(&novel.Buku)

3. Dokumentasikan bahwa setelah perbaikan, program berhasil dijalankan kembali menggunakan Docker Compose.

4. Pada C.1, jangan mengarang tebakan awal. Nyatakan secara transparan bahwa tebakan awal tidak terdokumentasi, tetapi hasil pengujian menunjukkan Info() tidak menampilkan jumlah halaman.

5. Perbaiki diagram Mermaid agar sesuai dengan struktur kode Go sebenarnya, termasuk perbedaan embedding dan field biasa.

6. Lengkapi tipe parameter dan return value pada diagram.

7. Pertahankan seluruh kode program dan prompt AI yang sudah ada.

8. Jangan mengubah file selain README.md.

Setelah selesai, tampilkan ringkasan perubahan dan pastikan dokumentasi konsisten dengan kode.

### Prompt revisi Langkah C.2 dan C.3

Periksa kembali bagian README.md, khususnya dokumentasi Langkah C.2 dan C.3.

Saya menemukan kesalahan pada contoh kode C.2.

Perbaiki dengan ketentuan:

1. C.2 harus menampilkan kode percobaan yang menghasilkan type error:
   cetakStok(novel)

2. Sertakan pesan error aktual:
   cannot use novel (variable of type *penyewaan.Novel) as *penyewaan.Buku value in argument to cetakStok

3. C.3 harus menampilkan kode perbaikan:
   cetakStok(&novel.Buku)

4. Jelaskan mengapa kode C.2 gagal dan C.3 berhasil.

5. Jangan mengubah main.go, buku.go, atau file lainnya.

6. Periksa kembali urutan instruksi dan konsistensi dokumentasi.

Setelah selesai, tampilkan hasil revisinya untuk diperiksa.

### Prompt pemeriksaan akhir README

Lakukan pemeriksaan akhir terhadap README.md Praktikum OOP Go Pertemuan 2.

Fokus pemeriksaan:

1. Pastikan dokumentasi Langkah B dan D tidak memberikan kesan bahwa perubahan embedding ke field biasa sudah dilakukan apabila riwayat implementasinya tidak demikian.

2. Jelaskan bahwa desain akhir menggunakan embedding pada Novel dan field biasa pada Komik.

3. Pastikan perbedaan embedding dan field biasa dijelaskan dengan benar berdasarkan kode Go.

4. Periksa diagram Mermaid dan pastikan seluruh field, method, parameter, return type, serta relasi sesuai dengan buku.go.

5. Periksa seluruh dokumentasi C.1, C.2, dan C.3 berdasarkan hasil eksperimen aktual.

6. Periksa apakah seluruh prompt AI yang digunakan sudah terdokumentasi.

Jangan mengubah main.go, buku.go, go.mod, atau compose.yaml.

Jangan mengarang riwayat pengerjaan maupun hasil pengujian.

Berikan laporan temuan terlebih dahulu. Jangan melakukan perubahan sebelum saya menyetujuinya.

### Prompt penerapan perbaikan akhir README

Saya menyetujui seluruh usulan perbaikan README.md.

Gunakan ketentuan berikut:

1. Dokumentasikan bahwa desain akhir menggunakan embedding pada Novel dan field biasa pada Komik.
2. Jangan mengklaim Komik pernah mengalami refactoring dari embedding karena tidak ada bukti riwayat perubahan tersebut.
3. Perbaiki penjelasan akses novel.Buku dengan memperhatikan encapsulation dan unexported fields.
4. Seragamkan signature Sewa(jumlah int) error.
5. Tambahkan ringkasan pilihan desain pada bagian kesimpulan.
6. Lengkapi bagian Prompt AI yang digunakan dengan prompt audit dan revisi dokumentasi yang benar-benar digunakan selama pengerjaan.
7. Jangan mengarang prompt atau riwayat pengerjaan.
8. Pertahankan seluruh implementasi kode yang sudah ada.
9. Hanya ubah README.md.

Setelah selesai, tampilkan ringkasan perubahan dan lakukan pemeriksaan konsistensi terakhir terhadap seluruh README.md.

### Prompt perancangan unit test

Lakukan pengujian tambahan terhadap business rule pada project Praktikum OOP Go Pertemuan 2.

Fokus pada method Sewa() dan constructor.

Uji skenario berikut:

1. Penyewaan dengan jumlah 0 harus ditolak.
2. Penyewaan dengan jumlah negatif harus ditolak.
3. Penyewaan melebihi stok harus ditolak.
4. Penyewaan dengan jumlah yang tersedia harus berhasil.
5. Stok tidak boleh berubah ketika penyewaan ditolak.
6. Constructor harus menolak judul kosong, tarif tidak valid, stok negatif, jumlah halaman tidak valid, dan volume tidak valid.

Ketentuan:
- Jangan mengubah main.go atau implementasi utama.
- Jika perlu, buat pengujian unit test pada file terpisah.
- Jangan mengarang hasil pengujian.
- Jalankan pengujian menggunakan Docker Compose.
- Laporkan hasil setiap skenario secara terpisah.

Tampilkan perubahan file sebelum melakukan perubahan apa pun.

### Prompt pembuatan dan eksekusi unit test

Saya menyetujui pembuatan file penyewaan/buku_test.go berdasarkan rancangan yang telah ditampilkan.

Silakan:
1. Buat file buku_test.go sesuai rancangan.
2. Jangan mengubah main.go, buku.go, go.mod, compose.yaml, maupun README.md.
3. Jalankan pengujian menggunakan:

docker compose run --rm app go test -v ./...

4. Laporkan hasil setiap test case.
5. Jika ada kegagalan, analisis penyebabnya terlebih dahulu. Jangan langsung mengubah implementasi utama.
6. Pastikan seluruh pengujian menggunakan standard library Go.

Setelah selesai, tampilkan daftar file yang berubah dan hasil pengujian aktual.

### Prompt audit final proyek

Lakukan audit final terhadap seluruh proyek Praktikum OOP Pertemuan 2.

Jangan mengubah file apa pun.

Periksa:

1. Struktur direktori dan kelengkapan file.
2. Konsistensi implementasi `Buku`, `Novel`, dan `Komik`.
3. Perbedaan embedding dan field biasa.
4. Implementasi business rule pada `Buku.Sewa()`.
5. Kesesuaian unit test dengan implementasi.
6. Kesesuaian README.md dengan kode aktual.
7. Ketepatan diagram Mermaid terhadap struct, field, dan method.
8. Kelengkapan catatan langkah C.1, C.2, dan C.3.
9. Kelengkapan seluruh prompt yang digunakan selama pengerjaan.
10. Kesesuaian deliverables dengan instruksi tugas.

Jalankan kembali pengujian:

`docker compose run --rm app go test -v ./...`

Jangan mengubah kode atau dokumentasi. Jika ditemukan masalah, buat laporan berisi:
- Tingkat prioritas.
- File dan bagian yang bermasalah.
- Alasan ketidaksesuaian.
- Rekomendasi perbaikan.

Pisahkan masalah yang benar-benar ditemukan dari saran peningkatan opsional.

---

**Catatan:** eksperimen C.2 dan verifikasi jalannya program melalui Docker Compose sudah didokumentasikan. Sebelum dikumpulkan, pastikan repository GitHub sudah publik.
