package main

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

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
		c.HTML(http.StatusOK, "landing.html", gin.H{
			"content": "This is an index page...",
		})
	})
	// Render the register page
	router.GET("/register", func(c *gin.Context) {
		c.HTML(http.StatusOK, "register.html", gin.H{
			"content": "This is an index page...",
		})
	})
	// Render the login page
	router.GET("/login", func(c *gin.Context) {
		c.HTML(http.StatusOK, "login.html", gin.H{
			"content": "This is an index page...",
		})
	})
	// Render the Home page
	router.GET("/home", func(c *gin.Context) {
		c.HTML(http.StatusOK, "home.html", gin.H{
			"content": "This is an index page...",
		})
	})
	// Render the About_us page
	router.GET("/about_us", func(c *gin.Context) {
		c.HTML(http.StatusOK, "about_us.html", gin.H{
			"content": "This is an index page...",
		})
	})
	// render view ticket
	router.GET("/viewticket", func(c *gin.Context) {
		c.HTML(http.StatusOK, "ticketview.html", gin.H{
			"content": "This is an index page...",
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
	router.Run("localhost:8080")
}
