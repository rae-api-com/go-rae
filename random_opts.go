package rae

import (
	"net/url"
	"strconv"
)

// RandomOption narrows the words Client.Random draws from.
type RandomOption func(url.Values)

func WithMinLength(length int) RandomOption {
	return func(values url.Values) {
		values.Set("min_length", strconv.Itoa(length))
	}
}

func WithMaxLength(length int) RandomOption {
	return func(values url.Values) {
		values.Set("max_length", strconv.Itoa(length))
	}
}
