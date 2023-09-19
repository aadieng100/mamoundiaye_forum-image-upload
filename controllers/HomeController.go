package controllers

import (
	"database/sql"
	"fmt"
	helper "forum/helpers"
	"forum/models"
	"net/http"
	"strconv"
)

type UserData struct {
	Datas      interface{}
	IsAuth     bool
	Cats       []models.Category
	Pagin      models.Metadata
	User       models.User
	Comments   []models.Comment
	ErrorLog   string
	CurrentCat int
}

var DB *sql.DB

// w http.ResponseWriter, r *http.Request

type Data struct {
	Posts []models.Post
	Meta  models.Metadata
}

func Home(w http.ResponseWriter, r *http.Request) {
	// check if user is authencificated
	isAuth, email := helper.Auth(DB, r)
	user := models.User{}
	var erruser error
	if isAuth {
		if erruser = user.GetOneUser(DB, email); erruser != nil {
			helper.ErrorPage(w, 500)
			return
		}
	}

	Cat, errcookie := r.Cookie("cat")
	Cats := ""
	query := ""
	CurrenCat := 0
	if errcookie == nil {
		Cats = Cat.Value
		Cat_idd, errconv := strconv.Atoi(Cats)
		CurrenCat = Cat_idd
		if errconv == nil {
			query = `SELECT COUNT(p.id) OVER() FROM Post p 
			JOIN "Post_Category" pt on pt."Pos_id"=p.id where pt."Cat_id"=` + strconv.Itoa(Cat_idd)
			Datas.CurrentCat = Cat_idd
		} else {
			query = `SELECT COUNT(id) OVER() FROM Post`
		}
	} else {
		query = `SELECT COUNT(id) OVER() FROM Post`
	}

	pagination, metadata, err := helper.SetPagination(DB, r, user, query)
	if err != nil {
		helper.ErrorPage(w, 500)
		return
	}
	var post models.Post
	userData, err := helper.GetData(r, DB, post.GetAllPosts, pagination, w, isAuth, metadata, user)
	userData.CurrenCat = CurrenCat
	if err != nil {
		helper.ErrorPage(w, 500)
		return
	}
	userData.ErrorLog=Datas.ErrorLog
	errt := helper.RenderTemplateWithLoyout(w, "pages/home", userData)
	Datas=UserData{}
	if errt != nil {
		fmt.Println(errt)
		helper.ErrorPage(w, 404)
		return
	}
}
