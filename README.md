# entity-mutex

A Go library for mutual exclusion scoped to groups of entities. Unlike a
standard `sync.Mutex` which serialises all callers, `entity-mutex` only blocks
goroutines that share at least one entity ID — goroutines operating on entirely
different entities run concurrently.

## How it works

`Lock(ids)` blocks until **all** of the requested entity IDs are simultaneously
free, then atomically claims them. `Unlock(ids)` releases the IDs and wakes
every goroutine that is waiting on any of them.

This is useful whenever you need to:

- prevent double-processing of the same database row/order/user across parallel
  workers;
- coordinate access to a dynamic, open-ended set of resources without creating
  one mutex per resource;
- allow unrelated operations to proceed in parallel while still serialising
  conflicting ones.

## Requirements

Go 1.21 or later.

## Installation

```shell
go get github.com/beldeveloper/entity-mutex
```

## Usage

```go
package main

import (
    "fmt"
    "sync"

    emutex "github.com/beldeveloper/entity-mutex"
)

func main() {
    svc := emutex.NewService[int]()
    var wg sync.WaitGroup

    // Goroutine A locks entities 1 and 2.
    wg.Add(1)
    go func() {
        defer wg.Done()
        svc.Lock([]int{1, 2})
        defer svc.Unlock([]int{1, 2})
        fmt.Println("A: working on entities 1 and 2")
    }()

    // Goroutine B locks entities 3 and 4.
    // It does NOT share any IDs with A, so both run concurrently.
    wg.Add(1)
    go func() {
        defer wg.Done()
        svc.Lock([]int{3, 4})
        defer svc.Unlock([]int{3, 4})
        fmt.Println("B: working on entities 3 and 4 (concurrent with A)")
    }()

    // Goroutine C locks entities 1 and 3.
    // It shares entity 1 with A and entity 3 with B, so it waits for both.
    wg.Add(1)
    go func() {
        defer wg.Done()
        svc.Lock([]int{1, 3})
        defer svc.Unlock([]int{1, 3})
        fmt.Println("C: working on entities 1 and 3 (after A and B finish)")
    }()

    wg.Wait()
}
```

The entity type can be any ordered type — `int`, `int64`, `string`, etc.:

```go
svc := emutex.NewService[string]()
svc.Lock([]string{"user:alice", "order:42"})
defer svc.Unlock([]string{"user:alice", "order:42"})
```

## API

### `NewService[T]() *EntityMutex[T]`

Creates a new service instance for entity type `T`. `T` must satisfy
`cmp.Ordered` (integers, floats, strings, and any named type based on them).

### `Lock(ids []T)`

Blocks until all entity IDs in `ids` are simultaneously available, then
claims them. Safe to call from multiple goroutines concurrently.

### `Unlock(ids []T)`

Releases all entity IDs in `ids`. Wakes up every goroutine waiting in
`Lock` so they can re-evaluate their own sets.

Always call `Unlock` after `Lock` — a `defer svc.Unlock(ids)` right after
`Lock` is the recommended pattern.
