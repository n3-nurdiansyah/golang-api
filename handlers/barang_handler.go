package handlers

import (
	"api-store/models"
	"encoding/json"
	"net/http"
	"strings"
	"strconv"
)

var DataBarang = []models.Barang{
	{
		ID:    1,
		Nama:  "Monitor 24 Inch",
		Harga: 1500000,
		Stok:  15,
	},
	{
		ID:    2,
		Nama:  "Keyboard Mechanical",
		Harga: 650000,
		Stok:  30,
	},
	{
		ID:    3,
		Nama:  "Mouse Wireless",
		Harga: 250000,
		Stok:  50,
	},
}

func HandleBarang(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodGet {
		getBarang(w, r)
		return
	}
	if r.Method == http.MethodPost {
		createBarang(w, r)
		return
	}
	if r.Method == http.MethodPut {
		updateBarang(w, r)
		return
	}
	if r.Method == http.MethodDelete {
		deleteBarang(w, r)
		return
	}
	http.Error(w, `{"message": "Method tidak diizinkan"}`, http.StatusMethodNotAllowed)
}

func getBarang(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(DataBarang)
}

func createBarang(w http.ResponseWriter, r *http.Request) {
	var barang models.Barang

	if err := json.NewDecoder(r.Body).Decode(&barang); err != nil {
		http.Error(w, `{"message": "Data tidak valid"}`, http.StatusBadRequest)
		return
	}

	DataBarang = append(DataBarang, barang)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Data berhasil ditambahkan",
		"data":    barang,
	})
}

func updateBarang(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/barang/")

	if id == "" {
		http.Error(w, `{"message": "ID tidak ditemukan"}`, http.StatusBadRequest)
		return
	}

	idInt, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, `{"message": "ID tidak valid"}`, http.StatusBadRequest)
		return
	}

	var updateBarang models.Barang

	if err := json.NewDecoder(r.Body).Decode(&updateBarang); err != nil {
		http.Error(w, `{"message": "Data tidak valid"}`, http.StatusBadRequest)
		return
	}

	for i, barang := range DataBarang {
		if barang.ID == idInt {
			DataBarang[i].Nama = updateBarang.Nama
			DataBarang[i].Harga = updateBarang.Harga 
			DataBarang[i].Stok = updateBarang.Stok
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"message": "Data berhasil diupdate",
				"data":    DataBarang[i],
			})
			return
		}

	}

	http.Error(w, `{"message": "Data tidak ditemukan"}`, http.StatusNotFound)
}

func deleteBarang(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if id == "" {
		http.Error(w, `{"message": "ID barang diperlukan"}`, http.StatusBadRequest)
		return
	}

	idInt, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, `{"message": "ID tidak valid"}`, http.StatusBadRequest)
		return
	}

	for i, barang := range DataBarang {
		if barang.ID == idInt {
			DataBarang = append(DataBarang[:i], DataBarang[i+1:]...)
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"message": "Data berhasil dihapus",
			})
			return
		}
	}

	http.Error(w, `{"message": "Data tidak ditemukan"}`, http.StatusNotFound)
}
