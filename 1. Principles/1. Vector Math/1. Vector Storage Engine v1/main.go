package main

import "fmt"

type Store struct {
	dim  int
	data []float32
}

func NewStore(dim int) *Store {
	return &Store{
		dim:  dim,
		data: make([]float32, 0),
	}
}

func (s *Store) Add(vec []float32) error {
	if len(vec) != s.dim {
		return fmt.Errorf("dimension mismatch")
	}
	s.data = append(s.data, vec...)
	return nil
}

func (s *Store) Get(id int) []float32 {
	start := id * s.dim
	end := start + s.dim
	return s.data[start:end]
}

func main() {
	store := NewStore(3)

	store.Add([]float32{1, 2, 3})
	store.Add([]float32{4, 5, 6})
	store.Add([]float32{7, 8, 9})

	fmt.Println(store.Get(0))
	fmt.Println(store.Get(1))
	fmt.Println(store.Get(2))
}
