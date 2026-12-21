package controllers

import(
	"net/http"
	"printlab/helpers"
)

func Guide(w http.ResponseWriter, r *http.Request) {
	helpers.Render(w, http.StatusOK, "guide", nil)
}