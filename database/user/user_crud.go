package user

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	ISAdmin  bool   `json:"isAdmin"`
}
type UserBooking struct {
	User_ID  int    `json:"User_ID"`
	Tiket_ID int    `json:"Tiket_ID"`
	KTP      string `json:"KTP"`
	FullName string `json:"FullName"`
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

func Insert_user(username, email, password string, isAdmin bool) {

	db := connectdb()

	insert, err := db.Prepare("INSERT INTO userdata (username, email, password, isAdmin) VALUES (?,?,?,?)")
	checkerr(err)

	respon, err := insert.Exec(username, email, password, isAdmin)
	checkerr(err)

	insertedid, err := respon.LastInsertId()
	checkerr(err)
	fmt.Print(insertedid)

	insert.Close()
}
func Insert_UserBooking(User_ID int, Tiket_ID int, KTP string, FullName string) {

	db := connectdb()

	insert, err := db.Prepare("INSERT INTO usertiket (user_id, tiket_id, KTP, FullName) VALUES (?,?,?,?)")
	checkerr(err)

	respon, err := insert.Exec(User_ID, Tiket_ID, KTP, FullName)
	checkerr(err)

	insertedid, err := respon.LastInsertId()
	checkerr(err)
	fmt.Print(insertedid)

	insert.Close()
}

func Update_user(id int, username, email, password string) {
	db := connectdb()

	update, err := db.Prepare("UPDATE userdata SET username = ?, email = ?, password = ?) WHERE id = ?")
	checkerr(err)

	respon, err := update.Exec(username, email, password, id)
	checkerr(err)

	updatedid, err := respon.RowsAffected()
	checkerr(err)
	fmt.Print("Ticket Updated on ", updatedid)

	update.Close()
}

func Delete_user(id int) {

	db := connectdb()

	del, err := db.Prepare("DELETE FROM userdata WHERE id=?")
	checkerr(err)

	respon, err := del.Exec(id)
	checkerr(err)

	deletedid, err := respon.RowsAffected()
	checkerr(err)

	fmt.Print("Ticket Deleted on ", deletedid)
	del.Close()
}

func GetUser(email string, password string) User {
	db := connectdb()
	result, err := db.Query("SELECT * FROM userdata Where email = ? AND password = ?", email, password)
	checkerr(err)
	defer result.Close()
	var userData = User{}

	for result.Next() {
		err := result.Scan(&userData.ID, &userData.Username, &userData.Email, &userData.Password, &userData.ISAdmin)
		checkerr(err)
	}
	return userData
}

func SelectAllTiket() []User {
	db := connectdb()
	result, err := db.Query("SELECT * FROM userdata")

	checkerr(err)
	var userArray []User
	var userData = User{}

	for result.Next() {
		err := result.Scan(&userData.ID, &userData.Username, &userData.Email, &userData.Password, &userData.ISAdmin)
		checkerr(err)
		userArray = append(userArray, User{ID: userData.ID, Username: userData.Username, Email: userData.Email, Password: userData.Password, ISAdmin: userData.ISAdmin})
	}
	// fmt.Print(len(tiketArray))
	// for i := 0; i < len(tiketArray); i++ {
	// 	fmt.Println(tiketArray[i])
	// }

	return userArray
}

func SelectATiket(id int) []User {
	db := connectdb()
	result, err := db.Query("SELECT * FROM userdata")

	checkerr(err)
	var userArray []User
	var userData = User{}

	for result.Next() {
		err := result.Scan(&userData.ID, &userData.Username, &userData.Email, &userData.Password, &userData.ISAdmin)
		checkerr(err)

		if userData.ID == id {
			userArray = append(userArray, User{ID: userData.ID, Username: userData.Username, Email: userData.Email, Password: userData.Password, ISAdmin: userData.ISAdmin})
		}
	}
	// fmt.Print(len(tiketArray))
	// for i := 0; i < len(tiketArray); i++ {
	// 	fmt.Println(tiketArray[i])
	// }

	return userArray
}
