// Copyright IBM Corp. 2022, 2025
// SPDX-License-Identifier: MPL-2.0

package set

import "encoding/json"

// errZeroValue is returned when deserializing into a set that cannot be
// populated from its zero value because a required constructor-provided
// function (such as a hasher or comparator) is missing.
var errZeroValue = &unmarshalError{"cannot unmarshal into a zero-value set; use the corresponding constructor"}

// unmarshalError is the error type used for deserialization failures.
type unmarshalError struct {
	message string
}

func (e *unmarshalError) Error() string {
	return e.message
}

// resettable is implemented by every set type. It clears the set so that
// deserialization replaces the existing contents rather than merging into
// them, and validates that the set is ready to receive elements.
type resettable interface {
	resetForUnmarshal() error
}

// marshalJSON will serialize a Serializable[T] into a json byte array
func marshalJSON[T any](s Collection[T]) ([]byte, error) {
	return json.Marshal(s.Slice())
}

// unmarshalJSON will deserialize a json byte array into a Serializable[T]
//
// Deserialization is a replacement operation: any elements already held by s
// are removed before the decoded elements are inserted. The on-disk format is
// a plain JSON array, unchanged from prior versions, so existing configuration
// files remain readable.
func unmarshalJSON[T any](s Collection[T], data []byte) error {
	slice := make([]T, 0)
	if err := json.Unmarshal(data, &slice); err != nil {
		return err
	}

	// Reset only after the payload has been decoded successfully, so an
	// invalid payload leaves the existing set untouched.
	if err := s.(resettable).resetForUnmarshal(); err != nil {
		return err
	}

	s.InsertSlice(slice)
	return nil
}
