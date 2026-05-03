package models

type Barang struct {
	ID    string `json:"id"`
	Nama  string `json:"nama"`
	Harga int `json:"harga"`
	Stok  int `json:"stok"`
}
