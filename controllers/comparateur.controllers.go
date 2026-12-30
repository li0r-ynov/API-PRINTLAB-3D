package controllers

import (
	"net/http"
	"printlab/helpers"
)

func Comparateur(w http.ResponseWriter, r *http.Request){
	helpers.Render(w, http.StatusOK, "comparateur", nil)
}
