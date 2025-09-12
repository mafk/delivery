package kernel

import (
	"delivery/internal/pkg/errs"
	"fmt"
	"math/rand"
)

type Location struct {
	x uint8
	y uint8

	valid bool
}

func randomCoord() uint8 {
	min := 1
	max := 10

	return uint8(rand.Intn(max-min+1) + min)
}
func NewLocation(x uint8, y uint8) Location {
	valid := x >= 1 && x <= 10 && y >= 1 && y <= 10
	return Location{x: x, y: y, valid: valid}
}

func NewRandomLocation() Location {
	return NewLocation(randomCoord(), randomCoord())
}

func (l Location) X() uint8 {
	return l.x
}

func (l Location) Y() uint8 {
	return l.y
}

func (l Location) IsValid() bool {
	return l.valid
}

func (l Location) Equals(other Location) bool {
	return l == other
}

func (l Location) String() string {
	return fmt.Sprintf("(%v, %v)", l.x, l.y)
}

func absInt8(x int8) uint8 {
	if x == -128 {
		return 128
	} else if x < 0 {
		return uint8(-x)
	}
	return uint8(x)
}

func (l Location) Distantion(other Location) (uint8, error) {
	if !l.IsValid() {
		return 0, errs.NewValueIsRequiredError("current location")
	}
	if !other.IsValid() {
		return 0, errs.NewValueIsRequiredError("other location")
	}

	dx := absInt8(int8(l.x) - int8(other.x))
	dy := absInt8(int8(l.y) - int8(other.y))
	return dx + dy, nil
}
