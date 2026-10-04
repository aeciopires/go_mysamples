// Command generics shows generic functions, constraints, generic types and
// generic methods (methods with their own type parameters, Go 1.27+).
//
//	go run ./11_generics
//
// Official references:
//   - https://go.dev/doc/tutorial/generics
//   - https://go.dev/blog/intro-generics
//   - https://go.dev/ref/spec#Type_parameter_declarations
//   - https://pkg.go.dev/cmp#Ordered
//   - https://go.dev/doc/go1.27#language (generic methods)
package main

import (
	"cmp"
	"fmt"
)

// Map applies f to every element. T and U are type parameters: the same
// function works for any element types, checked at compile time.
func Map[T, U any](items []T, f func(T) U) []U {
	result := make([]U, 0, len(items))
	for _, item := range items {
		result = append(result, f(item))
	}
	return result
}

// Filter keeps the elements for which keep returns true.
func Filter[T any](items []T, keep func(T) bool) []T {
	var result []T
	for _, item := range items {
		if keep(item) {
			result = append(result, item)
		}
	}
	return result
}

// Max needs a constraint: cmp.Ordered allows only types that support
// < and > (integers, floats and strings).
func Max[T cmp.Ordered](first T, rest ...T) T {
	m := first
	for _, v := range rest {
		if v > m {
			m = v
		}
	}
	return m
}

// Number is a custom constraint built from a union of types. The ~ means
// "this type or any named type whose underlying type is it".
type Number interface {
	~int | ~int64 | ~float64
}

// Sum works for any Number, including named types such as Millicores.
func Sum[T Number](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}

// Millicores is a named type whose underlying type is int.
type Millicores int

// Cache is a generic type: K must be comparable (usable as a map key).
type Cache[K comparable, V any] struct {
	data map[K]V
}

// NewCache returns an empty cache.
func NewCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{data: make(map[K]V)}
}

// Set stores a value.
func (c *Cache[K, V]) Set(key K, value V) { c.data[key] = value }

// Get returns the value and whether it was found.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	v, ok := c.data[key]
	return v, ok
}

// Len returns the number of entries.
func (c *Cache[K, V]) Len() int { return len(c.data) }

// Transform is a generic method (Go 1.27+): besides the type's own K and
// V, it declares its own type parameter W.
func (c *Cache[K, V]) Transform[W any](f func(V) W) *Cache[K, W] {
	out := NewCache[K, W]()
	for k, v := range c.data {
		out.Set(k, f(v))
	}
	return out
}

func main() {
	ports := []int{80, 443, 8080, 9090}
	fmt.Println(Map(ports, func(p int) string { return fmt.Sprintf(":%d", p) }))
	fmt.Println(Filter(ports, func(p int) bool { return p >= 1024 }))
	fmt.Println(Max(3, 9, 4), Max("api", "web", "db"))
	fmt.Println(Sum([]float64{0.5, 0.25}), Sum([]Millicores{250, 500}))

	replicas := NewCache[string, int]()
	replicas.Set("web", 3)
	replicas.Set("api", 2)
	if n, ok := replicas.Get("web"); ok {
		fmt.Println("web replicas:", n)
	}
	labels := replicas.Transform(func(n int) string { return fmt.Sprintf("%d pods", n) })
	v, _ := labels.Get("api")
	fmt.Println("api:", v)
}
