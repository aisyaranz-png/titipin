// Titipin — Ekosistem Jastip & Layanan Internal Kampus
// Backend API (Go, standard library only) menyediakan CRUD penuh untuk
// "listing" (jastip makanan, bantuan tugas, sewa jasa mahasiswa) dan
// menyajikan frontend statis di folder ./static.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// ---------- Model ----------

type Listing struct {
	ID          string    `json:"id"`
	Category    string    `json:"category"`    // "jastip" | "tugas" | "sewa"
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       int       `json:"price"`
	Unit        string    `json:"unit"`         // ex: "/item", "/jam", "flat"
	Location    string    `json:"location"`
	Provider    string    `json:"provider"`      // penyedia jasa
	Contact     string    `json:"contact"`       // WA / Line / IG
	Deadline    string    `json:"deadline,omitempty"`
	Status      string    `json:"status"`        // "buka" | "penuh" | "tutup"
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

var validCategories = map[string]bool{"jastip": true, "tugas": true, "sewa": true}
var validStatuses = map[string]bool{"buka": true, "penuh": true, "tutup": true}

// ---------- Store ----------

type Store struct {
	mu   sync.RWMutex
	data map[string]*Listing
	path string
	seq  int
}

func NewStore(path string) *Store {
	s := &Store{data: make(map[string]*Listing), path: path}
	if err := s.load(); err != nil {
		log.Printf("tidak ada data tersimpan, mulai dengan data contoh (%v)", err)
		s.seed()
		s.save()
	}
	return s
}

func (s *Store) load() error {
	b, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	var list []*Listing
	if err := json.Unmarshal(b, &list); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range list {
		s.data[l.ID] = l
	}
	s.seq = len(list)
	return nil
}

func (s *Store) save() error {
	s.mu.RLock()
	list := make([]*Listing, 0, len(s.data))
	for _, l := range s.data {
		list = append(list, l)
	}
	s.mu.RUnlock()
	sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt.After(list[j].CreatedAt) })
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0644)
}

func (s *Store) nextID() string {
	s.seq++
	return fmt.Sprintf("TPN-%04d", s.seq)
}

func (s *Store) seed() {
	now := time.Now()
	seed := []*Listing{
		{Category: "jastip", Title: "Jastip Seblak Mak Icih Gerbang Barat", Description: "Titip seblak level 1-5, bisa campur ceker & bakso. Order sebelum jam 8 malam.", Price: 15000, Unit: "/porsi", Location: "Gerbang Barat", Provider: "Nadia · Ilmu Komunikasi", Contact: "wa.me/6281200000001", Status: "buka"},
		{Category: "tugas", Title: "Bantu Rapiin Sitasi & Daftar Pustaka", Description: "Butuh yang teliti buat rapiin format APA 7 skripsi bab 1-3, ±80 halaman.", Price: 75000, Unit: "flat", Location: "Remote", Provider: "Bima · Teknik Industri", Contact: "wa.me/6281200000002", Deadline: "24 Jul 2026", Status: "buka"},
		{Category: "sewa", Title: "Jasa Desain Poster & Feed IG Ormawa", Description: "Desain poster event, feed konsisten, revisi 2x termasuk. Portofolio ready.", Price: 50000, Unit: "/desain", Location: "Remote", Provider: "Kirana · DKV", Contact: "wa.me/6281200000003", Status: "buka"},
		{Category: "jastip", Title: "Jastip Kopi Susu Angkringan Pak Joko", Description: "Deket kos, jalan kaki 5 menit. Titip kopi, gorengan, atau nasi kucing.", Price: 8000, Unit: "/item", Location: "Belakang Kampus", Provider: "Fajar · Manajemen", Contact: "wa.me/6281200000004", Status: "buka"},
		{Category: "sewa", Title: "Joki Foto Wisuda & Prewedding Kampus", Description: "Sewa fotografer + 1 lensa fix, hasil 30 foto edit + raw. Slot terbatas per minggu.", Price: 150000, Unit: "/sesi", Location: "Area Kampus", Provider: "Alif · Fotografi Klub", Contact: "wa.me/6281200000005", Status: "penuh"},
		{Category: "tugas", Title: "Teman Belajar & Latihan Soal Kalkulus 2", Description: "Buat yang mau belajar bareng sebelum UAS, bahas soal tahun lalu + tips ngerjain cepat.", Price: 40000, Unit: "/jam", Location: "Perpustakaan Pusat", Provider: "Tio · Matematika", Contact: "wa.me/6281200000006", Deadline: "20 Jul 2026", Status: "buka"},
	}
	for _, l := range seed {
		l.ID = s.nextID()
		l.CreatedAt, l.UpdatedAt = now, now
		s.data[l.ID] = l
	}
}

// ---------- Validation ----------

func validate(l *Listing) error {
	l.Title = strings.TrimSpace(l.Title)
	l.Description = strings.TrimSpace(l.Description)
	l.Provider = strings.TrimSpace(l.Provider)
	l.Contact = strings.TrimSpace(l.Contact)
	l.Location = strings.TrimSpace(l.Location)

	if l.Title == "" {
		return errors.New("judul wajib diisi")
	}
	if len(l.Title) > 120 {
		return errors.New("judul maksimal 120 karakter")
	}
	if !validCategories[l.Category] {
		return errors.New("kategori harus jastip, tugas, atau sewa")
	}
	if l.Provider == "" {
		return errors.New("nama penyedia wajib diisi")
	}
	if l.Contact == "" {
		return errors.New("kontak wajib diisi")
	}
	if l.Price < 0 {
		return errors.New("harga tidak boleh negatif")
	}
	if l.Status == "" {
		l.Status = "buka"
	}
	if !validStatuses[l.Status] {
		return errors.New("status harus buka, penuh, atau tutup")
	}
	return nil
}

// ---------- HTTP helpers ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ---------- Handlers (CRUD) ----------

// GET /api/listings?category=&status=&q=
func (s *Store) handleList(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	status := r.URL.Query().Get("status")
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))

	s.mu.RLock()
	out := make([]*Listing, 0, len(s.data))
	for _, l := range s.data {
		if category != "" && category != "semua" && l.Category != category {
			continue
		}
		if status != "" && l.Status != status {
			continue
		}
		if q != "" {
			hay := strings.ToLower(l.Title + " " + l.Description + " " + l.Provider + " " + l.Location)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, l)
	}
	s.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	writeJSON(w, http.StatusOK, out)
}

// GET /api/listings/{id}
func (s *Store) handleGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.RLock()
	l, ok := s.data[id]
	s.mu.RUnlock()
	if !ok {
		writeErr(w, http.StatusNotFound, "listing tidak ditemukan")
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// POST /api/listings
func (s *Store) handleCreate(w http.ResponseWriter, r *http.Request) {
	var l Listing
	if err := json.NewDecoder(r.Body).Decode(&l); err != nil {
		writeErr(w, http.StatusBadRequest, "body tidak valid: "+err.Error())
		return
	}
	if err := validate(&l); err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	now := time.Now()
	l.CreatedAt, l.UpdatedAt = now, now

	s.mu.Lock()
	l.ID = s.nextID()
	s.data[l.ID] = &l
	s.mu.Unlock()

	if err := s.save(); err != nil {
		log.Printf("gagal menyimpan: %v", err)
	}
	writeJSON(w, http.StatusCreated, l)
}

// PUT /api/listings/{id}
func (s *Store) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	s.mu.RLock()
	existing, ok := s.data[id]
	s.mu.RUnlock()
	if !ok {
		writeErr(w, http.StatusNotFound, "listing tidak ditemukan")
		return
	}

	var in Listing
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "body tidak valid: "+err.Error())
		return
	}
	if err := validate(&in); err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	s.mu.Lock()
	in.ID = existing.ID
	in.CreatedAt = existing.CreatedAt
	in.UpdatedAt = time.Now()
	s.data[id] = &in
	s.mu.Unlock()

	if err := s.save(); err != nil {
		log.Printf("gagal menyimpan: %v", err)
	}
	writeJSON(w, http.StatusOK, in)
}

// DELETE /api/listings/{id}
func (s *Store) handleDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	_, ok := s.data[id]
	delete(s.data, id)
	s.mu.Unlock()
	if !ok {
		writeErr(w, http.StatusNotFound, "listing tidak ditemukan")
		return
	}
	if err := s.save(); err != nil {
		log.Printf("gagal menyimpan: %v", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/stats
func (s *Store) handleStats(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	stats := map[string]int{"total": len(s.data), "jastip": 0, "tugas": 0, "sewa": 0, "buka": 0}
	for _, l := range s.data {
		stats[l.Category]++
		if l.Status == "buka" {
			stats["buka"]++
		}
	}
	writeJSON(w, http.StatusOK, stats)
}

// ---------- main ----------

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dataPath := os.Getenv("DATA_FILE")
	if dataPath == "" {
		dataPath = "titipin_data.json"
	}

	store := NewStore(dataPath)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/listings", store.handleList)
	mux.HandleFunc("POST /api/listings", store.handleCreate)
	mux.HandleFunc("GET /api/listings/{id}", store.handleGet)
	mux.HandleFunc("PUT /api/listings/{id}", store.handleUpdate)
	mux.HandleFunc("DELETE /api/listings/{id}", store.handleDelete)
	mux.HandleFunc("GET /api/stats", store.handleStats)

	mux.Handle("GET /", http.FileServer(http.Dir("./static")))

	addr := ":" + port
	log.Printf("Titipin jalan di http://localhost%s  (data: %s)", addr, dataPath)
	if err := http.ListenAndServe(addr, cors(mux)); err != nil {
		log.Fatal(err)
	}
}
