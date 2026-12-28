package userlinks

import (
	"net/http"
)

type userLinkFormData struct {
	name        string
	description string
	url         string
}

func getUserLinkFormData(r *http.Request) (userLinkFormData, error) {
	err := r.ParseForm()
	if err != nil {
		return userLinkFormData{}, err
	}

	linkData := userLinkFormData{
		name:        r.PostForm.Get("name"),
		description: r.PostForm.Get("description"),
		url:         r.PostForm.Get("url"),
	}

	return linkData, nil
}
