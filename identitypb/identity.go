package identitypb

import (
	"errors"
	"fmt"
	"slices"
	"unicode"
	"unicode/utf8"

	uuidpb "github.com/dogmatiq/protobuf/uuidpb"
)

// New returns a new identity with the given name and key.
func New(name string, key *uuidpb.UUID) *Identity {
	x := NewIdentityBuilder().
		WithName(name).
		WithKey(key).
		Build()

	if err := x.Validate(); err != nil {
		panic(err)
	}

	return x
}

// Parse returns a new identity with the given name and key by parsing the key
// as a UUID.
func Parse(name, key string) (*Identity, error) {
	k, err := uuidpb.Parse(key)
	if err != nil {
		return nil, fmt.Errorf("invalid key: %w", err)
	}

	x := NewIdentityBuilder().
		WithName(name).
		WithKey(k).
		Build()

	if err := x.Validate(); err != nil {
		return nil, err
	}

	return x, nil
}

// MustParse returns a new identity with the given name and key by parsing the
// key as a UUID, or panics if unable to do so.
func MustParse(name, key string) *Identity {
	x, err := Parse(name, key)
	if err != nil {
		panic(err)
	}

	return x
}

// maxNameLength is the maximum length of an identity name, in bytes.
const maxNameLength = 255

// Validate returns an error if x is invalid.
//
// A valid name is between 1 and [maxNameLength] bytes of valid UTF-8, starts
// with a letter, as defined by [unicode.IsLetter], and contains only printable,
// non-whitespace characters. See ADR-20 and ADR-40 in the Dogma repository.
//
// A valid key is a version 4 or 5 UUID.
func (x *Identity) Validate() error {
	if err := validateName(x.GetName()); err != nil {
		return fmt.Errorf("invalid name: %w", err)
	}

	if err := x.GetKey().Validate(); err != nil {
		return fmt.Errorf("invalid key: %w", err)
	}

	return nil
}

// validateName returns an error if n is not a valid identity name.
//
// See [Identity.Validate] for the rules that a name must follow.
func validateName(n string) error {
	if len(n) == 0 || len(n) > maxNameLength {
		return fmt.Errorf("must be between 1 and %d bytes", maxNameLength)
	}

	if !utf8.ValidString(n) {
		return errors.New("must be valid UTF-8")
	}

	if r, _ := utf8.DecodeRuneInString(n); !unicode.IsLetter(r) {
		return errors.New("must start with a letter")
	}

	for _, r := range n {
		if unicode.IsSpace(r) || !unicode.IsPrint(r) {
			return errors.New("must contain only printable, non-whitespace characters")
		}
	}

	return nil
}

// MarshalText implements the [encoding.TextMarshaler] interface.
//
// The text representation is the UUID key followed by a space and the name,
// e.g. "5195fe85-eb3f-4121-84b0-be72cbc5722f handler-name".
func (x *Identity) MarshalText() ([]byte, error) {
	if err := x.Validate(); err != nil {
		return nil, err
	}

	name := x.GetName()
	text, _ := x.GetKey().MarshalText()
	text = slices.Grow(text, 1+len(name))
	text = append(text, ' ')
	text = append(text, name...)

	return text, nil
}

// UnmarshalText implements the [encoding.TextUnmarshaler] interface.
func (x *Identity) UnmarshalText(text []byte) error {
	if len(text) < 38 {
		return errors.New("invalid identity format, expected UUID followed by a space and name")
	}

	if text[36] != ' ' {
		return errors.New("invalid identity format, expected space after UUID")
	}

	var key uuidpb.UUID
	if err := key.UnmarshalText(text[:36]); err != nil {
		return fmt.Errorf("invalid key: %w", err)
	}

	x.SetKey(&key)
	x.SetName(string(text[37:]))

	return x.Validate()
}

// AsString returns a human-readable representation of the identity.
func (x *Identity) AsString() string {
	name := x.GetName()
	if name == "" {
		name = "?"
	}

	return fmt.Sprintf("%s %s", x.GetKey(), name)

}

// GoString implements the [fmt.GoStringer] interface.
func (x *Identity) GoString() string {
	return fmt.Sprintf(
		"identitypb.New(%#v, %#v)",
		x.GetName(),
		x.GetKey(),
	)
}

// Equal returns true if x and id are equal.
func (x *Identity) Equal(id *Identity) bool {
	return x.GetName() == id.GetName() && x.GetKey().Equal(id.GetKey())
}
