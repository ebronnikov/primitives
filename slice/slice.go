package slice

import (
	"fmt"
	"unsafe"
)

const smallAllocationsSize = 256

type Slice[T any] struct {
	array    unsafe.Pointer
	length   int
	capacity int
}

func size[T any]() uintptr {
	var element T
	return unsafe.Sizeof(element)
}

func (s *Slice[T]) at(i int) *T {
	base := uintptr(s.array)
	offset := uintptr(i) * size[T]()
	return (*T)(unsafe.Pointer(base + offset))
}

func New[T int](capacity int) *Slice[T] {
	if capacity < 0 {
		panic("slice: negative capacity")
	}

	array := make([]T, capacity)
	var ptr unsafe.Pointer
	if capacity > 0 {
		ptr = unsafe.Pointer(&array[0])
	}

	return &Slice[T]{
		array:    ptr,
		length:   0,
		capacity: capacity,
	}
}

func (s *Slice[T]) reallocate(minCapacity int) {
	newCapacity := s.capacity
	if newCapacity == 0 {
		newCapacity = minCapacity
	} else {
		for newCapacity < minCapacity {
			if newCapacity < smallAllocationsSize {
				newCapacity *= 2
			} else {
				newCapacity += (newCapacity + 3*smallAllocationsSize) / 4
			}
		}
	}

	newArray := make([]T, newCapacity)
	for i := 0; i < s.length; i++ {
		newArray[i] = *s.at(i)
	}

	var ptr unsafe.Pointer
	if newCapacity > 0 {
		ptr = unsafe.Pointer(&newArray[0])
	}

	s.array = ptr
	s.capacity = newCapacity
}

func Append[T any](s *Slice[T], vals ...T) *Slice[T] {
	newCap := s.length + len(vals)
	if newCap > s.capacity {
		s.reallocate(newCap)
	}

	for _, v := range vals {
		*s.at(s.length) = v
		s.length++
	}

	return s
}

func (s *Slice[T]) Get(i int) T {
	if i < 0 {
		i += s.length
	}

	if i < 0 || i >= s.length {
		panic(
			fmt.Sprintf(
				"slice: index out of range [%d] with length %d",
				i,
				s.length,
			),
		)
	}

	return *s.at(i)
}

func (s *Slice[T]) Length() int {
	return s.length
}

func (s *Slice[T]) Capicity() int {
	return s.capacity
}
