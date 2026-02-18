# gohan

A work-in-progress generic data structures (and algorithms) library for Go.

> Requires Go 1.18+ for generics.

## Packages

### `set`

A generic hash set backed by a `map[T]struct{}`.

```go
import "github.com/elmq0022/gohan/set"

s := set.NewSet(1, 2, 3)
s.Add(4)
s.Remove(2)
s.Contains(3) // true
s.Len()       // 3

// Set operations
a := set.NewSet("a", "b", "c")
b := set.NewSet("b", "c", "d")

a.Merge(b)             // union (in-place)
a.Intersection(b)      // new set with common elements
a.Difference(b)        // new set with elements only in a

// Iterate (Go 1.22+ range-over-func)
for v := range s.All() {
    fmt.Println(v)
}

// Or get a slice
items := s.Slice()
```

## Roadmap

- [ ] Stack
- [ ] Queue / Deque
- [ ] Binary heap / priority queue
- [ ] Binary search tree
- [ ] Binary search (algorithm)
- [ ] More set operations (subset, superset, symmetric difference)

## License

MIT — see [LICENSE](LICENSE).
