package tiket

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

type Tiket struct {
	ID      int    `json:"id"`
	Jenis   int    `json:"jenis"`
	Awal    string `json:"awal"`
	Tujuan  string `json:"tujuan"`
	Jam     string `json:"jam"`
	Harga   int    `json:"harga"`
	Stok    int    `json:"stok_tiket"`
	Wifi    bool   `json:"wifi"`
	Meal    bool   `json:"meal"`
	Baggage bool   `json:"baggage"`
}
type JoinTiket struct {
	ID       int    `json:"id"`
	Jenis    int    `json:"jenis"`
	Awal     string `json:"awal"`
	Tujuan   string `json:"tujuan"`
	Jam      string `json:"jam"`
	Harga    int    `json:"harga"`
	Stok     int    `json:"stok_tiket"`
	Wifi     bool   `json:"wifi"`
	Meal     bool   `json:"meal"`
	Baggage  bool   `json:"baggage"`
	Nama     string `json:"nama"`
	Maskapai string `json:"maskapai"`
}
type Maskapai struct {
	ID       int    `json:"id"`
	Maskapai string `json:"Masakapai"`
}

type JenisTransportasi struct {
	ID              int    `json:"id"`
	Nama            string `json:"Nama"`
	ForeignMaskapai int    `json:"maskapai"`
}

type SuccessMessage struct {
	Message string `json:"Message"`
}

func checkerr(err error) {
	if err != nil {
		panic(err.Error())
	} else {
		//
	}
}

func connectdb() sql.DB {
	db, err := sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/db_sidintravel")

	if err != nil {
		panic(err.Error())
	}

	checkerr(err)
	defer db.Close()
	return *db
}

func Insert_ticket(jenis int, harga int, stok_tiket int, awal string, tujuan string, jam string, wifi bool, meal bool, baggage bool) {

	db := connectdb()

	insert, err := db.Prepare("INSERT INTO tiket_data (jenis, awal, tujuan, jam, harga, stok_tiket, wifi, meal, bagagge) VALUES (?,?,?,?,?,?,?,?,?)")
	checkerr(err)

	respon, err := insert.Exec(jenis, harga, stok_tiket, awal, tujuan, jam, wifi, meal, baggage)
	checkerr(err)

	insertedid, err := respon.LastInsertId()
	checkerr(err)
	fmt.Print(insertedid)

	insert.Close()
}

func Insert_maskapai(nama string) {
	db := connectdb()
	insert, err := db.Prepare("INSERT INTO maskapai (maskapai) VALUES (?)")
	checkerr(err)

	respon, err := insert.Exec(nama)
	checkerr(err)

	insertedid, err := respon.LastInsertId()
	checkerr(err)
	fmt.Print(insertedid)

	insert.Close()
}

func Insert_jenistransportasi(nama string, maskapai int) {
	db := connectdb()

	insert, err := db.Prepare("INSERT INTO jenis_transportasi (nama, maskapai) VALUES (?,?)")
	checkerr(err)

	respon, err := insert.Exec(nama, maskapai)
	checkerr(err)

	insertedid, err := respon.LastInsertId()
	checkerr(err)
	fmt.Print(insertedid)

	insert.Close()
}

func Update_ticket(id, jenis, harga, stok_tiket int, awal, tujuan, jam string, wifi, meal, baggage bool) {
	db := connectdb()

	update, err := db.Prepare("UPDATE tiket_data SET jenis = ?, awal = ?, tujuan = ?, jam = ?, harga = ?, stok_tiket = ?, wifi = ?, meal = ?, baggage = ?) WHERE id = ?")
	checkerr(err)

	respon, err := update.Exec(jenis, harga, stok_tiket, awal, tujuan, jam, wifi, meal, baggage, id)
	checkerr(err)

	updatedid, err := respon.RowsAffected()
	checkerr(err)
	fmt.Print("Ticket Updated on ", updatedid)

	update.Close()
}

func Update_maskapai(id int, nama string) {
	db := connectdb()

	update, err := db.Prepare("UPDATE maskapai SET nama = ? WHERE id = ?")
	checkerr(err)

	respon, err := update.Exec(nama, id)
	checkerr(err)

	updatedid, err := respon.RowsAffected()
	checkerr(err)
	fmt.Print("Ticket Updated on ", updatedid)

	update.Close()
}
func GetMaskapai(namaMaskapai string) Maskapai {
	db := connectdb()
	result, err := db.Query("SELECT * FROM maskapai Where maskapai = ?", namaMaskapai)
	checkerr(err)
	defer result.Close()
	var maskapaiData = Maskapai{}

	for result.Next() {
		err := result.Scan(&maskapaiData.ID, &maskapaiData.Maskapai)
		checkerr(err)
	}
	return maskapaiData
}
func GetJenis(namaJenis string, ForeignIdMaskapai int) JenisTransportasi {
	db := connectdb()
	result, err := db.Query("SELECT * FROM jenis_transportasi Where maskapai = ? AND nama = ?", ForeignIdMaskapai, namaJenis)
	checkerr(err)
	defer result.Close()
	var JenisTransportasiData = JenisTransportasi{}

	for result.Next() {
		err := result.Scan(&JenisTransportasiData.ID, &JenisTransportasiData.Nama, &JenisTransportasiData.ForeignMaskapai)
		checkerr(err)
	}
	return JenisTransportasiData
}
func UpdateStockTiket(idTiket int) {

}
func Update_jenistransportasi(id, maskapai int, nama string) {
	db := connectdb()

	update, err := db.Prepare("UPDATE jenis_transportasi SET (nama = ?, maskapai = ?) WHERE id = ?")
	checkerr(err)

	respon, err := update.Exec(nama, maskapai, id)
	checkerr(err)

	updatedid, err := respon.RowsAffected()
	checkerr(err)
	fmt.Print("Ticket Updated on ", updatedid)

	update.Close()
}

func Delete_ticket(id int) {

	db := connectdb()

	del, err := db.Prepare("DELETE FROM tiket_data WHERE id=?")
	checkerr(err)

	respon, err := del.Exec(id)
	checkerr(err)

	deletedid, err := respon.RowsAffected()
	checkerr(err)

	fmt.Print("Ticket Deleted on ", deletedid)
	del.Close()
}

func Delete_maskapai(id int) {

	db := connectdb()

	del, err := db.Prepare("DELETE FROM maskapai WHERE id=?")
	checkerr(err)

	respon, err := del.Exec(id)
	checkerr(err)

	deletedid, err := respon.RowsAffected()
	checkerr(err)

	fmt.Print("Ticket Deleted on ", deletedid)
	del.Close()
}

func Delete_jenisTransportasi(id int) {

	db := connectdb()

	del, err := db.Prepare("DELETE FROM jenis_transportasi WHERE id=?")
	checkerr(err)

	respon, err := del.Exec(id)
	checkerr(err)

	deletedid, err := respon.RowsAffected()
	checkerr(err)

	fmt.Print("Ticket Deleted on ", deletedid)
	del.Close()
}

func SelectAllTiket() []JoinTiket {
	db := connectdb()
	result, err := db.Query("SELECT tiket_data.id, tiket_data.jenis, tiket_data.awal, tiket_data.tujuan, tiket_data.jam, tiket_data.harga, tiket_data.stok_tiket, tiket_data.wifi, tiket_data.meal, tiket_data.bagagge, jenis_transportasi.nama, maskapai.maskapai FROM tiket_data JOIN jenis_transportasi ON jenis_transportasi.id = tiket_data.jenis JOIN maskapai ON maskapai.id = jenis_transportasi.maskapai")

	checkerr(err)
	fmt.Println(result)
	var tiketArray []JoinTiket
	var tiketData = JoinTiket{}

	for result.Next() {
		err := result.Scan(&tiketData.ID, &tiketData.Jenis, &tiketData.Awal, &tiketData.Tujuan, &tiketData.Jam, &tiketData.Harga, &tiketData.Stok, &tiketData.Wifi, &tiketData.Meal, &tiketData.Baggage, &tiketData.Nama, &tiketData.Maskapai)
		checkerr(err)
		tiketArray = append(tiketArray, JoinTiket{ID: tiketData.ID, Jenis: tiketData.Jenis, Awal: tiketData.Awal, Tujuan: tiketData.Tujuan, Jam: tiketData.Jam, Harga: tiketData.Harga, Stok: tiketData.Stok, Wifi: tiketData.Wifi, Meal: tiketData.Meal, Baggage: tiketData.Baggage, Nama: tiketData.Nama, Maskapai: tiketData.Maskapai})
	}
	// fmt.Print(len(tiketArray))
	// for i := 0; i < len(tiketArray); i++ {
	// 	fmt.Println(tiketArray[i])
	// }

	return tiketArray
}

func SelectATiket(id int) []Tiket {
	db := connectdb()
	result, err := db.Query("SELECT * FROM tiket_data")

	checkerr(err)
	var tiketArray []Tiket
	var tiketData = Tiket{}

	for result.Next() {
		err := result.Scan(&tiketData.ID, &tiketData.Jenis, &tiketData.Awal, &tiketData.Tujuan, &tiketData.Jam, &tiketData.Harga, &tiketData.Stok, &tiketData.Wifi, &tiketData.Meal, &tiketData.Baggage)
		checkerr(err)
		if tiketData.ID == id {
			tiketArray = append(tiketArray, Tiket{ID: tiketData.ID, Jenis: tiketData.Jenis, Tujuan: tiketData.Tujuan, Jam: tiketData.Jam, Harga: tiketData.Harga, Stok: tiketData.Stok, Wifi: tiketData.Wifi, Meal: tiketData.Meal, Baggage: tiketData.Baggage})
		}
	}
	// fmt.Print(len(tiketArray))
	// for i := 0; i < len(tiketArray); i++ {
	// 	fmt.Println(tiketArray[i])
	// }

	return tiketArray
}
