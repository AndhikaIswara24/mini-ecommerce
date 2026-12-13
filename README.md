# Mini E-Commerce API

## Ringkasan Project

Mini E-Commerce API adalah backend sederhana untuk mengelola katalog produk. Project ini dikembangkan menggunakan bahasa Go dan framework Gin.

API ini memungkinkan pengguna atau aplikasi untuk:

- Membuat produk baru.
- Melihat daftar seluruh produk.
- Melihat detail satu produk.
- Memperbarui data produk.
- Menghapus produk.
- Memastikan data produk memenuhi aturan validasi.

Project ini cocok digunakan sebagai prototipe, materi pembelajaran, dan fondasi pengembangan sistem e-commerce.

## Masalah yang Diselesaikan

Dalam aplikasi e-commerce, data produk perlu dikelola secara terstruktur. Setiap produk perlu memiliki informasi yang jelas, data yang tidak boleh kosong perlu divalidasi, dan perubahan data harus dapat dilacak.

API ini menyediakan satu jalur terpusat untuk mengelola katalog produk agar frontend website atau aplikasi mobile tidak perlu mengatur penyimpanan dan aturan data sendiri.

## Tujuan Project

- Menyediakan API pengelolaan katalog produk.
- Menjalankan validasi data sebelum produk disimpan.
- Menggunakan respons dan kode status HTTP yang konsisten.
- Memisahkan tanggung jawab kode agar mudah dipelihara dan dikembangkan.
- Menjadi fondasi untuk sistem e-commerce yang lebih lengkap.

## Gambaran Fitur Utama

Project ini menerapkan proses CRUD:

| Operasi | Kegunaan |
|---|---|
| Create | Menambah produk baru |
| Read | Melihat semua produk atau satu produk |
| Update | Mengubah sebagian atau seluruh field produk |
| Delete | Menghapus produk |

API juga menyediakan endpoint `/health` untuk memastikan server dapat dijangkau.

## Gambaran Keseluruhan Sistem

```text
Pengguna atau Aplikasi
        |
        v
Permintaan HTTP
        |
        v
Handler
Menerima permintaan dan memvalidasi input
        |
        v
Service
Menjalankan aturan bisnis
        |
        v
Repository
Menyimpan dan mengelola data dalam memori
        |
        v
Respons JSON
```

Setiap lapisan memiliki tanggung jawab:

- **Handler** menerima permintaan HTTP dari aplikasi, melakukan validasi awal, dan menentukan respons.
- **Service** mengatur aturan bisnis, seperti membuat timestamp dan menerapkan perubahan data.
- **Repository** menyimpan dan mencari data produk.
- **JSON** digunakan sebagai format data yang dikirim dan diterima API.

## Struktur Project

```text
cmd/api                 Titik masuk dan konfigurasi server
internal/handler        Pengelolaan HTTP endpoint
internal/service        Aturan bisnis produk
internal/repository     Penyimpanan dan pencarian produk
internal/model          Struktur data produk
internal/model/dto       Struktur request yang diterima API
internal/apperror       Format respons validasi
postman                  Koleksi dan lingkungan pengujian API
```

Pemisahan ini membuat project lebih mudah dipahami. Misalnya, perubahan database dapat dilakukan pada lapisan repository tanpa mengubah seluruh handler.

## Alur Bisnis

```text
Client
  |
  v
HTTP Request /api/v1/products
  |
  v
Handler
Membaca JSON, memvalidasi input, dan memilih status HTTP
  |
  v
Service
Membuat timestamp dan menerapkan perubahan field
  |
  v
Repository dalam memori
Menjaga data dan memastikan SKU unik
  |
  v
Respons JSON
```

## Endpoint API

| Method | Path | Kegunaan | Respons sukses |
|---|---|---|---|
| `GET` | `/health` | Memeriksa ketersediaan server | `200 OK` |
| `POST` | `/api/v1/products` | Membuat produk | `201 Created` |
| `GET` | `/api/v1/products` | Menampilkan seluruh produk | `200 OK` |
| `GET` | `/api/v1/products/:id` | Menampilkan satu produk | `200 OK` |
| `PUT` | `/api/v1/products/:id` | Memperbarui produk | `200 OK` |
| `DELETE` | `/api/v1/products/:id` | Menghapus produk | `204 No Content` |

## Alur Membuat Produk

Permintaan:

```http
POST /api/v1/products
```

Alurnya:

1. Admin mengirim data produk melalui JSON.
2. Handler memeriksa seluruh field yang wajib dan format datanya.
3. Service membuat ID baru melalui repository.
4. Service mencatat waktu pembuatan dan pembaruan dalam format UTC.
5. Repository memastikan SKU belum digunakan.
6. API menyimpan produk dan mengembalikan respons `201 Created`.

Contoh permintaan:

```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Headphone Pro",
    "description": "Headphone nirkabel",
    "price": 599000,
    "stock": 12,
    "sku": "A1B2C3D4",
    "category": "electronics"
  }'
```

Contoh respons:

```json
{
  "data": {
    "id": 1,
    "name": "Headphone Pro",
    "description": "Headphone nirkabel",
    "price": 599000,
    "stock": 12,
    "sku": "A1B2C3D4",
    "category": "electronics",
    "created_at": "2026-12-12T00:00:00Z",
    "updated_at": "2026-12-12T00:00:00Z"
  }
}
```

## Struktur Data Produk

| Field | Deskripsi |
|---|---|
| `id` | Nomor unik produk |
| `name` | Nama produk |
| `description` | Penjelasan produk |
| `price` | Harga produk |
| `stock` | Jumlah barang tersedia |
| `sku` | Kode unik produk |
| `category` | Kelompok atau kategori produk |
| `created_at` | Waktu produk dibuat |
| `updated_at` | Waktu terakhir produk diperbarui |

## Aturan Validasi

| Field | Aturan |
|---|---|
| `name` | Wajib saat membuat produk, 3–100 karakter |
| `description` | Opsional, maksimal 500 karakter |
| `price` | Wajib saat membuat dan harus lebih besar dari 0 |
| `stock` | Bilangan bulat minimal 0 |
| `sku` | Wajib saat membuat, tepat 8 karakter alfanumerik, dan unik |
| `category` | Wajib saat membuat dan hanya boleh berisi `electronics`, `fashion`, `food`, atau `books` |

Validasi dilakukan agar data yang tersimpan tetap konsisten dan tidak terjadi kesalahan pada penggunaan berikutnya.

## Alur Melihat Produk

### Melihat Semua Produk

Permintaan:

```http
GET /api/v1/products
```

API mengambil seluruh data katalog dan mengurutkannya berdasarkan ID secara menaik. Urutan yang konsisten memudahkan aplikasi untuk menampilkan atau menguji hasil respons.

### Melihat Satu Produk

Permintaan:

```http
GET /api/v1/products/1
```

Alurnya:

1. API mengambil ID dari URL.
2. Sistem memeriksa apakah ID berupa angka positif.
3. Sistem mencari produk pada repository.
4. Jika ditemukan, produk dikembalikan dalam respons JSON.
5. Jika tidak ditemukan, API mengembalikan status `404 Not Found`.

## Alur Memperbarui Produk

Permintaan:

```http
PUT /api/v1/products/:id
```

API mendukung pembaruan sebagian, sehingga field yang tidak dikirim tidak akan diubah.

Contoh memperbarui stok dan harga:

```bash
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d '{"stock": 0, "price": 549000}'
```

Alurnya:

1. Sistem mencari produk berdasarkan ID.
2. Sistem mengambil hanya field yang dikirim client.
3. Field yang tidak dikirim tetap mempertahankan nilai lama.
4. Sistem memperbarui `updated_at`.
5. Sistem memastikan SKU tetap unik.
6. Data produk yang telah diperbarui dikembalikan kepada client.

Penggunaan pointer pada request pembaruan memungkinkan nilai stok `0` tetap dianggap sebagai perubahan yang valid.

## Alur Menghapus Produk

Permintaan:

```http
DELETE /api/v1/products/:id
```

Alurnya:

1. Sistem memvalidasi ID pada URL.
2. Sistem mencari produk yang dimaksud.
3. Jika produk ditemukan, produk dihapus dari repository.
4. API mengembalikan status `204 No Content`.
5. Jika produk tidak ditemukan, API mengembalikan status `404 Not Found`.

## Respons dan Status HTTP

| Status | Kondisi |
|---|---|
| `200 OK` | Permintaan berhasil |
| `201 Created` | Produk baru berhasil dibuat |
| `204 No Content` | Produk berhasil dihapus |
| `400 Bad Request` | ID tidak valid |
| `404 Not Found` | Produk tidak ditemukan |
| `409 Conflict` | SKU sudah digunakan |
| `422 Unprocessable Entity` | Data tidak memenuhi aturan validasi |
| `500 Internal Server Error` | Terjadi kesalahan pada sistem |

Kode status HTTP membantu frontend mengetahui hasil permintaan dan menampilkan pesan yang sesuai kepada pengguna.

## Penyimpanan Data Saat Ini

Project saat ini menggunakan penyimpanan dalam memori proses.

Keuntungan:

- Mudah dijalankan.
- Cocok untuk demo dan pembelajaran.
- Tidak memerlukan konfigurasi database tambahan.

Batasan:

- Semua data akan hilang ketika server dihentikan atau dijalankan ulang.
- Belum cocok untuk data produksi dalam jangka panjang.

Untuk penggunaan produksi, repository dapat diganti dengan PostgreSQL, MySQL, atau database lain tanpa mengubah struktur API utama.

## Contoh Demo kepada Client

Urutan demonstrasi yang disarankan:

1. Buka endpoint `/health` untuk memastikan server berjalan.
2. Buat produk baru menggunakan `POST /api/v1/products`.
3. Tampilkan seluruh produk menggunakan `GET /api/v1/products`.
4. Tampilkan satu produk berdasarkan ID.
5. Perbarui stok menjadi `0` menggunakan `PUT /api/v1/products/:id`.
6. Coba membuat produk lain dengan SKU yang sama.
7. Tunjukkan bahwa API mengembalikan status `409 Conflict`.
8. Hapus produk menggunakan `DELETE /api/v1/products/:id`.
9. Tunjukkan bahwa produk sudah tidak dapat ditemukan.

## Pengujian

Project dilengkapi pengujian untuk memastikan fungsi inti berjalan sesuai kebutuhan, termasuk:

- Pembuatan dan pembaruan produk.
- Perubahan stok menjadi nilai nol.
- Pembaruan waktu `updated_at`.
- Pencegahan penggunaan SKU ganda.
- Pengurutan produk berdasarkan ID.
- Pengujian HTTP handler untuk endpoint update.

Menjalankan pengujian:

```bash
go test ./...
```

## Menjalankan Aplikasi

Prasyarat:

- Go 1.26.1 atau versi yang kompatibel.

Menjalankan server:

```bash
go run ./cmd/api
```

Server tersedia di:

```text
http://localhost:8080
```

Pemeriksaan kesehatan server:

```text
GET http://localhost:8080/health
```

## Pengembangan Selanjutnya

Project ini dapat dikembangkan menjadi sistem e-commerce yang lebih lengkap dengan fitur:

- Penyimpanan menggunakan database.
- Login dan otorisasi admin.
- Upload gambar produk.
- Pencarian dan filter produk.
- Pagination untuk katalog besar.
- Pengelolaan pesanan dan pelanggan.
- Integrasi pembayaran.
- Audit log perubahan data.
- Dokumentasi API berbasis OpenAPI atau Swagger.

## Kesimpulan

Mini E-Commerce API telah menyediakan fondasi untuk mengelola katalog produk dengan alur yang terstruktur. Setiap proses dipisahkan berdasarkan tanggung jawab sehingga mudah diuji, dipelihara, dan dikembangkan.

Data divalidasi sebelum disimpan, SKU dijaga tetap unik, serta setiap respons memberikan status dan pesan yang jelas. Pada tahap berikutnya, sistem dapat dikembangkan dengan database permanen, autentikasi, pengelolaan pesanan, dan integrasi pembayaran.

## Kalimat Pembuka untuk Presentasi

> Pada project ini, saya membangun Mini E-Commerce API sebagai backend untuk mengelola katalog produk. API ini dapat menambah, menampilkan, memperbarui, dan menghapus produk. Data diproses melalui beberapa lapisan agar validasi, aturan bisnis, dan penyimpanan tetap terpisah serta mudah dikembangkan.

## Kalimat Penutup untuk Presentasi

> Dengan struktur yang sudah dipisahkan berdasarkan fungsi, project ini dapat dengan mudah dikembangkan menjadi sistem e-commerce lengkap seperti integrasi database, login admin, pengelolaan pesanan, pembayaran, dan upload gambar produk.

Berikut alur presentasi PPT yang mudah dipahami client. Struktur ini cocok untuk sekitar 15–20 menit presentasi.

1. Judul Presentasi
Mini E-Commerce API

Konten slide:

Nama proyek
Sistem pengelolaan katalog produk
Dikembangkan menggunakan Go dan Gin
Penjelasan singkat:
“Mini E-Commerce adalah API untuk membantu sistem mengelola data produk, seperti menambah, melihat, mengubah, dan menghapus produk.”

2. Latar Belakang dan Masalah
Konten slide:

Produk perlu dikelola secara terstruktur.
Data produk tidak boleh memiliki informasi ganda.
Setiap perubahan harus tersimpan dengan waktu yang jelas.
Sistem perlu memberi respons yang mudah dipahami.
Penjelasan:
Sebuah aplikasi e-commerce membutuhkan pusat pengelolaan data produk. Sistem ini menjadi fondasi bagi website atau aplikasi mobile untuk menampilkan dan mengelola katalog.

3. Tujuan Project
Konten slide:

Menyediakan API katalog produk.
Mengelola proses tambah, lihat, ubah, dan hapus produk.
Menjaga kualitas data melalui validasi.
Menjadi prototipe backend yang dapat dikembangkan.
Penjelasan:
Project ini bukan hanya menyimpan data, tetapi memastikan data yang masuk sesuai dengan aturan yang ditentukan.

4. Gambaran Fitur Utama
Konten slide:

Membuat produk
Melihat seluruh produk
Melihat detail satu produk
Memperbarui produk
Menghapus produk
Pemeriksaan status server melalui endpoint /health
Penjelasan:
Kelima proses utama tersebut merupakan operasi standar yang dikenal sebagai CRUD:

Create — Membuat
Read — Membaca
Update — Memperbarui
Delete — Menghapus
5. Gambaran Keseluruhan Sistem
Arsitektur sederhana:

Penjelasan:

Handler menerima permintaan dari klien.
Service mengatur aturan bisnis.
Repository menyimpan dan mencari data.
JSON digunakan sebagai format komunikasi hasil.
6. Struktur Folder Project
Konten slide:

api — proses awal dan konfigurasi server
handler — pengelolaan HTTP endpoint
service — aturan bisnis produk
repository — penyimpanan dan pencarian data
model — struktur data produk
apperror — format pesan validasi
postman — dokumentasi dan pengujian API
Penjelasan:
Project dipisahkan berdasarkan tanggung jawab agar mudah diperiksa, dipelihara, dan dikembangkan.

7. Alur Membuat Produk
Permintaan:
POST /api/v1/products

Alurnya:

Admin mengirim data produk.
API memeriksa nama, harga, stok, SKU, dan kategori.
Jika valid, sistem membuat ID baru.
Sistem mencatat waktu pembuatan dan pembaruan.
Sistem menyimpan produk.
API mengembalikan data beserta status 201 Created.
Contoh produk:

Nama: Headphone Pro
Harga: 599.000
Stok: 12
SKU: A1B2C3D4
Kategori: electronics

8. Aturan Validasi Data
Konten slide:

Data	Aturan
Nama	Wajib, 3–100 karakter
Deskripsi	Opsional, maksimal 500 karakter
Harga	Wajib dan lebih besar dari 0
Stok	Minimal 0
SKU	Wajib, tepat 8 karakter, hanya huruf dan angka
Kategori	electronics, fashion, food, atau books
Penjelasan:
Validasi dilakukan agar data yang tersimpan tetap konsisten dan menghindari kesalahan pada tahap berikutnya.

9. Alur Melihat Produk
Endpoint:

GET /api/v1/products
GET /api/v1/products/:id
Penjelasan:

Endpoint pertama menampilkan seluruh produk.
Endpoint kedua menampilkan satu produk berdasarkan ID.
Daftar produk selalu ditampilkan berdasarkan ID secara berurutan.
Jika produk tidak ditemukan, API mengembalikan status 404.
10. Alur Memperbarui Produk
Permintaan:
PUT /api/v1/products/:id

Alur:

Sistem mencari produk berdasarkan ID.
Sistem mengambil field yang dikirim klien.
Field yang tidak dikirim tidak akan diubah.
Sistem memperbarui waktu updated_at.
Sistem memastikan SKU tetap unik.
API mengembalikan data produk yang telah diperbarui.
Contoh:

Penjelasan:
Model pembaruan ini mendukung perubahan sebagian. Stok dapat diubah menjadi 0, dan field lain yang tidak dikirim tetap aman.

11. Alur Menghapus Produk
Permintaan:
DELETE /api/v1/products/:id

Alur:

Sistem memvalidasi ID.
Sistem mencari produk.
Jika produk ditemukan, sistem menghapusnya.
API mengembalikan status 204 No Content.
Jika produk tidak ada, API mengembalikan 404 Not Found.
Pesan untuk client:
Penghapusan dilakukan berdasarkan ID agar operasi tidak mengenai produk lain.

12. Aturan dan Respons HTTP
Status respons:

200 OK — permintaan berhasil
201 Created — produk baru berhasil dibuat
204 No Content — produk berhasil dihapus
400 Bad Request — ID tidak valid
404 Not Found — produk tidak ditemukan
409 Conflict — SKU sudah digunakan
422 Unprocessable Entity — data tidak memenuhi validasi
500 Internal Server Error — terjadi kesalahan sistem
Penjelasan:
Kode status HTTP membantu aplikasi mengetahui hasil permintaan secara jelas dan menampilkan pesan yang sesuai kepada pengguna.

13. Penyimpanan Data dan Batasan Saat Ini
Konten slide:

Saat ini menggunakan penyimpanan di memori.
Semua data akan hilang ketika server dihentikan atau dijalankan ulang.
Penyimpanan ini aman terhadap permintaan bersamaan.
Cocok untuk demonstrasi, pembelajaran, dan tahap pengembangan awal.
Catatan penting:
Pada tahap produksi, repository dapat diganti dengan database seperti PostgreSQL atau MySQL tanpa mengubah struktur flow utamanya.

14. Contoh Alur Demo kepada Client
Urutkan demonstrasi sebagai berikut:

Buka endpoint /health.
Buat produk baru menggunakan POST.
Tampilkan seluruh produk menggunakan GET.
Tampilkan satu produk berdasarkan ID.
Perbarui hanya stok menjadi 0 menggunakan PUT.
Coba membuat produk dengan SKU yang sama.
Tunjukkan respons 409 Conflict.
Hapus produk menggunakan DELETE.
Tunjukkan produk sudah tidak tersedia.
Tujuan demo:
Client dapat melihat bahwa setiap proses berjalan secara terstruktur, aman, dan memberikan respons yang konsisten.

15. Pengujian dan Kualitas
Konten slide:

Pengujian service untuk proses bisnis.
Pengujian handler untuk respons API.
Pengujian pembaruan stok menjadi nol.
Pengujian pengurutan produk berdasarkan ID.
Pengujian SKU ganda.
Pesan untuk client:
Project sudah dilengkapi pengujian untuk memastikan fungsi inti berjalan sesuai kebutuhan.

16. Pengembangan Selanjutnya
Contoh pengembangan yang dapat ditawarkan:

Penyimpanan menggunakan PostgreSQL atau MySQL.
Sistem login dan otorisasi admin.
Upload gambar produk.
Pencarian dan filter produk.
Pagination untuk katalog besar.
Integrasi pembayaran.
Pengelolaan pesanan dan pelanggan.
Penjelasan:
Project saat ini menjadi fondasi yang dapat diperluas sesuai kebutuhan bisnis client.

17. Kesimpulan
Pesan penutup:

Sistem berhasil menyediakan API pengelolaan katalog produk.
Struktur project terpisah dan mudah dikembangkan.
Validasi memastikan data yang diterima tetap akurat.
API memberikan respons yang jelas untuk setiap kondisi.
Sistem siap dikembangkan menjadi e-commerce yang lebih lengkap.
Kalimat Pembuka Singkat
“Pada project ini, saya membangun Mini E-Commerce API sebagai backend untuk mengelola katalog produk. API ini dapat menambah, menampilkan, memperbarui, dan menghapus produk. Data diproses melalui beberapa lapisan agar validasi, aturan bisnis, dan penyimpanan tetap terpisah serta mudah dikembangkan.”

Kalimat Penutup Singkat
“Dengan arsitektur yang sudah dipisahkan berdasarkan fungsi, project ini dapat dengan mudah dikembangkan menjadi sistem e-commerce lengkap seperti integrasi database, login admin, pengelolaan pesanan, pembayaran, dan upload gambar produk.”

