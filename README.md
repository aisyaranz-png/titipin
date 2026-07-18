# Titipin — Ekosistem Jastip & Layanan Internal Kampus

Web app satu halaman buat cari bantuan tugas, jastip makanan luar kampus, atau sewa
tenaga mahasiswa lain. Backend Golang (standard library saja, tanpa framework/DB
eksternal), frontend HTML/CSS/JS statis dengan tema "papan pengumuman kampus × tiket
kasir jastip" — dark indigo, aksen kuning stabilo / pink / mint, kartu listing berbentuk
sobekan tiket dengan washi tape.

## Struktur proyek

```
titipin/
├── main.go              # REST API: CRUD listing + statistik
├── go.mod
├── static/
│   ├── index.html
│   ├── style.css
│   └── app.js
└── titipin_data.json    # dibuat otomatis saat pertama kali dijalankan (data contoh)
```

## Menjalankan

Butuh Go 1.22+ (pakai `net/http` pattern routing bawaan Go 1.22).

```bash
cd titipin
go run main.go
```

Buka **http://localhost:8080** di browser. Data tersimpan otomatis di
`titipin_data.json` di folder yang sama — hapus file itu kalau mau reset ke data contoh.

Variabel environment opsional:

- `PORT` — ubah port (default `8080`)
- `DATA_FILE` — ubah lokasi file penyimpanan (default `titipin_data.json`)

## API

Semua response JSON.

| Method | Endpoint             | Keterangan                                  |
|--------|-----------------------|----------------------------------------------|
| GET    | `/api/listings`       | List listing. Query: `category`, `status`, `q` |
| POST   | `/api/listings`       | Buat listing baru                            |
| GET    | `/api/listings/{id}`  | Detail satu listing                          |
| PUT    | `/api/listings/{id}`  | Update listing                               |
| DELETE | `/api/listings/{id}`  | Hapus listing                                |
| GET    | `/api/stats`          | Statistik jumlah per kategori & status       |

Kategori valid: `jastip`, `tugas`, `sewa`.
Status valid: `buka`, `penuh`, `tutup`.

Contoh membuat listing:

```bash
curl -X POST localhost:8080/api/listings \
  -H "Content-Type: application/json" \
  -d '{
    "category": "jastip",
    "title": "Jastip Cimol Mang Ujang",
    "description": "Titip cimol pedas level 3, order sebelum jam 6 sore.",
    "price": 12000,
    "unit": "/porsi",
    "location": "Gerbang Timur",
    "provider": "Sari · Akuntansi",
    "contact": "wa.me/6281234567890",
    "status": "buka"
  }'
```

## Build binary produksi

```bash
go build -o titipin main.go
./titipin
```

## Yang bisa ditambah selanjutnya

- Login mahasiswa (email kampus) supaya hanya pemilik listing yang bisa edit/hapus
- Upload foto produk/jasa
- Notifikasi WhatsApp otomatis saat listing baru masuk sesuai kategori favorit
- Rating & ulasan penyedia jasa
