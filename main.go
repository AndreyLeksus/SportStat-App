package main

import (
	"fmt"
	"net/http"
	"sportStatapp/database"
	"sportStatapp/database/repository"
	"sportStatapp/model"
	"text/template"

	"github.com/labstack/echo/v4"
)

func main() {

	e := echo.New()

	db, err := database.Connect()
	if err != nil {
		fmt.Println(err)
		return
	}

	defer db.Close()

	err = database.CreateUserTable(db)
	if err != nil {
		fmt.Println(err)
		return
	}

	e.Static("/css", "/static/css")

	api := e.Group("api")

	tmplSign := template.Must(template.ParseFiles("template/sign-in.html"))

	// Вход
	api.GET("/sign-in", func(c echo.Context) error {
		return tmplSign.Execute(c.Response(), model.SignErr{})
	})

	api.GET("/create", func(c echo.Context) error {
		return c.JSON(http.StatusOK, "УСПЕШНО")
	})

	api.POST("/sign-in", func(c echo.Context) error {
		login := c.FormValue("login")
		pass := c.FormValue("password")

		if login == "" {
			fmt.Println("flag1")
			return tmplSign.Execute(c.Response(), model.SignErr{
				Login:    login,
				ErrLogin: "Строка логина не может быть пустой",
			})
		}

		b, err := repository.UserExist(db, login)
		if err != nil {
			fmt.Println("flag2")
			return err
		}

		if !b {
			return tmplSign.Execute(c.Response(), model.SignErr{
				Login:    login,
				ErrLogin: "пользователь с таким логином не найден",
			})
		}

		if pass == "" {
			return tmplSign.Execute(c.Response(), model.SignErr{
				Login:   login,
				ErrPass: "поле пароля не может быть пустым",
			})
		}

		if len(pass) < 8 {
			return tmplSign.Execute(c.Response(), model.SignErr{
				Login:   login,
				ErrPass: "длина пароля должна быть не меньше 8",
			})
		}

		return c.Redirect(http.StatusSeeOther, "/")

	})

	e.Start(":8080")

}
