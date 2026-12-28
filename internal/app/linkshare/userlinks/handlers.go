package userlinks

/*
Author github.com/7om3k
*/

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/7om3k/goprojects/httpserver"
	"github.com/7om3k/goprojects/internal/app/linkshare"
	"github.com/7om3k/goprojects/internal/postgres"
)

type UserLinkResp struct {
	Id          int     `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Url         string  `json:"url"`
}

func listUserLinksHandler(w http.ResponseWriter, r *http.Request) error {
	conn, err := postgres.GetConnectionPoolFromRequest(r)
	if err != nil {
		return err
	}

	// TODO: Replace hardcoded userId with id coming probably from user token
	links, err := queryUserLinks(conn, 1)
	if err != nil {
		return err
	}

	resp := make([]UserLinkResp, 0, len(links))
	// NOTE: Pointer semantic loop in order to avoid copying links' underlying array having place after range keyword, do not mutate links inside the loop as it's not safe.
	for i := range links {
		resp = append(resp, convertUserLinkForResponse(links[i]))
	}

	return httpserver.RespondSuccessWithJSON(w, resp, http.StatusOK)
}

func getUserLinkHandler(w http.ResponseWriter, r *http.Request) error {
	linkId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return err
	}
	if err = validateLinkId(linkId); err != nil {
		return httpserver.RespondClientErrorWithJSON(
			w, httpserver.JSONMessage{
				Message: fmt.Sprintf(
					"fetching link validation error: %v",
					err.Error(),
				),
			},
			http.StatusBadRequest,
		)
	}

	conn, err := postgres.GetConnectionPoolFromRequest(r)
	if err != nil {
		return err
	}

	link, err := queryUserLinkById(conn, queryUserLinkData{
		id: linkId,
		// TODO: Replace hardcoded userId with id coming probably from user token
		userId: 1,
	})
	if errors.Is(err, errCouldNotFindUserLink) {
		return httpserver.RespondClientErrorWithJSON(
			w, httpserver.JSONMessage{
				Message: fmt.Sprintf(
					"fetching link error: %v",
					errCouldNotFindUserLink,
				),
			},
			http.StatusNotFound,
		)
	} else if err != nil {
		return err
	}

	return httpserver.RespondSuccessWithJSON(w, convertUserLinkForResponse(link), http.StatusOK)
}

func addUserLinkHandler(w http.ResponseWriter, r *http.Request) error {
	formData, err := getUserLinkFormData(r)
	if err != nil {
		return err
	}

	if err = validateUserLinkFormData(formData, nil); err != nil {
		return httpserver.RespondClientErrorWithJSON(
			w, httpserver.JSONMessage{
				Message: fmt.Sprintf(
					"adding link validation error: %v",
					err,
				),
			},
			http.StatusBadRequest,
		)
	}

	conn, err := postgres.GetConnectionPoolFromRequest(r)
	if err != nil {
		return err
	}

	link, err := insertUserLink(conn, UserLinkInsertData{
		name:        formData.name,
		description: linkshare.GetStringPointerEmptyAsNil(formData.description),
		url:         formData.url,
		// TODO: replace hardcoded id coming probably from token when auth implemented
		userId: 1,
	})

	if errors.Is(err, errUserLinkNotInserted) {
		return httpserver.RespondClientErrorWithJSON(w,
			httpserver.JSONMessage{
				Message: fmt.Sprintf(
					"adding link error: %v",
					errUserLinkNotInserted,
				),
			},
			http.StatusNotFound,
		)
	} else if err != nil {
		return err
	}

	return httpserver.RespondSuccessWithJSON(w, convertUserLinkForResponse(link), http.StatusOK)
}

func updateUserLinkHandler(w http.ResponseWriter, r *http.Request) error {
	linkId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return err
	}

	formData, err := getUserLinkFormData(r)
	if err != nil {
		return err
	}

	if err = validateUserLinkFormData(formData, &linkId); err != nil {
		return httpserver.RespondClientErrorWithJSON(
			w, httpserver.JSONMessage{
				Message: fmt.Sprintf(
					"updating link validation error: %v",
					err,
				),
			},
			http.StatusBadRequest,
		)
	}

	dbConn, err := postgres.GetConnectionPoolFromRequest(r)
	if err != nil {
		return err
	}

	link, err := updateUserLink(dbConn, UserLinkUpdateData{
		id:          linkId,
		name:        formData.name,
		description: linkshare.GetStringPointerEmptyAsNil(formData.description),
		url:         formData.url,
		// TODO: replace hardcoded id coming probably from token when auth implemented
		userId: 1,
	})

	if errors.Is(err, errUserLinkNotUpdated) {
		return httpserver.RespondClientErrorWithJSON(
			w, httpserver.JSONMessage{
				Message: fmt.Sprintf(
					"updating link error: %v",
					errUserLinkNotUpdated,
				),
			},
			http.StatusBadRequest,
		)
	} else if err != nil {
		return err
	}

	return httpserver.RespondSuccessWithJSON(w, convertUserLinkForResponse(link), http.StatusOK)
}

func deleteUserLinkHandler(w http.ResponseWriter, r *http.Request) error {
	linkId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return err
	}

	if err = validateLinkId(linkId); err != nil {
		return httpserver.RespondClientErrorWithJSON(
			w, httpserver.JSONMessage{
				Message: fmt.Sprintf(
					"deleting link validation error: %v",
					err,
				),
			}, http.StatusBadRequest,
		)
	}

	dbConn, err := postgres.GetConnectionPoolFromRequest(r)
	if err != nil {
		return err
	}

	err = deleteUserLink(dbConn, deleteUserLinkData{
		id: linkId,
		// TODO: replace hardcoded id coming probably from token when auth implemented
		userId: 1,
	})

	if err != nil && errors.Is(err, errUserLinkNotDeleted) {
		return httpserver.RespondClientErrorWithJSON(
			w, httpserver.JSONMessage{
				Message: fmt.Sprintf(
					"deleting link error: %v",
					errUserLinkNotDeleted,
				),
			},
			http.StatusBadRequest,
		)
	}

	w.WriteHeader(http.StatusOK)
	return nil
}

func convertUserLinkForResponse(link UserLink) UserLinkResp {
	return UserLinkResp{
		Id:          link.Id,
		Name:        link.Name,
		Description: link.Description,
		Url:         link.Url,
	}
}
