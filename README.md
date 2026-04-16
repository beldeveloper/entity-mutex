# Entity Mutex

## Description
This library provides mutual exclusion for groups of entities. A lock request proceeds only when all requested entities are currently unlocked.

## Requirements
```text
Go >= 1.18
```

## Installation
```shell
go get github.com/beldeveloper/entity-mutex
```

## Example

```go
package main

import emutex "github.com/beldeveloper/entity-mutex"

func main() {
	service := emutex.NewService[int]()
	// goroutine #1
	// It locks entities #1 and #2 until the work is done.
	go doWork(service, []int{1, 2})
	// goroutine #2
	// The lock initiated by goroutine #1 doesn't affect goroutine #2 because it operates on different entities.
	go doWork(service, []int{3, 4})
	// goroutine #3
	// It waits for goroutines #1 and #2 because they locked entities #1 and #3.
	go doWork(service, []int{1, 3})
}

func doWork(service emutex.Service[int], entities []int) {
	service.Lock(entities)
	// do something
	service.Unlock(entities)
}

```
