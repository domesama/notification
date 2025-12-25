package utils

import (
	"errors"

	"github.com/hashicorp/go-multierror"
)

func ToMultiError(incomingErr error) *multierror.Error {

	var multiErr *multierror.Error
	ok := errors.As(incomingErr, &multiErr)
	if !ok {
		multiErr = multierror.Append(multiErr, incomingErr)
	}

	return multiErr
}
