package kernel

import (
	"delivery/internal/pkg/errs"
	"testing"
)

func TestLocation_Distantion(t *testing.T) {
	tests := []struct {
		name     string
		l        Location
		other    Location
		expected uint8
		wantErr  bool
		errType  interface{}
	}{
		{
			name:     "valid locations",
			l:        NewLocation(10, 10),
			other:    NewLocation(5, 5),
			expected: 10,
			wantErr:  false,
		},
		{
			name:     "same location",
			l:        NewLocation(10, 10),
			other:    NewLocation(10, 10),
			expected: 0,
			wantErr:  false,
		},
		{
			name:     "horizontal distance only",
			l:        NewLocation(10, 10),
			other:    NewLocation(5, 10),
			expected: 5,
			wantErr:  false,
		},
		{
			name:     "vertical distance only",
			l:        NewLocation(10, 10),
			other:    NewLocation(10, 5),
			expected: 5,
			wantErr:  false,
		},
		{
			name:     "invalid other location",
			l:        NewLocation(10, 10),
			other:    Location{},
			expected: 0,
			wantErr:  true,
			errType:  &errs.ValueIsRequiredError{},
		},
		{
			name:     "invalid current location",
			l:        Location{},
			other:    NewLocation(5, 5),
			expected: 0,
			wantErr:  true,
			errType:  &errs.ValueIsRequiredError{},
		},
		{
			name:     "both locations invalid",
			l:        Location{},
			other:    Location{},
			expected: 0,
			wantErr:  true,
			errType:  &errs.ValueIsRequiredError{},
		},
		{
			name:     "x coordinate out of range",
			l:        NewLocation(11, 10),
			other:    NewLocation(5, 5),
			expected: 0,
			wantErr:  true,
			errType:  &errs.ValueIsRequiredError{},
		},
		{
			name:     "y coordinate out of range",
			l:        NewLocation(10, 11),
			other:    NewLocation(5, 5),
			expected: 0,
			wantErr:  true,
			errType:  &errs.ValueIsRequiredError{},
		},
	}

	t.Run("Distantion", func(t *testing.T) {

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				result, err := tt.l.Distantion(tt.other)

				if tt.wantErr {
					if err == nil {
						t.Fatal("expected error, got nil")
					}
					if tt.errType != nil {
						if _, ok := err.(*errs.ValueIsRequiredError); !ok {
							t.Fatalf("expected ValueIsRequiredError, got %T", err)
						}
					}
				} else {
					if err != nil {
						t.Fatalf("unexpected error: %v", err)
					}
					if result != tt.expected {
						t.Fatalf("expected %d, got %d", tt.expected, result)
					}
				}
			})
		}

	})
}

func TestNewRandomLocation(t *testing.T) {
	const numLocations = 100
	locations := make([]Location, numLocations)
	for i := 0; i < numLocations; i++ {
		locations[i] = NewRandomLocation()
	}

	t.Run("valid locations", func(t *testing.T) {
		for i, loc := range locations {
			if !loc.IsValid() {
				t.Errorf("location at index %d is invalid: %v", i, loc)
			}
		}
	})

	t.Run("coordinates within range", func(t *testing.T) {
		for i, loc := range locations {
			if loc.X() < 1 || loc.X() > 10 {
				t.Errorf("location at index %d has x out of range: %d", i, loc.X())
			}
			if loc.Y() < 1 || loc.Y() > 10 {
				t.Errorf("location at index %d has y out of range: %d", i, loc.Y())
			}
		}
	})

	t.Run("non-deterministic", func(t *testing.T) {
		first := locations[0]
		for i := 1; i < numLocations; i++ {
			if !locations[i].Equals(first) {
				return
			}
		}
		t.Errorf("all %d random locations are the same: %v", numLocations, first)
	})
}

func TestLocation_Equals(t *testing.T) {
	tests := []struct {
		name     string
		l        Location
		other    Location
		expected bool
	}{
		{
			name:     "equal locations",
			l:        NewLocation(5, 5),
			other:    NewLocation(5, 5),
			expected: true,
		},
		{
			name:     "different x",
			l:        NewLocation(5, 5),
			other:    NewLocation(4, 5),
			expected: false,
		},
		{
			name:     "different y",
			l:        NewLocation(5, 5),
			other:    NewLocation(5, 4),
			expected: false,
		},
		{
			name:     "both coordinates different",
			l:        NewLocation(5, 5),
			other:    NewLocation(4, 4),
			expected: false,
		},
		{
			name:     "zero value locations",
			l:        Location{},
			other:    Location{},
			expected: true,
		},
		{
			name:     "one zero value location",
			l:        NewLocation(5, 5),
			other:    Location{},
			expected: false,
		},
		{
			name:     "max value locations",
			l:        NewLocation(10, 10),
			other:    NewLocation(10, 10),
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.l.Equals(tt.other)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
