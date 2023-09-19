package controllers

import (
	"fmt"
	helper "forum/helpers"
	"forum/models"
	"html"
	"net/http"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var Error string

var user = models.User{}

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	Data := struct {
		Error  string
		User   models.User
		IsAuth bool
	}{
		Error:  Error,
		User:   user,
		IsAuth: false,
	}
	if strings.ToLower(r.Method) == "get" {
		// fmt.Println("Acces Register")

		err := helper.RenderTemplateWithLoyout(w, "pages/register", Data)
		user = models.User{}
		Error = ""
		if err != nil {
			helper.ErrorPage(w, 404)
			fmt.Println(err)
			return
		}
	} else if strings.ToLower(r.Method) == "post" {
		erf := r.ParseForm()
		if erf != nil {
			helper.ErrorPage(w, 500)
		}
		user.FirthName = html.EscapeString(strings.TrimSpace(r.FormValue("firthname")))
		user.LastName = html.EscapeString(strings.TrimSpace(r.FormValue("lastname")))
		user.Email = html.EscapeString(strings.TrimSpace(r.FormValue("email")))
		user.Password = r.FormValue("password")
		repeatpassword := r.FormValue("repeatpassword")
		user.Username = html.EscapeString(strings.TrimSpace(r.FormValue("username")))

		if !verifLen(user.FirthName, user.Username, user.Password) {
			Error = "Enter at least 4 input characters"
			http.Redirect(w, r, "/register", 302)
			return
		}
		if !isEmailValid(user.Email) {
			Error = "bad format of email"
			http.Redirect(w, r, "/register", 302)
			return
		}
		if user.Password != repeatpassword {
			Error = "Passwords do not match"
			http.Redirect(w, r, "/register", 302)
			return
		} else {
			haspassword, erft := bcrypt.GenerateFromPassword([]byte(user.Password), 5)
			user.Password = string(haspassword)
			err := user.InsertData(DB, user.LastName, "", user.Email, user.FirthName, user.Password, user.Username)
			if err != nil || erft != nil {
				if strings.HasPrefix(err.Error(), "UNIQUE constraint failed:") {
					Error = "Email already exists"
					http.Redirect(w, r, "/register", 302)
					return
				} else {
					fmt.Println(err)
					helper.ErrorPage(w, 500)
					return
				}
			}
			user = models.User{}
			Error = ""
			http.Redirect(w, r, "/login", 302)
			return
		}

	} else {
		helper.ErrorPage(w, 405)
	}
}

func isEmailValid(e string) bool {
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,4}$`)
	return emailRegex.MatchString(e)
}

func verifLen(data ...string) bool {
	for _, v := range data {
		if len(v) < 4 {
			return false
		}
	}
	return true
}
