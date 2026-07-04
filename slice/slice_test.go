package slice_test

import (
	"testing"

	"github.com/ebronnikov/primitives/slice"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Parallel()

	type want struct {
		length   int
		capacity int
	}

	tests := []struct {
		name  string
		slice *slice.Slice[int]
		want  want
	}{
		{
			name:  "slice with zero capacity",
			slice: slice.New(0),
			want: want{
				length:   0,
				capacity: 0,
			},
		},
		{
			name:  "slice with non-zero capacity",
			slice: slice.New(1024),
			want: want{
				length:   0,
				capacity: 1024,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.want.length, tt.slice.Length())
			require.Equal(t, tt.want.capacity, tt.slice.Capicity())
		})
	}
}

func TestAppend(t *testing.T) {
	t.Parallel()

	type want struct {
		length   int
		capacity int
		first    int
		last     int
	}

	generateArray := func(size int) []int {
		var array []int
		for i := range size {
			array = append(array, i)
		}

		return array
	}

	smallArray := generateArray(257)
	bigArray := generateArray(512)

	tests := []struct {
		name  string
		slice *slice.Slice[int]
		want  want
	}{
		{
			name:  "append to zero capacity array",
			slice: slice.Append(slice.New(0), 1, 2, 3),
			want: want{
				length:   3,
				capacity: 3,
				first:    1,
				last:     3,
			},
		},
		{
			name:  "append and make reallocation for small array",
			slice: slice.Append(slice.New(2), 1, 2, 3),
			want: want{
				length:   3,
				capacity: 4,
				first:    1,
				last:     3,
			},
		},
		{
			name:  "append and make reallocation for array with size 257",
			slice: slice.Append(slice.New(256), smallArray...),
			want: want{
				length:   257,
				capacity: 512,
				first:    0,
				last:     256,
			},
		},
		{
			name:  "append and make reallocation for array with size 512",
			slice: slice.Append(slice.New(257), bigArray...),
			want: want{
				length:   512,
				capacity: 513,
				first:    0,
				last:     511,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.want.first, tt.slice.Get(0))
			require.Equal(t, tt.want.last, tt.slice.Get(-1))
			require.Equal(t, tt.want.length, tt.slice.Length())
			require.Equal(t, tt.want.capacity, tt.slice.Capicity())
		})
	}
}
