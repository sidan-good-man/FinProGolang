package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"strings"
	"tiket"
	"user"

	"github.com/gin-gonic/gin"
)

var idCookies = 0

func checkerr(err error) {
	if err != nil {
		panic(err.Error())
	} else {
		//
	}
}
func getTiketKereta(c *gin.Context) {

}

func showAllTiket(c *gin.Context) {
	showData := tiket.SelectAllTiket()
	c.IndentedJSON(http.StatusOK, showData)
}

func main() {
	// Make a router for the go Gin Gonic
	router := gin.Default()
	// Make a function to be used at the templating
	router.SetFuncMap(template.FuncMap{
		"upper": strings.ToUpper,
	})

	// load static files at the assets such as CSS
	router.Static("/assets", "./assets")
	// Load the template files such as html
	router.LoadHTMLGlob("templates/*.html")

	// To reduce warning about not safe proxies or setting the value
	router.SetTrustedProxies(nil)
	// Render the index.html at the route of '/'
	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "landing.html", gin.H{})
	})
	// Render the register page
	router.GET("/register", func(c *gin.Context) {
		c.HTML(http.StatusOK, "register.html", gin.H{
			"content": "This is an index page...",
		})
	})
	// Handle the data submission in register
	router.POST("/register", func(c *gin.Context) {
		username := c.PostForm("username")
		email := c.PostForm("email")
		password := c.PostForm("password")
		tempUser := user.GetUser(email, password)
		if tempUser.Email != email {
			fmt.Println(tempUser.Email)
			fmt.Println(email)
			user.Insert_user(username, email, password, false)
			c.Redirect(http.StatusFound, "/home")
		}
		c.HTML(http.StatusOK, "register.html", gin.H{
			"Error": "Email has aldready been used",
		})
	})
	// Render the login page
	router.GET("/login", func(c *gin.Context) {
		c.HTML(http.StatusOK, "login.html", gin.H{})
	})
	// Handle the data submission in login
	router.POST("/login", func(c *gin.Context) {
		email := c.PostForm("email")
		password := c.PostForm("password")
		tempResult := user.GetUser(email, password)
		fmt.Println(tempResult.Password)
		if tempResult.Password != password {
			c.HTML(http.StatusOK, "login.html", gin.H{
				"Error": "Invalid Credential",
			})
		}
		idCookies = tempResult.ID
		c.Redirect(http.StatusFound, "/home")
	})
	// Render the Home page
	router.GET("/home", func(c *gin.Context) {
		fmt.Print(idCookies)
		c.HTML(http.StatusOK, "home.html", gin.H{
			"content": "This is an index page...",
		})
	})
	// Render the About_us page
	router.GET("/about_us", func(c *gin.Context) {
		c.HTML(http.StatusOK, "about_us.html", gin.H{})
	})
	// Render the reg_success page
	router.GET("/reg_success", func(c *gin.Context) {
		c.HTML(http.StatusOK, "reg_success.html", gin.H{})
	})
	// Render the Admin Login page
	router.GET("/Admin", func(c *gin.Context) {
		c.HTML(http.StatusOK, "adminLogin.html", gin.H{
			"error": "Invalid Password",
		})
	})

	//								ADD MENU API

	//Render the admin add menu
	router.GET("/Admin/addMenu", func(c *gin.Context) {
		c.HTML(http.StatusOK, "adminAddmenu.html", gin.H{})
	})
	//Handle the data submission in add maskapai
	router.POST("/Admin/addMenu/addMaskapai", func(c *gin.Context) {
		nama := c.PostForm("nama")

		tiket.Insert_maskapai(nama)

		c.Redirect(http.StatusFound, "/home")

		c.HTML(http.StatusOK, "addMaskapai.html", gin.H{})
	})
	// Render the addjenistransportasi page
	router.GET("/Admin/addMenu/addJenisTransportasi", func(c *gin.Context) {
		c.HTML(http.StatusOK, "addJenisTransportasi.html", gin.H{
			"content": "add transportasi page",
		})
	})
	//Handle the data submission in jenis transportasi form
	router.POST("/Admin/addMenu/addJenisTransportasi", func(c *gin.Context) {
		nama := c.PostForm("nama")
		maskapai, err := strconv.Atoi(c.PostForm("maskapai"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		tiket.Insert_jenistransportasi(nama, maskapai)

		c.Redirect(http.StatusFound, "/home")

		c.HTML(http.StatusOK, "addJenisTransportasi.html", gin.H{})
	})
	// Render the addtiket page
	router.GET("/Admin/addMenu/addTicket", func(c *gin.Context) {
		c.HTML(http.StatusOK, "addTicket.html", gin.H{
			"content": "add tiket page",
		})
	})
	//Handle the data submission in add ticket form
	router.POST("/Admin/addMenu/addTicket", func(c *gin.Context) {
		jenistiket, err := strconv.Atoi(c.PostForm("jenis"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		hargatiket, err := strconv.Atoi(c.PostForm("harga"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		stoktiket, err := strconv.Atoi(c.PostForm("stok_tiket"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		awaltiket := c.PostForm("awal")
		tujuantiket := c.PostForm("tujuan")
		jamtiket := c.PostForm("jam")

		wifitiket, err := strconv.ParseBool(c.PostForm("wifi"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		mealtiket, err := strconv.ParseBool(c.PostForm("meal"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		baggagetiket, err := strconv.ParseBool(c.PostForm("baggage"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		tiket.Insert_ticket(jenistiket, hargatiket, stoktiket, awaltiket, tujuantiket, jamtiket, wifitiket, mealtiket, baggagetiket)

		c.HTML(http.StatusOK, "addTicket.html", gin.H{})
	})

	//								DELETE MENU API

	//Render the admin delete menu
	router.GET("/Admin/deleteMenu", func(c *gin.Context) {
		c.HTML(http.StatusOK, "adminDeletemenu.html", gin.H{})
	})
	//Render the admin delete menu maskapai
	router.GET("/Admin/deleteMenu/deleteMaskapai", func(c *gin.Context) {
		c.HTML(http.StatusOK, "deleteMaskapai.html", gin.H{})
	})
	//Handle the data submission in delete maskapai form
	router.POST("/Admin/deleteMenu/deleteMaskapai", func(c *gin.Context) {
		id, err := strconv.Atoi(c.PostForm("id"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		tiket.Delete_maskapai(id)

		c.Redirect(http.StatusFound, "/home")

		c.HTML(http.StatusOK, "deleteMaskapai.html", gin.H{})
	})
	//Render the admin delete menu jenis transportasi
	router.GET("/Admin/deleteMenu/deleteJenisTransportasi", func(c *gin.Context) {
		c.HTML(http.StatusOK, "deleteJenisTransportasi.html", gin.H{})
	})
	//Handle the data submission in delete jenis transportasi form
	router.POST("/Admin/deleteMenu/deleteJenisTransportasi", func(c *gin.Context) {
		id, err := strconv.Atoi(c.PostForm("id"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		tiket.Delete_jenisTransportasi(id)

		c.Redirect(http.StatusFound, "/home")

		c.HTML(http.StatusOK, "deleteJenisTransportasi.html", gin.H{})
	})
	//Render the admin delete menu tiket
	router.GET("/Admin/deleteMenu/deleteTiket", func(c *gin.Context) {
		c.HTML(http.StatusOK, "deleteTiket.html", gin.H{})
	})
	//Handle the data submission in delete tiket form
	router.POST("/Admin/deleteMenu/deleteTiket", func(c *gin.Context) {
		id, err := strconv.Atoi(c.PostForm("id"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		tiket.Delete_ticket(id)

		c.Redirect(http.StatusFound, "/home")

		c.HTML(http.StatusOK, "deleteTiket.html", gin.H{})
	})

	//								UPDATE MENU API

	//Render the admin update menu
	router.GET("/Admin/updateMenu", func(c *gin.Context) {
		c.HTML(http.StatusOK, "adminUpdatemenu.html", gin.H{})
	})
	//Render the admin update menu maskapai
	router.GET("/Admin/updateMenu/updateMaskapai", func(c *gin.Context) {
		c.HTML(http.StatusOK, "updateMaskapai.html", gin.H{})
	})
	//Handle the data submission in update maskapai form
	router.POST("/Admin/updateMenu/updateMaskapai", func(c *gin.Context) {
		id, err := strconv.Atoi(c.PostForm("id"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		nama := c.PostForm("nama")

		tiket.Update_maskapai(id, nama)

		c.Redirect(http.StatusFound, "/home")

		c.HTML(http.StatusOK, "updateMaskapai.html", gin.H{})
	})
	//Render the admin update menu jenis transportasi
	router.GET("/Admin/updateMenu/updateJenisTransportasi", func(c *gin.Context) {
		c.HTML(http.StatusOK, "updateJenisTransportasi.html", gin.H{})
	})
	//Handle the data submission in update jenis transportation form
	router.POST("/Admin/updateMenu/updateJenisTransportasi", func(c *gin.Context) {
		id, err := strconv.Atoi(c.PostForm("id"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		maskapaiId, err := strconv.Atoi(c.PostForm("maskapai"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		nama := c.PostForm("nama")

		tiket.Update_jenistransportasi(id, maskapaiId, nama)

		c.Redirect(http.StatusFound, "/home")

		c.HTML(http.StatusOK, "updateJenisTransportasi.html", gin.H{})
	})
	//Render the admin update menu tiket
	router.GET("/Admin/updateMenu/updateTiket", func(c *gin.Context) {
		c.HTML(http.StatusOK, "updateTiket.html", gin.H{})
	})
	//Handle the data submission in update ticket form
	router.POST("/Admin/updateMenu/updateTiket", func(c *gin.Context) {
		id, err := strconv.Atoi(c.PostForm("id"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		jenistiket, err := strconv.Atoi(c.PostForm("jenis"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		hargatiket, err := strconv.Atoi(c.PostForm("harga"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		stoktiket, err := strconv.Atoi(c.PostForm("stok_tiket"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		awaltiket := c.PostForm("awal")
		tujuantiket := c.PostForm("tujuan")
		jamtiket := c.PostForm("jam")

		wifitiket, err := strconv.ParseBool(c.PostForm("wifi"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		mealtiket, err := strconv.ParseBool(c.PostForm("meal"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		baggagetiket, err := strconv.ParseBool(c.PostForm("baggage"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		tiket.Update_ticket(id, jenistiket, hargatiket, stoktiket, awaltiket, tujuantiket, jamtiket, wifitiket, mealtiket, baggagetiket)

		c.HTML(http.StatusOK, "updateTiket.html", gin.H{})
	})
	//Render the customer booking ticket page
	router.GET("/buyticket/:param1/:param2", func(c *gin.Context) {
		JenisTiket := c.Param("param1")
		IdTiket := c.Param("param2")
		resp, err := http.Get("http://localhost:8080/AllTiketAPI/" + JenisTiket + "/" + IdTiket)
		IdTiketINT, err2 := strconv.Atoi(IdTiket)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if err2 != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		defer resp.Body.Close()
		var tiketKendaraan []tiket.JoinTiket
		if resp.StatusCode == http.StatusOK {
			bodyBytes, _ := ioutil.ReadAll(resp.Body)
			var TiketStruct []tiket.JoinTiket
			err := json.Unmarshal(bodyBytes, &TiketStruct)
			if err != nil {
				fmt.Printf("There was an error decoding the json. err = %s", err)
				return
			}
			for i := 0; i < len(TiketStruct); i++ {
				if strings.ToUpper(TiketStruct[i].Nama) == strings.ToUpper(JenisTiket) && TiketStruct[i].ID == IdTiketINT {
					tiketKendaraan = append(tiketKendaraan, TiketStruct[i])
				}
			}
			fmt.Printf("API Response as struct %+v\n", TiketStruct)
		}
		fmt.Print("API Response as struct ", tiketKendaraan)
		c.HTML(http.StatusOK, "custBook.html", gin.H{
			"tiketKendaraan": tiketKendaraan})
	})
	// render view ticket
	router.GET("/AllTicket/:param1", func(c *gin.Context) {
		JenisTiket := c.Param("param1")
		resp, err := http.Get("http://localhost:8080/AllTiketAPI/" + JenisTiket)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		defer resp.Body.Close()
		var tiketKendaraan []tiket.JoinTiket
		if resp.StatusCode == http.StatusOK {

			bodyBytes, _ := ioutil.ReadAll(resp.Body)

			// Convert response body to Tiket struct
			var TiketStruct []tiket.JoinTiket
			err := json.Unmarshal(bodyBytes, &TiketStruct)
			if err != nil {
				fmt.Printf("There was an error decoding the json. err = %s", err)
				return
			}
			for i := 0; i < len(TiketStruct); i++ {
				if strings.ToUpper(TiketStruct[i].Nama) == strings.ToUpper(JenisTiket) {
					tiketKendaraan = append(tiketKendaraan, TiketStruct[i])
				}
			}
			fmt.Printf("API Response as struct %+v\n", TiketStruct)
		}
		c.HTML(http.StatusOK, "ticketview.html", gin.H{
			"tiketKendaraan": tiketKendaraan,
			"JenisTiket":     JenisTiket,
		})
	})
	// render view ticket
	router.POST("/AllTicket/:param1", func(c *gin.Context) {
		JenisTiket := c.Param("param1")
		Deprature := c.PostForm("Deprature")
		Arrival := c.PostForm("Arrival")
		resp, err := http.Get("http://localhost:8080/AllTiketAPI/" + JenisTiket)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		defer resp.Body.Close()
		var tiketKendaraan []tiket.JoinTiket
		if resp.StatusCode == http.StatusOK {

			bodyBytes, _ := ioutil.ReadAll(resp.Body)

			// Convert response body to Tiket struct
			var TiketStruct []tiket.JoinTiket
			err := json.Unmarshal(bodyBytes, &TiketStruct)
			if err != nil {
				fmt.Printf("There was an error decoding the json. err = %s", err)
				return
			}
			for i := 0; i < len(TiketStruct); i++ {
				if strings.ToUpper(TiketStruct[i].Nama) == strings.ToUpper(JenisTiket) && strings.ToUpper(Deprature) == strings.ToUpper(TiketStruct[i].Awal) && strings.ToUpper(Arrival) == strings.ToUpper(TiketStruct[i].Tujuan) {
					tiketKendaraan = append(tiketKendaraan, TiketStruct[i])
				}
			}
			fmt.Printf("API Response as struct %+v\n", TiketStruct)
		}
		c.HTML(http.StatusOK, "ticketview.html", gin.H{
			"tiketKendaraan": tiketKendaraan,
			"JenisTiket":     JenisTiket,
		})
	})
	router.GET("/lupa_pass", func(c *gin.Context) {
		c.HTML(http.StatusOK, "lupa_pass.html", gin.H{
			"content": "This is an index page...",
		})
	})
	router.GET("/mybooking", func(c *gin.Context) {
		c.HTML(http.StatusOK, "mybooking.html", gin.H{
			"content": "This is an index page...",
		})
	})
	// REST API for All Tickets
	router.GET("/AllTiketAPI", showAllTiket)
	// Rest API for train, airplane, bus ticket
	router.GET("/AllTiketAPI/:param1", func(c *gin.Context) {
		resp, err := http.Get("http://localhost:8080/AllTiketAPI")
		JenisTiket := c.Param("param1")
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		defer resp.Body.Close()
		var tiketKendaraan []tiket.JoinTiket
		if resp.StatusCode == http.StatusOK {

			bodyBytes, _ := ioutil.ReadAll(resp.Body)

			// Convert response body to Tiket struct
			var TiketStruct []tiket.JoinTiket
			err := json.Unmarshal(bodyBytes, &TiketStruct)
			if err != nil {
				fmt.Printf("There was an error decoding the json. err = %s", err)
				return
			}
			for i := 0; i < len(TiketStruct); i++ {
				if strings.ToUpper(TiketStruct[i].Nama) == strings.ToUpper(JenisTiket) {
					tiketKendaraan = append(tiketKendaraan, TiketStruct[i])
				}
			}
			fmt.Printf("API Response as struct %+v\n", TiketStruct)
		}
		c.IndentedJSON(http.StatusOK, tiketKendaraan)
	})
	// Rest API for train, airplane, bus single ticket
	router.GET("/AllTiketAPI/:param1/:param2", func(c *gin.Context) {
		resp, err := http.Get("http://localhost:8080/AllTiketAPI")
		JenisTiket := c.Param("param1")
		IdTiket, err2 := strconv.Atoi(c.Param("param2"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if err2 != nil {
			fmt.Println(err2)
			os.Exit(1)
		}
		defer resp.Body.Close()
		var tiketKendaraan []tiket.JoinTiket
		if resp.StatusCode == http.StatusOK {

			bodyBytes, _ := ioutil.ReadAll(resp.Body)

			// Convert response body to Tiket struct
			var TiketStruct []tiket.JoinTiket
			err := json.Unmarshal(bodyBytes, &TiketStruct)
			if err != nil {
				fmt.Printf("There was an error decoding the json. err = %s", err)
				return
			}
			for i := 0; i < len(TiketStruct); i++ {
				if strings.ToUpper(TiketStruct[i].Nama) == strings.ToUpper(JenisTiket) && TiketStruct[i].ID == IdTiket {
					tiketKendaraan = append(tiketKendaraan, TiketStruct[i])
				}
			}
			fmt.Printf("API Response as struct %+v\n", TiketStruct)
		}
		c.IndentedJSON(http.StatusOK, tiketKendaraan)
	})
	// Rest API for buy ticket
	router.POST("/BuyTicket/:param2", func(c *gin.Context) {
		param2Int, err := strconv.Atoi(c.Param("param2"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		var UserBooking = user.UserBooking{
			User_ID:  idCookies,
			Tiket_ID: param2Int,
			KTP:      c.PostForm("KTP"),
			FullName: c.PostForm("FullName"),
		}
		c.IndentedJSON(http.StatusOK, UserBooking)
	})
	router.Run("localhost:8080")
}
