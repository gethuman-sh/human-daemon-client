package humanclient

import (
	goerrors "gitlab.com/tozd/go/errors"
)

// WithDetails mirrors github.com/gethuman-sh/human/errors.WithDetails so the
// contract client wraps errors with identical detail semantics to the core
// repo, without depending on the core module.
func WithDetails(message string, details ...interface{}) error {
	args := extractArgs(message, details)
	return goerrors.WithDetails(
		goerrors.Errorf(message, args...),
		details...,
	)
}

// WrapWithDetails mirrors github.com/gethuman-sh/human/errors.WrapWithDetails.
func WrapWithDetails(err error, message string, details ...interface{}) error {
	args := extractArgs(message, details)
	return goerrors.WithDetails(
		goerrors.Wrapf(err, message, args...),
		details...,
	)
}

func isFormatVerb(c byte) bool {
	switch c {
	case 'b', 'c', 'd', 'e', 'E', 'f', 'F', 'g', 'G', 'o', 'O', 'p', 'q', 's', 't', 'T', 'U', 'v', 'w', 'x', 'X':
		return true
	}
	return false
}

func extractArgs(message string, details []interface{}) []interface{} {
	var args []interface{}
	for i := 1; i < len(details); i += 2 {
		args = append(args, details[i])
	}

	placeholderCount := 0
	for i := 0; i < len(message); i++ {
		if message[i] == '%' && i+1 < len(message) {
			if message[i+1] == '%' {
				i++ // skip escaped %%
			} else if isFormatVerb(message[i+1]) {
				placeholderCount++
			}
		}
	}

	if len(args) > placeholderCount {
		args = args[:placeholderCount]
	}
	return args
}
