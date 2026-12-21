package controllers

import (
	"net/http"
	"printlab/helpers"
)

func Home(w http.ResponseWriter, r *http.Request) {
	helpers.Render(w, http.StatusOK, "home", nil)
}
