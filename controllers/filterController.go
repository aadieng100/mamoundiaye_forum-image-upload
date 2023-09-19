package controllers

import (
	"fmt"
	helper "forum/helpers"
	"forum/models"
	"net/http"
	"strconv"
)

func LikedPosts(w http.ResponseWriter, r *http.Request) {
	isAuth, email := helper.Auth(DB, r)
	user := models.User{}
	var err error
	if isAuth {
		err = user.GetOneUser(DB, email)
	}
	if err != nil {
		helper.ErrorPage(w, 500)
		return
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
			query = `SELECT COUNT(a.id) FROM "Appreciation"  a
			JOIN "Post_Category" pt on pt."Pos_id"=a."Pos_id"
			WHERE  like=1 AND "Use_id"=? and a."Pos_id">=1 and pt."Cat_id"=` + strconv.Itoa(Cat_idd)
		} else {
			query = `SELECT COUNT(id) FROM "Appreciation" WHERE  like=1 AND "Use_id"=? and "Pos_id">=1`
		}
	} else {
		query = `SELECT COUNT(id) FROM "Appreciation" WHERE  like=1 AND "Use_id"=? and "Pos_id">=1`
	}

	pagination, metadata, err := helper.SetPagination(DB, r, user, query)
	if err != nil {
		helper.ErrorPage(w, 500)
		return
	}
	userData, err := helper.GetData(r, DB, user.GetLikedPosts, pagination, w, isAuth, metadata, user)
	userData.CurrenCat = CurrenCat
	if err != nil {
		helper.ErrorPage(w, 500)
		return
	}

	errt := helper.RenderTemplateWithLoyout(w, "pages/home", userData)
	if errt != nil {
		fmt.Println(errt)
		helper.ErrorPage(w, 404)
		return
	}

}

func CreatedPosts(w http.ResponseWriter, r *http.Request) {	isAuth, email := helper.Auth(DB, r)
	user := models.User{}
	var err error
	if isAuth {
		err = user.GetOneUser(DB, email)
	}
	if err != nil {
		helper.ErrorPage(w, 500)
		return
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
			JOIN "Post_Category" pt on pt."Pos_id"=p.id where pt."Cat_id"=` + strconv.Itoa(Cat_idd) + ` AND "Use_id"=?`
		} else {
			query = `SELECT COUNT(id) FROM Post WHERE "Use_id"=?`
		}
	} else {
		query = `SELECT COUNT(id) FROM Post WHERE "Use_id"=?`
	}

	pagination, metadata, err := helper.SetPagination(DB, r, user, query)
	if err != nil {
		helper.ErrorPage(w, 500)
		return
	}
	userData, err := helper.GetData(r, DB, user.GetUserPosts, pagination, w, isAuth, metadata, user)
	userData.CurrenCat = CurrenCat
	if err != nil {
		helper.ErrorPage(w, 500)
		return
	}

	errt := helper.RenderTemplateWithLoyout(w, "pages/home", userData)
	if errt != nil {
		fmt.Println(errt)
		helper.ErrorPage(w, 404)
		return
	}

}
