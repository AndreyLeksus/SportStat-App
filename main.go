package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/http"
	"sportStatapp/auth"
	"sportStatapp/database"
	"sportStatapp/database/repository"
	"sportStatapp/model"
	"strconv"
	"text/template"
	"time"

	"github.com/labstack/echo/v4"
)

type Session struct {
	UserId        int
	ExpiExpiresAt time.Time
}

var m = make(map[string]Session, 0)

func GenerateSessionId() (string, error) {
	b := make([]byte, 32)

	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	str := hex.EncodeToString(b)

	return str, nil
}

func DeleteSession(sessionID string) {
	delete(m, sessionID)
}

var db *sql.DB

func main() {

	e := echo.New()

	var err error
	db, err = database.Connect()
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

	err = database.CreateSessionTable(db)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = database.CreateResultTable(db)
	if err != nil {
		fmt.Println(err)
		return
	}

	e.Static("/css", "static/css")
	e.Static("/js", "static/js")
	e.Static("/images", "static/images")

	api := e.Group("/api", authMiddleware)

	api.File("/email", "template/email.html")
	api.File("/period", "template/period.html")
	api.File("/sports", "template/sports.html")
	api.File("/gym/main-page", "template/gym/main-page.html")

	// страницы аунтефикации
	tmplSign := template.Must(template.ParseFiles("template/sign-in.html"))
	tmplReg := template.Must(template.ParseFiles("template/sign-up.html"))

	// страница выбора спорта
	tmplTakeSports := template.Must(template.ParseFiles("template/sports.html"))

	//футбол
	tmplAddResultfoot := template.Must(template.ParseFiles("template/football/add-fut.html"))
	tmplFootPage := template.Must(template.ParseFiles("template/football/main-page.html"))
	tmplMatchHistoryFoot := template.Must(template.ParseFiles("template/football/match-history-fut.html"))
	tmplRecordsFoot := template.Must(template.ParseFiles("template/football/records-fut.html"))

	//Зал
	tmplGymPage := template.Must(template.ParseFiles("template/gym/main-page.html"))

	// Вход
	e.GET("/sign-in", func(c echo.Context) error {
		return tmplSign.Execute(c.Response(), model.SignErr{})
	})

	api.GET("/create", func(c echo.Context) error {
		user_id, ok := c.Get("user_id").(int)

		if !ok {
			return c.String(http.StatusNotFound, "404")
		}

		return c.JSON(http.StatusOK, user_id)
	})

	e.POST("/sign-in", func(c echo.Context) error {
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
			return tmplSign.Execute(c.Response(), model.SignErr{
				Login:   login,
				ErrUser: err,
			})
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

		hashb, err := repository.GetUserHashPass(db, login)
		if err != nil {
			return tmplReg.Execute(c.Response(), model.RegErr{
				Login:   login,
				ErrUser: err,
			})
		}

		b = auth.CheckPassword(hashb, pass)
		if !b {
			return tmplReg.Execute(c.Response(), model.RegErr{
				Login:   login,
				ErrPass: "неправильный пароль",
			})
		}

		sessionID, err := GenerateSessionId()
		if err != nil {
			return tmplReg.Execute(c.Response(), model.RegErr{
				Login:   login,
				ErrUser: err,
			})
		}

		user_id, err := repository.GetUserID(db, login)
		if err != nil {
			fmt.Println(err)
		}

		err = repository.AddSession(db, sessionID, user_id)
		if err != nil {
			return tmplReg.Execute(c.Response(), model.RegErr{
				Login:   login,
				ErrUser: err,
			})
		}

		cookie := &http.Cookie{
			Name:     "session_id",
			Value:    sessionID,
			Path:     "/",
			HttpOnly: true,
			Secure:   false,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   3600,
		}

		c.SetCookie(cookie)

		return c.Redirect(http.StatusSeeOther, "/api/main-page")

	})

	//регистрация

	e.GET("/sign-up", func(c echo.Context) error {
		return tmplReg.Execute(c.Response(), model.RegErr{})
	})

	e.POST("/sign-up", func(c echo.Context) error {
		name := c.FormValue("name")
		login := c.FormValue("login")
		pass := c.FormValue("password")

		if login == "" {
			fmt.Println("flag1")
			return tmplReg.Execute(c.Response(), model.RegErr{
				Login:    login,
				ErrLogin: "Строка логина не может быть пустой",
			})
		}

		if pass == "" {
			fmt.Println("flag2")
			return tmplReg.Execute(c.Response(), model.RegErr{
				Login:   login,
				ErrPass: "поле пароля не может быть пустым",
			})
		}

		if len(pass) < 8 {
			fmt.Println("flag3")
			return tmplReg.Execute(c.Response(), model.SignErr{
				Login:   login,
				ErrPass: "длина пароля должна быть не меньше 8",
			})
		}

		b, err := repository.UserExist(db, login)
		if err != nil {
			fmt.Println("flag4")
			return tmplReg.Execute(c.Response(), model.RegErr{
				Login:   login,
				ErrUser: err,
			})
		}

		if b {
			fmt.Println("flag5")
			return tmplReg.Execute(c.Response(), model.RegErr{
				Login:    login,
				ErrLogin: "Такой пользователь уже существует!",
			})
		}

		passHash, err := auth.HashPassword(pass)
		if err != nil {
			return tmplReg.Execute(c.Response(), model.RegErr{})
		}

		err = repository.AddUser(db, name, login, passHash)

		session_id, err := GenerateSessionId()
		if err != nil {
			return tmplReg.Execute(c.Response(), model.RegErr{
				Login:   login,
				ErrUser: err,
			})

		}

		user_id, err := repository.GetUserID(db, login)
		if err != nil {
			fmt.Println(err)
		}

		err = repository.AddSession(db, session_id, user_id)
		if err != nil {
			fmt.Println("flag6")
			fmt.Println(err)
			return tmplReg.Execute(c.Response(), model.RegErr{
				ErrUser: err,
			})
		}

		cookie := &http.Cookie{
			Name:     "session_id",
			Value:    session_id,
			Path:     "/",
			HttpOnly: true,
			Secure:   false,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   3600,
		}

		c.SetCookie(cookie)

		return c.Redirect(http.StatusSeeOther, "/api/sports")
	})

	api.GET("/sports", func(c echo.Context) error {
		return tmplTakeSports.Execute(c.Response(), model.Page{})
	})

	api.POST("/sports", func(c echo.Context) error {
		user_id, b := c.Get("user_id").(int)
		if !b {
			return c.String(http.StatusNotFound, "404 Not Found")
		}

		sport := c.FormValue("sport")

		err := repository.UpdateSport(db, user_id, sport)
		if err != nil {
			return c.String(http.StatusInternalServerError, "500")
		}

		return c.Redirect(http.StatusSeeOther, "/api/main-page")
	})
	//главная страница

	api.GET("/main-page", func(c echo.Context) error {
		user_id, b := c.Get("user_id").(int)
		if !b {
			return c.String(http.StatusNotFound, "404 Not Found")
		}

		login, err := repository.GetUserLoginByID(db, user_id)
		if err != nil {
			return c.String(http.StatusNotFound, "404 Login Not Found")
		}

		sport, err := repository.GetSport(db, user_id)
		if err != nil {
			return err
		}
		if sport == "" {
			sport = "football"
		}

		switch sport {
		case "football":
			result, err := repository.GetResult(db, user_id)
			if err != nil {
				fmt.Println(err)
			}

			allMinutes, allGoals, allAssists, err := repository.CountMinutes(db, user_id)
			if err != nil {
				fmt.Println(err)
			}

			gradeAVG, err := repository.GetAverageGrade(db, user_id)
			if err != nil{
				return c.String(http.StatusBadRequest, "403")
			}

			return tmplFootPage.Execute(c.Response(), model.FootPage{
				Login:          login,
				IndividualList: result,
				CountMathes:    len(result),
				CountMinutes:   allMinutes,
				CountGoals:     allGoals,
				CountAssists:   allAssists,
				GradeAVG:       gradeAVG,
			})

		case "gym":
			return tmplGymPage.Execute(c.Response(), model.GymPage{
				Login: login,
			})

		default:
			return c.String(http.StatusBadRequest, "Неизвестный спорт")

		}

	})

	//Футбол
	api.GET("/football/Add-result", func(c echo.Context) error {
		user_id, b := c.Get("user_id").(int)
		if !b {
			return c.String(http.StatusNotFound, "404 Not Found")
		}

		login, err := repository.GetUserLoginByID(db, user_id)
		if err != nil {
			return c.String(http.StatusNotFound, "404 Login Not Found")
		}

		return tmplAddResultfoot.Execute(c.Response(), model.FootPage{
			Login: login,
		})
	})

	api.GET("/football/match-history-fut", func(c echo.Context) error {
		user_id, b := c.Get("user_id").(int)
		if !b {
			return c.String(http.StatusNotFound, "404 Not Found")
		}

		login, err := repository.GetUserLoginByID(db, user_id)
		if err != nil {
			return c.String(http.StatusNotFound, "404 Login Not Found")
		}

		result, err := repository.GetResult(db, user_id)
		if err != nil {
			fmt.Println(err)
		}

		return tmplMatchHistoryFoot.Execute(c.Response(), model.FootPage{
			Login:          login,
			IndividualList: result,
		})

	})

	api.GET("/football/records-fut", func(c echo.Context) error {
		user_id, b := c.Get("user_id").(int)
		if !b {
			return c.String(http.StatusNotFound, "404 Not Found")
		}

		login, err := repository.GetUserLoginByID(db, user_id)
		if err != nil {
			return c.String(http.StatusNotFound, "404 Login Not Found")
		}

		recordGoals, err := repository.GetRecordGoals(db, user_id)
		if err != nil {
			return c.String(http.StatusInternalServerError, "500")
		}

		return tmplRecordsFoot.Execute(c.Response(), model.FootPage{
			Login:       login,
			RecordGoals: recordGoals,
		})
	})

	api.POST("/football/Add-result", func(c echo.Context) error {

		user_id, b := c.Get("user_id").(int)
		if !b {
			return c.String(http.StatusNotFound, "404 Not Found")
		}

		login, err := repository.GetUserLoginByID(db, user_id)
		if err != nil {
			return c.String(http.StatusNotFound, "404 Login Not Found")
		}
		date := c.FormValue("date")
		opponent := c.FormValue("opponent")
		score := c.FormValue("score")
		goals, _ := strconv.Atoi(c.FormValue("goals"))
		assists, _ := strconv.Atoi(c.FormValue("assists"))
		minutes, _ := strconv.Atoi(c.FormValue("minutes"))
		grade, _ := strconv.Atoi(c.FormValue("grade"))

		res := model.Result{
			Date:     date,
			Opponent: opponent,
			Score:    score,
			Goals:    goals,
			Assists:  assists,
			Grade:    grade,
		}

		err = repository.AddResult(db, user_id, date, opponent, score, goals, assists, minutes, float64(grade))
		if err != nil {
			fmt.Println(err)
		}

		return tmplAddResultfoot.Execute(c.Response(), model.AddResult{
			Login: login,
			Res:   res,
		})
	})

	//Зал

	// api.GET()

	api.POST("/change-sport", func(c echo.Context) error {
		userID, ok := c.Get("user_id").(int)
		if !ok {
			return echo.ErrUnauthorized
		}
		sport := c.FormValue("sport")
		if sport != "football" && sport != "gym" {
			return c.String(http.StatusBadRequest, "Этот вид спорта пока недоступен")
		}
		err := repository.UpdateSport(db, userID, sport)
		if err != nil {
			return err
		}
		return c.Redirect(http.StatusSeeOther, "/api/main-page")
	})

	e.Start(":8080")

}

func authMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {

		cookieValue, err := c.Cookie("session_id")
		if err != nil {
			return c.String(http.StatusUnauthorized, "401")
		}

		User_id, b := repository.GetSession(db, cookieValue.Value)
		if !b {
			return c.String(http.StatusUnauthorized, "401")
		}

		c.Set("user_id", User_id)

		return next(c)
	}
}

func CountAsists(result []model.Result) int {
	sumAssits := 0

	for _, v := range result {
		sumAssits += v.Assists
	}

	return sumAssits

}
