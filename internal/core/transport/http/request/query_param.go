package core_http_request

import (
	"fmt"
	"net/http"
	"strconv"
	core_errors "todoapp-try2/internal/core/errors"
)

var (
	maxLimit = 50
)

func GetLimitOffsetQueryParam(r *http.Request) (error, *int, *int) {
	err, limit := getQueryParam(r, "limit")

	if err != nil {
		return fmt.Errorf("get 'limit'/'offset' query parameters: %w", err), nil, nil
	}

	err, offset := getQueryParam(r, "offset")

	if err != nil {
		return fmt.Errorf("get 'limit'/'offset' qeury parameters: %w", err), nil, nil
	}

	if limit != nil {
		if *limit < 0 {
			return fmt.Errorf(
				"'limit'=%d must be between 1 and 50: %w",
				*limit,
				core_errors.ErrInvalidArgument,
			), nil, nil
		}

		if *limit > maxLimit {
			return fmt.Errorf(
				"'limit'=%d must be between 1 and 50: %w",
				*limit,
				core_errors.ErrInvalidArgument,
			), nil, nil
		}
	}

	if offset != nil {
		if *offset < 0 {
			return fmt.Errorf(
				"'offset'=%d must be non negatinve: %w",
				*offset,
				core_errors.ErrInvalidArgument,
			), nil, nil
		}
	}

	return nil, limit, offset
}

func getQueryParam(r *http.Request, key string) (error, *int) {
	queryParam := r.URL.Query().Get(key)

	if queryParam == "" {
		return nil, nil
	}

	param := stringToInt(queryParam)
	if param == nil {
		return fmt.Errorf(
			"query param by key '%s'=%s must be int: %w",
			key,
			param,
			core_errors.ErrInvalidArgument), nil
	}

	return nil, param
}

func stringToInt(str string) *int {
	param, err := strconv.Atoi(str)

	if err != nil {
		return nil
	}

	return &param
}
