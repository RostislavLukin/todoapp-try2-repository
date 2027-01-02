package core_http_request

import (
	"fmt"
	"net/http"
	"strconv"
	core_errors "todoapp-try2/internal/core/errors"
)

func GetIntPathValue(r *http.Request, key string) (int, error) {
	value := r.PathValue(key)

	if value == "" {
		return 0, fmt.Errorf(
			"no path values with key: %s: %w",
			key,
			core_errors.ErrInvalidArgument,
		)
	}

	id, err := strconv.Atoi(value)

	if err != nil {
		return 0, fmt.Errorf(
			"path value=%s by key=%s not a valid integer: %w",
			value,
			key,
			core_errors.ErrInvalidArgument,
		)
	}

	return id, nil
}
