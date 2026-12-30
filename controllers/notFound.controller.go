package controllers

import (
	"net/http"
	"printlab/helpers"
)

func NotFound(w http.ResponseWriter, r *http.Request) {
	helpers.RenderError(w, http.StatusNotFound, "Cette page est introuvable.")
}
