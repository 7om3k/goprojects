package userlinks

import (
	"errors"
	"net/url"
)

var errLinkIdMustBeGraterThanZero = errors.New("link id must be greater than zero")

func validateUserLinkFormData(linkData userLinkFormData, linkId *int) error {
	// TODO: To provide validation errors for all the fields at once
	switch {
	case linkId != nil && validateLinkId(*linkId) != nil:
		if err := validateLinkId(*linkId); err != nil {
			return err
		}
	case linkData.name == "":
		return errors.New("name is required")
	case linkData.url == "":
		return errors.New("url is required")
	case linkData.url != "":
		if err := parseUserLink(linkData.url); err != nil {
			return err
		}
	}

	return nil
}

func validateLinkId(id int) error {
	if id <= 0 {
		return errLinkIdMustBeGraterThanZero
	}
	return nil
}

func parseUserLink(userLink string) error {
	// TODO: To implement more advanced security checking before going prod like not allowing for additional links in query parameter.
	// NOTE: Probably it will not be shared to public repo.
	_, err := url.Parse(userLink)
	if err != nil {
		return errors.New("invalid link")
	}

	return nil
}
