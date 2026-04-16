# Week 1 — Vector Math + Similarity Brain

## Day 1 — Vectors from Zero

---

# 1) Vector kya hota hai? (Zero se intuition)

Simple words:

Vector = **numbers ka ordered list**.

Go mein:

```go
v := []float64{1.2, 0.8, -0.4}
```

Ye 3-dimensional vector hai.

Math form:
[
v = [1.2,\ 0.8,\ -0.4]
]

Semantic AI world mein:

* har number ek **feature signal**
* pura vector milkar **meaning represent karta hai**

Example:

* `"dog"` → `[0.2, 0.9, 0.1]`
* `"puppy"` → `[0.21, 0.88, 0.15]`

Dono close honge because meaning similar hai.

---

# 2) Real-world intuition — coordinates jaisa socho

Sabse easy analogy:

2D map:

* Jaipur = `(x,y)`
* Delhi = `(x,y)`

Semantic space bhi same hai.

Bas yahan:

* x = animalness
* y = cuteness
* z = petness
* aur hundreds more hidden dimensions

Toh word ya sentence ek **point in high-dimensional meaning space** ban jata hai.

Yehi embedding intuition ka root hai.

---

# 3) Dimensions intuition

Dimension = vector ke andar kitne numbers.

Example:

```go
[]float64{0.1, 0.2}
```

= 2D

```go
[]float64{0.1, 0.2, 0.3}
```

= 3D

Real embeddings:

* 384
* 768
* 1024
* 1536
* 3072

Example:

* OpenAI embeddings → 1536 / 3072 style spaces
* Google models → 768 / 1024 etc

Higher dimension means:

* more semantic capacity
* better separation
* more memory
* more compute

Tradeoff:

* high dim = better accuracy
* low dim = faster ANN search

Production systems mein ye massive decision hota hai.

---

# 4) Semantic space intuition

Sabse important concept.

Model text ko vector mein convert karta hai.

Example:

* `"king"`
* `"queen"`
* `"prince"`

Semantic space mein ye nearby hote hain.

Far examples:

* `"database sharding"`
* `"golang goroutine"`

Kyuki meaning different hai.

Imagine:

* similar meanings = cluster
* unrelated = far apart

Isliye retrieval engine **distance measure karke relevant docs nikalta hai**.

---

# 5) Dense vs Sparse vectors

Ye retrieval systems ka core hai.

## Dense vector

Most values filled.

```go
[]float64{0.12, -0.44, 0.98, 0.33}
```

AI embeddings mostly dense hote hain.

Use:

* semantic retrieval
* multimodal search
* reranking

---

## Sparse vector

Mostly zeros.

```go
[]float64{0, 0, 4, 0, 0, 7, 0}
```

BM25 / keyword search intuition.

Example:

* term frequency counts
* token presence vectors

Sparse useful for:

* exact keyword matching
* inverted indexes
* lexical search

Hybrid search = dense + sparse best combo.

---

# 6) Go slice memory basics (systems engineer angle)

Ab tera favorite part → internals.

Go slice = **view over array memory**.

Internally:

```go
type slice struct {
    ptr *float64
    len int
    cap int
}
```

Example:

```go
vec := []float64{0.1, 0.2, 0.3}
```

Memory:

```text
ptr ---> [0.1][0.2][0.3]
len = 3
cap = 3
```

Why important for AI systems?
Because vector DB / ANN engine mein:

* millions of vectors
* memory layout matters
* cache locality matters
* contiguous float arrays = faster SIMD style loops

Production issue:

* `[][]float64` can fragment memory
* flat `[]float32` buffer often better

Better layout:

```go
all := make([]float32, numVecs*dim)
```

Indexing:

```go
start := id * dim
vec := all[start : start+dim]
```

This is how **real vector engines optimize RAM + CPU cache**.

---

# 7) Mini project for today (Go)

Build:

> **Vector Storage Engine v1**

Features:

* create vectors
* validate dimensions
* store in flat memory
* fetch by ID

Starter:

```go
package main

import "fmt"

type Store struct {
	dim  int
	data []float32
}

func NewStore(dim int) *Store {
	return &Store{
		dim: dim,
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

	fmt.Println(store.Get(1))
}
```

---

# 8) Why this matters in real semantic retrieval

Kal se:

* dot product
* cosine similarity
* distance search

Ye sab isi vector representation pe chalega.

Pipeline:

```text
text -> embedding -> vector -> similarity -> nearest docs
```

Agar vector intuition weak hai toh ANN sirf magic lagega.

Agar ye clear hai:

> FAISS, HNSW, PQ, IVF sab natural lagenge.

---

# 9) Day 1 outcome

Aaj ke baad tujhe crystal clear hona chahiye:

* vector = semantic meaning container
* dimension = feature capacity
* dense = semantic
* sparse = lexical
* slice memory = performance
* flat memory = production optimization
* semantic retrieval = geometry problem

---
